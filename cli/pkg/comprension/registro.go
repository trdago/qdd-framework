package comprension

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Rule: Prohibido usar 'else'

// ErrNadaNuevo: el PR no trae nada nuevo y se integra como siempre, sin preguntas.
var ErrNadaNuevo = errors.New("el PR no trae nada nuevo (ni fichas nuevas o con otro objetivo, ni un título feat): se integra sin preguntas")

// Rechazo dice por qué un banco no sirve.
type Rechazo struct{ Motivos []string }

func (r *Rechazo) Error() string {
	return "las preguntas no sirven todavía:\n  - " + strings.Join(r.Motivos, "\n  - ")
}

// Registro es lo guardado de un PR. Vive en la carpeta central de QDD, fuera del repositorio: el panel y el relay no
// lo leen hasta que la persona responde (fase 2).
type Registro struct {
	Proyecto    string      `json:"proyecto"`
	Banco       Banco       `json:"banco"`
	Preparado   time.Time   `json:"preparado"`
	RelatoLeido *time.Time  `json:"relato_leido,omitempty"`
	Respuestas  []Respuesta `json:"respuestas,omitempty"`
	// Intento cuenta las tarjetas de este PR desde que un punto quedó sin entender: 0 o 1 es la primera.
	Intento int `json:"intento,omitempty"`
	// OtraPedida es cuándo la persona pidió otra oportunidad con un punto sin entender.
	OtraPedida *time.Time `json:"otra_pedida,omitempty"`
}

// ErrSinPreguntas: el PR no tiene preguntas preparadas.
var ErrSinPreguntas = errors.New("el PR no tiene preguntas preparadas")

// Preparar revisa el banco contra lo que trae el PR, lo baraja y lo guarda en <raiz>/comprension/<proyecto>/<pr>.json.
// Devuelve la ruta.
func Preparar(raiz, proyecto string, b Banco, n Novedad, r *rand.Rand, ahora time.Time) (string, error) {
	if b.PR <= 0 {
		return "", errors.New("falta el número del PR")
	}
	if !n.Nueva() {
		return "", ErrNadaNuevo
	}
	if motivos := Revisar(b, n); len(motivos) > 0 {
		return "", &Rechazo{Motivos: motivos}
	}
	intento, repetidas := intentoDe(raiz, proyecto, b)
	if len(repetidas) > 0 {
		return "", &Rechazo{Motivos: repetidas}
	}
	reg := Registro{Proyecto: proyecto, Banco: Barajar(b, r), Preparado: ahora, Intento: intento}
	return rutaDe(raiz, proyecto, b.PR), Guardar(raiz, reg)
}

func rutaDe(raiz, proyecto string, pr int) string {
	return filepath.Join(raiz, "comprension", proyecto, strconv.Itoa(pr)+".json")
}

// Cargar lee el registro de un PR; ErrSinPreguntas si no tiene.
func Cargar(raiz, proyecto string, pr int) (Registro, error) {
	datos, err := os.ReadFile(rutaDe(raiz, proyecto, pr))
	if os.IsNotExist(err) {
		return Registro{}, ErrSinPreguntas
	}
	if err != nil {
		return Registro{}, err
	}
	var r Registro
	if err := json.Unmarshal(datos, &r); err != nil {
		return Registro{}, fmt.Errorf("registro del PR #%d: %w", pr, err)
	}
	return r, nil
}

// Guardar escribe el registro entero de una vez (archivo temporal y rename): una lectura nunca ve uno a medias.
func Guardar(raiz string, r Registro) error {
	ruta := rutaDe(raiz, r.Proyecto, r.Banco.PR)
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return err
	}
	datos, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

// Listar devuelve los registros de un proyecto, del PR más reciente al más antiguo.
func Listar(raiz, proyecto string) ([]Registro, error) {
	archivos, err := filepath.Glob(filepath.Join(raiz, "comprension", proyecto, "*.json"))
	if err != nil {
		return nil, err
	}
	var registros []Registro
	for _, a := range archivos {
		datos, err := os.ReadFile(a)
		if err != nil {
			return nil, err
		}
		var r Registro
		if err := json.Unmarshal(datos, &r); err != nil {
			return nil, fmt.Errorf("%s: %w", a, err)
		}
		registros = append(registros, r)
	}
	sort.Slice(registros, func(i, j int) bool { return registros[i].Banco.PR > registros[j].Banco.PR })
	return registros, nil
}

// Resumen es una línea por PR, sin preguntas, alternativas ni correctas.
func Resumen(r Registro) string {
	fecha := r.Preparado.Local().Format("2006-01-02 15:04")
	if len(r.Banco.Puntos) == puntosPorPR {
		return fmt.Sprintf("#%d · una tarjeta · preparado %s · %s", r.Banco.PR, fecha, r.Constancia())
	}
	negocio := 0
	for _, p := range r.Banco.Puntos {
		if p.Tipo == TipoNegocio {
			negocio++
		}
	}
	tecnicos := len(r.Banco.Puntos) - negocio
	return fmt.Sprintf("#%d · %d puntos (%d de negocio, %d %s) · preparado %s · %s",
		r.Banco.PR, len(r.Banco.Puntos), negocio, tecnicos, plural(tecnicos, "técnico", "técnicos"), fecha, r.Constancia())
}

func plural(n int, uno, varios string) string {
	if n == 1 {
		return uno
	}
	return varios
}

// ClaveProyecto nombra la carpeta de un proyecto: su nombre y 8 hexadecimales de su ruta, para que dos carpetas con
// el mismo nombre no se mezclen.
func ClaveProyecto(dirAbs string) string {
	suma := sha256.Sum256([]byte(filepath.Clean(dirAbs)))
	return filepath.Base(dirAbs) + "-" + hex.EncodeToString(suma[:4])
}

// intentoDe: si el registro anterior del PR quedó sin entender, la tarjeta nueva es el intento siguiente y no puede
// repetir una pregunta que la persona ya respondió, porque ya vio su respuesta. Si no, sigue en el mismo intento.
func intentoDe(raiz, proyecto string, b Banco) (int, []string) {
	previo, err := Cargar(raiz, proyecto, b.PR)
	if err != nil {
		return 0, nil
	}
	if previo.Paso().Tipo != PasoSinEntender {
		return previo.Intento, nil
	}
	vistas := map[string]bool{}
	for _, p := range previo.Banco.Puntos {
		vistas[normalizar(p.Principal.Texto)], vistas[normalizar(p.Reserva.Texto)] = true, true
	}
	var repetidas []string
	for _, p := range b.Puntos {
		for _, q := range []Pregunta{p.Principal, p.Reserva} {
			if vistas[normalizar(q.Texto)] {
				repetidas = append(repetidas, fmt.Sprintf("la pregunta «%s» ya la respondió la persona y vio su respuesta: escribe una distinta", q.Texto))
			}
		}
	}
	return max(previo.Intento, 1) + 1, repetidas
}
