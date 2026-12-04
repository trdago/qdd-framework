package estado

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/candado"
)

// Rule: Prohibido usar 'else'
// Tarea en curso (RFC 0006 §3.13, blueprint estado-por-tareas): el agente declara la tarea que trabaja y cada señal de
// vida (una herramienta del agente, un subagente o un comando externo) la hace latir. Es actividad, no estado: vive en
// RutaLocal(root, CarpetaActividad), fuera del repositorio, y estado.yaml no cambia. No va en .qdd/working: ese es el
// archivo con el comando qdd en curso (FND-079). Sin pulso durante VidaActividad, la tarea
// deja de estar en curso, así un agente que se cae no la deja encendida.

const (
	CarpetaActividad = "actividad"
	VidaActividad    = 120 * time.Second

	FuenteAgente    = "agente"
	FuenteSubagente = "subagente"
	FuenteComando   = "comando"
)

// Actividad es la señal de vida de una tarea; las horas van en RFC 3339.
type Actividad struct {
	Desde  string `json:"desde"`
	Pulso  string `json:"pulso"`
	Fuente string `json:"fuente"`
	Quien  string `json:"quien,omitempty"`
	// Sesion es la sesión de la IA que encendió la tarea; vacía si esa IA no da un id (FND-153).
	Sesion string `json:"sesion,omitempty"`
}

// SesionActual es el id de la sesión de Claude Code que corre este proceso; vacío en cualquier otra IA o en una terminal.
func SesionActual() string {
	return os.Getenv("CLAUDE_CODE_SESSION_ID")
}

// TareaDeLaSesion es la última tarea activada si sigue en curso y la encendió esta sesión; si no, "". Varias sesiones
// comparten el archivo, así que la última activada puede ser de otra (FND-153).
func TareaDeLaSesion(a Actividades, sesion string, now time.Time) string {
	if act, ok := a.Tareas[a.Ultima]; ok && act.viva(now) && act.Sesion == sesion {
		return a.Ultima
	}
	return ""
}

// Actividades es el archivo: Ultima es la última tarea activada, la que late con un pulso sin id.
type Actividades struct {
	Formato int                  `json:"formato"`
	Ultima  string               `json:"ultima,omitempty"`
	Tareas  map[string]Actividad `json:"tareas"`
}

// LeerActividad devuelve la actividad del proyecto; sin archivo legible no hay tareas en curso.
func LeerActividad(root string) Actividades {
	a := Actividades{Formato: 1, Tareas: map[string]Actividad{}}
	ruta, err := RutaLocal(root, CarpetaActividad)
	if err != nil {
		return a
	}
	data, err := os.ReadFile(ruta)
	if err != nil {
		return a
	}
	var leida Actividades
	if json.Unmarshal(data, &leida) != nil || leida.Tareas == nil {
		return a
	}
	leida.Formato = 1
	return leida
}

// viva dice si el último pulso es de hace menos de VidaActividad.
func (a Actividad) viva(now time.Time) bool {
	t, err := time.Parse(time.RFC3339, a.Pulso)
	return err == nil && now.Sub(t) < VidaActividad
}

// EnCurso devuelve las tareas con un pulso de hace menos de VidaActividad.
func EnCurso(a Actividades, now time.Time) map[string]Actividad {
	en := map[string]Actividad{}
	for id, act := range a.Tareas {
		if act.viva(now) {
			en[id] = act
		}
	}
	return en
}

// tareaAbierta comprueba que el id sea una tarea abierta de estado.yaml.
func tareaAbierta(root, id string) error {
	e, err := Load(root)
	if err != nil {
		return err
	}
	if err := e.ValidarTarea(id); err != nil {
		return err
	}
	i := e.buscar(id)
	if e.Frentes[i].Estado != EstadoAbierto {
		return fmt.Errorf("la tarea %q está %s", id, enFemenino(e.Frentes[i].Estado))
	}
	return nil
}

// resolverTarea: el id de la tarea abierta que se nombra por su nombre, como la ve la IA en el tablero (FND-343); si no
// calza con una sola, la referencia tal cual (y el error de siempre sugiere la que era).
func resolverTarea(root, ref string) string {
	e, err := Load(root)
	if err != nil {
		return ref
	}
	return e.idDeTarea(ref)
}

