// Package estado implementa el estado por frente en archivo (RFC 0006, blueprint estado-por-tareas, antes estado-por-frente; destino «archivo»):
// la tabla de frentes × etapas en .qdd/project/estado.yaml, su lector automático y sus vistas para la consola.
package estado

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Rule: Prohibido usar 'else'

// Ruta del archivo de estado, relativa a la raíz del proyecto.
const Ruta = ".qdd/project/estado.yaml"

// Formato del archivo: 1 es la tabla plana; 2 suma objetivos y dependencias (lo escribe Save solo si los hay, para que
// un qdd anterior lea igual un tablero plano y rechace uno que no sabría guardar sin perderlos).
const (
	Formato             = 1
	FormatoConObjetivos = 2
)

// Estados cerrados de una celda. SinEmpezar es una etapa que todavía no se toca; NoAplica, una que esta tarea no
// necesita (FND-085).
const (
	Hecho      = "✅"
	Espera     = "⏳"
	Falla      = "❌"
	NoAplica   = "—"
	SinEmpezar = "·"
)

// Estados de un frente.
const (
	EstadoAbierto    = "abierto"
	EstadoCerrado    = "cerrado"
	EstadoDescartado = "descartado"
)

// RecienCerrado: cuánto tiempo sigue a la vista un frente cerrado con el alcance «abiertos».
const RecienCerrado = 7 * 24 * time.Hour

// Celda es el valor de un frente en una etapa.
type Celda struct {
	Estado             string `yaml:"estado"`
	Evidencia          string `yaml:"evidencia,omitempty"`
	Bloqueo            string `yaml:"bloqueo,omitempty"`
	DeQuien            string `yaml:"de_quien,omitempty"`
	Falla              string `yaml:"falla,omitempty"`
	RequiereAprobacion string `yaml:"requiere_aprobacion,omitempty"`
	Aprobado           bool   `yaml:"aprobado,omitempty"`
	// Verifica es la verificación tipada con que un ⏳ se responde solo (verificar.go); vacía si no.
	Verifica string `yaml:"verifica,omitempty"`
	// Pide es lo que un ⏳ de la persona le pide (pide.go): decidir, verificar o hacer; vacío en uno anterior.
	Pide string `yaml:"pide,omitempty"`
	// ParaQue y Espero: las secciones de una pregunta a la persona en «Para ti» (formato.go); vacías en una anterior.
	ParaQue string `yaml:"para_que,omitempty"`
	Espero  string `yaml:"espero,omitempty"`
	// Opciones: los botones de un ⏳ que pide decidir (opciones.go, FND-409); vacías en uno sin opciones.
	Opciones []string `yaml:"opciones,omitempty"`
}

// Frente es una fila de la tabla.
type Frente struct {
	ID           string   `yaml:"id"`
	Nombre       string   `yaml:"nombre"`
	Estado       string   `yaml:"estado"`
	CerradoEl    string   `yaml:"cerrado_el,omitempty"`
	MotivoCierre string   `yaml:"motivo_cierre,omitempty"`
	Objetivo     string   `yaml:"objetivo,omitempty"`
	DependeDe    []string `yaml:"depende_de,omitempty"`
	// Modulo es la ficha cuyas rutas toca la tarea, y TocadaEl la hora de su última celda (RFC 0017 §2): con los dos,
	// qdd estado check avisa de commits nuevos y el contexto pide revisarla si la ficha cambió (tablero_atras.go).
	// Opcionales y sin subir el formato: un qdd anterior los lee sin error y, si escribe, los pierde y deja de opinar.
	Modulo   string           `yaml:"modulo,omitempty"`
	TocadaEl string           `yaml:"tocada_el,omitempty"`
	Celdas   map[string]Celda `yaml:"celdas"`
}

// Estado es el archivo completo.
type Estado struct {
	Formato     int                 `yaml:"formato"`
	Etapas      []string            `yaml:"etapas"`
	Ciclos      map[string][]string `yaml:"ciclos,omitempty"` // otros ciclos con sus etapas (ciclos.go)
	Actualizado string              `yaml:"actualizado,omitempty"`
	Objetivos   []Objetivo          `yaml:"objetivos,omitempty"`
	Frentes     []Frente            `yaml:"frentes"`
}

// NormalizarEstado acepta el emoji o un alias escribible (ok, espera, falla, na, sin-empezar) y devuelve el estado cerrado; "" si no
// es ninguno.
func NormalizarEstado(s string) string {
	v := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(s, "️", "")))
	switch v {
	case Hecho, "ok", "hecho":
		return Hecho
	case Espera, "espera", "curso", "en-curso":
		return Espera
	case Falla, "falla", "error", "x":
		return Falla
	case NoAplica, "na", "-", "n/a", "no-aplica":
		return NoAplica
	case SinEmpezar, "sin-empezar", ".", "pendiente":
		return SinEmpezar
	}
	return ""
}

