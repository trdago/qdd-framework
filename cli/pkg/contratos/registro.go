// Package contratos guarda lo que la persona respondió sobre cada cambio a un contrato de datos (RFC 0032, DATA-02) o a
// la prueba de una promesa aprobada de una ficha (HEART-07).
// Vive en la carpeta central de QDD, fuera del repositorio: la IA no lo edita y la puerta persona le rechaza el botón.
package contratos

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'

const (
	Pendiente = "pendiente"
	Aprobado  = "aprobado"
	Rechazado = "rechazado"

	DispositivoPanel    = "panel"
	DispositivoTelefono = "telefono"
)

// Registro es un cambio exacto a un contrato y lo que la persona respondió.
type Registro struct {
	modules.CambioDeContrato
	Carpeta     string     `json:"carpeta"`
	Estado      string     `json:"estado"`
	Pedido      time.Time  `json:"pedido"`
	Respondido  *time.Time `json:"respondido,omitempty"`
	Dispositivo string     `json:"dispositivo,omitempty"`
}

func carpetaDe(home, proyecto string) string { return filepath.Join(home, "contratos", proyecto) }

func rutaDe(home, proyecto, huella string) string {
	return filepath.Join(carpetaDe(home, proyecto), huella+".json")
}

// Sincronizar deja el registro al día con los cambios que el audit ve ahora en carpeta: anota los nuevos como
// pendientes y retira los pendientes de esa carpeta que ya no están (la IA los deshizo). Lo respondido no se toca.
// Devuelve el registro de cada cambio actual, en su orden.
func Sincronizar(home, proyecto, carpeta string, actuales []modules.CambioDeContrato, ahora time.Time) ([]Registro, error) {
	vigentes := map[string]bool{}
	out := make([]Registro, 0, len(actuales))
	for _, c := range actuales {
		vigentes[c.Huella] = true
		r, err := cargar(home, proyecto, c.Huella)
		if errors.Is(err, os.ErrNotExist) {
			r = Registro{CambioDeContrato: c, Carpeta: carpeta, Estado: Pendiente, Pedido: ahora}
			err = guardar(home, proyecto, r)
		}
		if err != nil {
			return out, err
		}
		out = append(out, r)
	}
	for _, p := range Pendientes(home, proyecto) {
		if p.Carpeta != carpeta || vigentes[p.Huella] {
			continue
		}
		os.Remove(rutaDe(home, proyecto, p.Huella))
	}
	return out, nil
}

// Pendientes son los cambios que esperan a la persona, del más antiguo al más nuevo.
func Pendientes(home, proyecto string) []Registro {
	entradas, err := os.ReadDir(carpetaDe(home, proyecto))
	if err != nil {
		return nil
	}
	var out []Registro
	for _, e := range entradas {
		r, err := cargar(home, proyecto, strings.TrimSuffix(e.Name(), ".json"))
		if err != nil || r.Estado != Pendiente {
			continue
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Pedido.Before(out[j].Pedido) })
	return out
}

// EstadoDe es lo que la persona respondió sobre ese cambio, o Pendiente si nada.
func EstadoDe(home, proyecto, huella string) (string, error) {
	r, err := cargar(home, proyecto, huella)
	if err != nil {
		return Pendiente, err
	}
	return r.Estado, nil
}

// Responder registra el sí o el no de la persona y devuelve lo que la IA tiene que hacer.
func Responder(home, proyecto, huella string, si bool, dispositivo string, ahora time.Time) (Registro, string, error) {
	if dispositivo != DispositivoPanel && dispositivo != DispositivoTelefono {
		return Registro{}, "", fmt.Errorf("un contrato lo aprueba la persona, desde el panel o el teléfono (no %q)", dispositivo)
	}
	r, err := cargar(home, proyecto, huella)
	if err != nil {
		return Registro{}, "", fmt.Errorf("no hay un cambio de contrato %s esperando: %w", huella, err)
	}
	if r.Estado != Pendiente {
		return r, "", fmt.Errorf("ese cambio ya está %s; otro cambio trae otra huella y vuelve a preguntar", r.Estado)
	}
	r.Estado, r.Respondido, r.Dispositivo = Rechazado, &ahora, dispositivo
	if si {
		r.Estado = Aprobado
	}
	return r, Mensaje(r), guardar(home, proyecto, r)
}

// Mensaje es lo que el panel le pasa a la IA después de la respuesta.
func Mensaje(r Registro) string {
	que := fmt.Sprintf("el cambio al contrato de datos «%s» (ficha %s) en %s", r.Superficie, r.Ficha, r.Archivo)
	if r.Tipo == modules.TipoPromesa {
		que = fmt.Sprintf("el cambio a la prueba de la promesa «%s» (ficha %s) en %s", r.Superficie, r.Ficha, r.Archivo)
	}
	if r.Estado == Aprobado {
		return "La persona aprobó " + que + ". Vuelve a correr qdd audit y sigue."
	}
	antes, ahora := strings.TrimSpace(strings.Join(r.Antes, " ")), strings.TrimSpace(strings.Join(r.Ahora, " "))
	if r.Tipo == modules.TipoPromesa {
		return fmt.Sprintf("La persona rechazó %s: antes esperaba «%s» y lo cambiaste a «%s». Deja la prueba como estaba y haz que el código cumpla la promesa; si el pedido de verdad necesita otra, explícaselo en el chat.", que, antes, ahora)
	}
	return fmt.Sprintf("La persona rechazó %s: antes esperaba «%s» y lo cambiaste a «%s». Deja la prueba y el contrato como estaban y haz que el código la cumpla; si el pedido de verdad necesita otro contrato, explícaselo en el chat.", que, antes, ahora)
}

func cargar(home, proyecto, huella string) (Registro, error) {
	datos, err := os.ReadFile(rutaDe(home, proyecto, huella))
	if err != nil {
		return Registro{}, err
	}
	var r Registro
	if err := json.Unmarshal(datos, &r); err != nil {
		return Registro{}, fmt.Errorf("registro %s: %w", huella, err)
	}
	return r, nil
}

func guardar(home, proyecto string, r Registro) error {
	if err := os.MkdirAll(carpetaDe(home, proyecto), 0o755); err != nil {
		return err
	}
	datos, err := json.MarshalIndent(r, "", " ")
	if err != nil {
		return err
	}
	tmp := rutaDe(home, proyecto, r.Huella) + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, rutaDe(home, proyecto, r.Huella))
}