// enFemenino: el estado de un frente («cerrado», «descartado») dicho de una tarea (FND-292).
func enFemenino(estado string) string {
	if base, ok := strings.CutSuffix(estado, "o"); ok {
		return base + "a"
	}
	return estado
}

// quienHerramienta: «quién» nombra la herramienta que trabaja (claude-code, mcp), nunca a una persona: sin espacios,
// mayúsculas ni datos personales (FND-276).
var quienHerramienta = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,39}$`)

// Activar deja la tarea en curso: la declara el agente al empezar a trabajarla.
func Activar(root, id, quien string, now time.Time) error {
	if quien != "" && (!quienHerramienta.MatchString(quien) || secretoODatoPersonal.MatchString(quien)) {
		return fmt.Errorf("--quien nombra la herramienta que la trabaja (p. ej. claude-code), no a una persona: la actividad no guarda datos personales")
	}
	soltar, err := bloquearActividad(root)
	if err != nil {
		return err
	}
	defer soltar()
	id = resolverTarea(root, id)
	if err := tareaAbierta(root, id); err != nil {
		return err
	}
	a := LeerActividad(root)
	hora := now.Format(time.RFC3339)
	a.Tareas[id] = Actividad{Desde: hora, Pulso: hora, Fuente: FuenteAgente, Quien: quien, Sesion: SesionActual()}
	a.Ultima = id
	return guardarActividad(root, a, now)
}

// Terminar apaga la tarea; si no estaba en curso no hace nada.
func Terminar(root, id string) error {
	soltar, err := bloquearActividad(root)
	if err != nil {
		return err
	}
	defer soltar()
	id = resolverTarea(root, id)
	a := LeerActividad(root)
	if _, ok := a.Tareas[id]; !ok {
		return nil
	}
	delete(a.Tareas, id)
	if a.Ultima == id {
		a.Ultima = ""
	}
	return guardarActividad(root, a, time.Time{})
}

// Pulsar deja una señal de vida y devuelve la tarea que latió. Sin id late la última activada si sigue en curso (y si
// no, no hace nada: el mod pulsa en cada herramienta sin saber cuál es). Con id, la tarea tiene que estar abierta y el
// pulso la enciende si estaba apagada (un comando externo que trabaja en ella).
func Pulsar(root, id, fuente string, now time.Time) (string, error) {
	if fuente != FuenteAgente && fuente != FuenteSubagente && fuente != FuenteComando {
		return "", fmt.Errorf("fuente %q: debe ser %s, %s o %s", fuente, FuenteAgente, FuenteSubagente, FuenteComando)
	}
	soltar, err := bloquearActividad(root)
	if err != nil {
		return "", err
	}
	defer soltar()
	a := LeerActividad(root)
	hora := now.Format(time.RFC3339)
	if id == "" {
		act, ok := a.Tareas[a.Ultima]
		if !ok || !act.viva(now) {
			return "", nil
		}
		act.Pulso, act.Fuente = hora, fuente
		a.Tareas[a.Ultima] = act
		return a.Ultima, guardarActividad(root, a, now)
	}
	id = resolverTarea(root, id)
	if err := tareaAbierta(root, id); err != nil {
		return "", err
	}
	act, ok := a.Tareas[id]
	if !ok || !act.viva(now) {
		act = Actividad{Desde: hora, Sesion: SesionActual()}
	}
	act.Pulso, act.Fuente = hora, fuente
	a.Tareas[id] = act
	return id, guardarActividad(root, a, now)
}

// bloquearActividad: leer, cambiar y escribir la actividad es uno a la vez entre procesos; los pulsos corren en
// segundo plano, uno por herramienta, y sin esto uno que leyó antes borraba lo que otro escribió (FND-097).
func bloquearActividad(root string) (func(), error) {
	dest, err := RutaLocal(root, CarpetaActividad)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return nil, err
	}
	return candado.Tomar(dest+".lock", 2*time.Second, "la actividad")
}

// guardarActividad limpia las tareas vencidas (con now cero no limpia) y escribe de forma atómica.
func guardarActividad(root string, a Actividades, now time.Time) error {
	if !now.IsZero() {
		for id, act := range a.Tareas {
			if !act.viva(now) {
				delete(a.Tareas, id)
			}
		}
	}
	if _, ok := a.Tareas[a.Ultima]; !ok {
		a.Ultima = ""
	}
	a.Formato = 1
	data, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	dest, err := RutaLocal(root, CarpetaActividad)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".actividad-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}