// Parse lee el archivo de estado.
func Parse(data []byte) (Estado, error) {
	var e Estado
	if err := yaml.Unmarshal(data, &e); err != nil {
		return Estado{}, fmt.Errorf("estado.yaml ilegible: %w", err)
	}
	if e.Formato != Formato && e.Formato != FormatoConObjetivos && e.Formato != FormatoConCiclos {
		return Estado{}, fmt.Errorf("estado.yaml: formato %d no soportado (se espera %d, %d o %d; uno más nuevo pide actualizar qdd)", e.Formato, Formato, FormatoConObjetivos, FormatoConCiclos)
	}
	return e, nil
}

// Load lee el archivo de estado de la raíz del proyecto. Mientras su contenido no cambie, no lo vuelve a parsear
// (parseRecordado).
func Load(root string) (Estado, error) {
	ruta := filepath.Join(root, Ruta)
	data, err := os.ReadFile(ruta)
	if err != nil {
		return Estado{}, err
	}
	return parseRecordado(ruta, data)
}

// Save escribe el archivo de forma atómica (temporal + rename): nunca queda a medias.
func Save(root string, e Estado) error {
	e.Formato = Formato
	if e.usaFormato2() {
		e.Formato = FormatoConObjetivos
	}
	if e.usaCiclos() {
		e.Formato = FormatoConCiclos
	}
	data, err := yaml.Marshal(e)
	if err != nil {
		return err
	}
	dest := filepath.Join(root, Ruta)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".estado-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append([]byte("# Estado por tarea (RFC 0006). Se edita con 'qdd estado set' y 'qdd estado cerrar'.\n"), data...)); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}

// Abiertos devuelve los frentes abiertos.
func (e Estado) Abiertos() []Frente {
	var out []Frente
	for _, f := range e.Frentes {
		if f.Estado == EstadoAbierto {
			out = append(out, f)
		}
	}
	return out
}

// Alcance de la tabla (pregunta «alcance» del blueprint).
type Alcance string

const (
	AlcanceAbiertos Alcance = "abiertos"
	AlcanceTodos    Alcance = "todos"
)

// EnAlcance: los abiertos siempre; los cerrados, con «todos» o si se cerraron hace menos de RecienCerrado.
func (f Frente) EnAlcance(alcance Alcance, now time.Time) bool {
	if f.Estado == EstadoAbierto || alcance == AlcanceTodos {
		return true
	}
	t, err := time.Parse(time.RFC3339, f.CerradoEl)
	if err != nil {
		return false
	}
	return now.Sub(t) < RecienCerrado
}

func (f Frente) tiene(estado string) bool {
	for _, c := range f.Celdas {
		if NormalizarEstado(c.Estado) == estado {
			return true
		}
	}
	return false
}

func (e Estado) buscar(id string) int {
	for i, f := range e.Frentes {
		if f.ID == id {
			return i
		}
	}
	return -1
}

// idDeTarea: el id tal cual si existe; si no, el de la única tarea abierta con ese nombre, sin tildes ni mayúsculas
// (FND-343).
func (e Estado) idDeTarea(ref string) string {
	if e.buscar(ref) >= 0 {
		return ref
	}
	var ids []string
	for _, f := range e.Abiertos() {
		if mismaClave(f.Nombre, ref) {
			ids = append(ids, f.ID)
		}
	}
	if len(ids) != 1 {
		return ref
	}
	return ids[0]
}

// CeldaDe devuelve el id de la tarea y el nombre de la etapa como los escribe el archivo, entendiendo lo que entiende set
// (el nombre de la tarea, la etapa sin tildes); lo que no reconoce vuelve tal cual.
func CeldaDe(root, tarea, etapa string) (string, string) {
	e, err := Load(root)
	if err != nil {
		return tarea, etapa
	}
	tarea = e.idDeTarea(tarea)
	i := e.buscar(tarea)
	if i < 0 {
		return tarea, etapa
	}
	return tarea, e.etapaDe(e.Frentes[i], etapa)
}

// etapaDe: la etapa de la tarea tal cual, o la única que calza escrita sin tildes, mayúsculas ni espacios
// («validacion-real» es «Validación real», FND-343, MEJ-121).
func (e Estado) etapaDe(f Frente, etapa string) string {
	if e.tieneEtapa(f, etapa) {
		return etapa
	}
	var calzan []string
	for _, et := range e.EtapasDe(f) {
		if mismaClave(et, etapa) {
			calzan = append(calzan, et)
		}
	}
	if len(calzan) != 1 {
		return etapa
	}
	return calzan[0]
}

func mismaClave(a, b string) bool {
	ka := strings.Join(palabras(a), "-")
	return ka != "" && ka == strings.Join(palabras(b), "-")
}

// tieneEtapa: la etapa es de las de la tarea (las de su ciclo).
func (e Estado) tieneEtapa(f Frente, etapa string) bool {
	return contiene(e.EtapasDe(f), etapa)
}
