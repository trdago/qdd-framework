package consola

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/estado"
	"github.com/qdd-framework/qdd/pkg/flujo"
)

// Rule: Prohibido usar 'else'
// Sincronía panel–chat (pedido del usuario, 2026-11-01): lo que el panel espera de la persona (un pedido, una ficha
// por aprobar, una etapa ⏳ suya) puede resolverse en el chat: «ya lo mergeé», «no, eso no va», «hazlo distinto». Con
// cada mensaje, «qdd consola ciclo --contexto» le dice a la IA qué espera el panel, solo si cambió desde la última vez
// (sin cambios no gasta tokens); la IA lo refleja en el acto y el panel lo muestra en su próxima lectura.

const (
	// MaxEsperas es cuántas esperas se nombran; el resto se cuenta.
	MaxEsperas = 8
	// maxTextoEspera recorta cada una: el contexto es una línea corta, no el detalle.
	maxTextoEspera = 70
)

// Esperas son las cosas que el panel espera de la persona, una por línea: los pedidos que puede ejecutar, las fichas
// en borrador y las etapas ⏳ cuyo «de quién» es la persona.
func Esperas(root string, now time.Time) []string {
	var out []string
	for _, p := range PedidosA(root, now) {
		if !p.Ejecutable() || p.Opcional() || len(EsperaDe(root, p.ID)) > 0 {
			continue
		}
		out = append(out, fmt.Sprintf("pedido %s «%s»", p.Tecla, recortar(p.Motivo, maxTextoEspera)))
	}
	for _, m := range borradores(root) {
		out = append(out, fmt.Sprintf("ficha «%s» por aprobar (%s)", recortar(m.Nombre, maxTextoEspera), m.ID))
	}
	e, err := estado.Load(root)
	if err != nil {
		return out
	}
	for _, f := range e.Abiertos() {
		for _, etapa := range e.EtapasDe(f) {
			c := f.Celdas[etapa]
			if estado.NormalizarEstado(c.Estado) != estado.Espera || !esDeLaPersona(c.DeQuien) {
				continue
			}
			out = append(out, fmt.Sprintf("⏳ %s · %s: %s", f.Nombre, etapa, recortar(c.Bloqueo, maxTextoEspera)))
		}
	}
	return out
}

func esDeLaPersona(deQuien string) bool {
	return estado.DeLaPersona(deQuien)
}

// ContextoCiclo es lo que la IA recibe con el mensaje de la persona: qué pedidos de su sesión se retiraron, si el modo
// goal se encendió o se apagó, qué espera el panel y cómo reflejar lo que ella resuelva en el chat. Vacío si no hay nada
// nuevo.
func ContextoCiclo(root, sesion string, now time.Time) string {
	var partes []string
	partes = append(partes, tomarRetirados(root, sesion, now)...)
	if goal := tomarAvisoGoal(root, sesion); goal != "" {
		partes = append(partes, goal)
	}
	if esperas := contextoEsperas(root, sesion, now); esperas != "" {
		partes = append(partes, esperas)
	}
	if ediciones := flujo.EnviarTodos(root); ediciones != "" {
		partes = append(partes, ediciones)
	}
	return strings.Join(partes, "\n")
}

// contextoEsperas dice qué espera el panel de la persona que esta sesión todavía no sabe: solo lo nuevo, y lo ya dicho
// se cuenta (FND-339: volver a mandar la lista entera con cada cambio repetía un ⏳ viejo decenas de veces). Vacío si no
// hay nada nuevo.
func contextoEsperas(root, sesion string, now time.Time) string {
	esperas := Esperas(root, now)
	ruta, err := rutaEsperasDichas(root, sesion)
	if err != nil {
		return ""
	}
	dichas := map[string]bool{}
	if previa, err := os.ReadFile(ruta); err == nil {
		for _, l := range strings.Split(string(previa), "\n") {
			dichas[l] = true
		}
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err == nil {
		_ = os.WriteFile(ruta, []byte(strings.Join(esperas, "\n")), 0o600)
	}
	var nuevas []string
	for _, e := range esperas {
		if !dichas[e] {
			nuevas = append(nuevas, e)
		}
	}
	if len(nuevas) == 0 {
		return ""
	}
	conocidas, resto := len(esperas)-len(nuevas), ""
	if len(nuevas) > MaxEsperas {
		resto = fmt.Sprintf(" · y %d más", len(nuevas)-MaxEsperas)
		nuevas = nuevas[:MaxEsperas]
	}
	if conocidas > 0 {
		resto += fmt.Sprintf(" (más %d que ya conoces)", conocidas)
	}
	return "[qdd · panel] Espera a la persona: " + strings.Join(nuevas, " · ") + resto + ". " +
		"Si su mensaje lo acepta, rechaza, cambia o deja sin efecto, refléjalo ya: lo hizo ella → qdd consola descartar <tecla> --hecho; " +
		"ya no va → qdd consola descartar <tecla>; cambia → pídelo de nuevo; ⏳ → qdd_estado set; ficha → apruébala solo si ella lo dice."
}

// rutaEsperasDichas guarda, por sesión, lo que ya se le dijo: otra sesión del mismo proyecto no lo sabe todavía.
func rutaEsperasDichas(root, sesion string) (string, error) {
	ruta, err := RutaLocal(root, "ciclo-contexto")
	if err != nil || sesion == "" {
		return ruta, err
	}
	suma := sha256.Sum256([]byte(sesion))
	return ruta + "." + hex.EncodeToString(suma[:6]), nil
}

// HechoPorLaPersona marca hecho un pedido que la persona resolvió fuera del panel (lo dijo en el chat): sale de
// «▶ Para ti» como hecho y libera a los que lo esperan.
func HechoPorLaPersona(root, idOTecla, nota string, now time.Time) error {
	return conCola(root, now, func(cola []Pedido) ([]Pedido, error) {
		i := indiceDe(cola, idOTecla)
		if i < 0 {
			return nil, fmt.Errorf("no hay un pedido '%s' en la cola", idOTecla)
		}
		if cola[i].Estado == EstadoEjecutando {
			return nil, fmt.Errorf("el pedido %s se está ejecutando: espera a que termine", idOTecla)
		}
		fin := now
		cola[i].Estado, cola[i].Fin, cola[i].Codigo, cola[i].Aviso, cola[i].AvisoEn = EstadoHecho, &fin, 0, "", nil
		cola[i].Salida = strings.TrimSpace("hecho por la persona fuera del panel. " + nota)
		return cola, nil
	})
}

// indiceDe busca un pedido por su id o por la tecla con que lo ve la persona (entre los abiertos).
func indiceDe(cola []Pedido, idOTecla string) int {
	for i, p := range cola {
		if p.ID == idOTecla {
			return i
		}
	}
	for i, p := range cola {
		if p.Tecla == idOTecla && p.Abierto() {
			return i
		}
	}
	return -1
}
