package estado

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Rule: Prohibido usar 'else'
// Escritura validada: 'set', 'cerrar' e 'init' nunca dejan un archivo que no pase el lector automático en el frente
// que tocan, y escriben de forma atómica.

// Cambio es una celda nueva (o reemplazada) de un frente.
type Cambio struct {
	Frente             string
	Nombre             string
	Etapa              string
	Estado             string
	Evidencia          string
	Bloqueo            string
	DeQuien            string
	Falla              string
	RequiereAprobacion string
	// Verifica: un ⏳ que qdd revisa solo (verificar.go), p. ej. «npm:qdd-framework@2.10.0-rc.43».
	Verifica string
	// Pide: qué le pide a la persona un ⏳ suyo (pide.go).
	Pide string
	// ParaQue y Espero: «Para qué» y «Qué espero de ti» de una pregunta a la persona (formato.go).
	ParaQue string
	Espero  string
	// Opciones: los botones de un ⏳ que pide decidir (opciones.go, FND-409).
	Opciones []string
	// AunqueExista crea la tarea aunque su nombre repita el de una abierta (FND-109).
	AunqueExista bool
	// PideAprobacion: el cambio pide la aprobación a la persona (--aprobado); sin quién la da, la da la persona (FND-348).
	PideAprobacion bool
}

// ComandoInit es el comando que se le da a la persona: sin ficha que defina las etapas, 'qdd estado init' solo falla (FND-147).
const ComandoInit = `qdd estado init --etapas "Código,Pruebas,Producción"`

// ErrSinArchivo: el proyecto todavía no tiene estado.yaml (se crea con Init).
var ErrSinArchivo = errors.New("el proyecto no tiene " + Ruta + ": créalo con '" + ComandoInit + "'")

// Init crea el archivo con sus etapas. Falla si ya existe.
func Init(root string, etapas []string, now time.Time) error {
	if len(etapas) == 0 {
		return errors.New("init necesita al menos una etapa")
	}
	if _, err := os.Stat(filepath.Join(root, Ruta)); err == nil {
		return fmt.Errorf("%s ya existe", Ruta)
	}
	return Save(root, Estado{Formato: Formato, Etapas: etapas, Actualizado: now.Format(time.RFC3339), Frentes: []Frente{}})
}

func cargarParaEscribir(root string) (Estado, error) {
	e, err := Load(root)
	if errors.Is(err, os.ErrNotExist) {
		return Estado{}, ErrSinArchivo
	}
	return e, err
}

// Set actualiza una celda; crea la tarea solo con nombre y un id de QDD (FND-109: nombrar una tarea no la crea). La
// aprobación pendiente se conserva aunque el cambio no la repita: un set no la salta (EPF-C06).
func Set(root string, c Cambio, now time.Time) error {
	e, err := cargarParaEscribir(root)
	if err != nil {
		return err
	}
	destino := Frente{ID: c.Frente}
	if i := e.buscar(c.Frente); i >= 0 {
		destino = e.Frentes[i]
	}
	if err := e.puedeNombrar(c.Frente, c.Nombre, c.AunqueExista); err != nil {
		return err
	}
	c.Etapa = e.etapaDe(destino, c.Etapa)
	if !e.tieneEtapa(destino, c.Etapa) {
		return errEtapaAjena(e, destino, c.Etapa)
	}
	if !PideValido(c.Pide) {
		return errors.New(FaltaPide(c))
	}
	estado := NormalizarEstado(c.Estado)
	if estado == "" {
		return fmt.Errorf("estado %q: usa ✅ ⏳ ❌ — · (o ok, espera, falla, na, sin-empezar)", c.Estado)
	}
	i := e.buscar(c.Frente)
	if i < 0 {
		e.Frentes = append(e.Frentes, frenteNuevo(e, c))
		i = len(e.Frentes) - 1
	}
	if c.Nombre != "" {
		e.Frentes[i].Nombre = c.Nombre
	}
	verifica, bloqueo, err := conVerificacion(c, estado)
	if err != nil {
		return err
	}
	anterior := e.Frentes[i].Celdas[c.Etapa]
	celda := Celda{Estado: estado, Evidencia: c.Evidencia, Bloqueo: bloqueo, DeQuien: c.DeQuien, Falla: c.Falla,
		RequiereAprobacion: anterior.RequiereAprobacion, Aprobado: aprobacionVigente(anterior, estado, c.Evidencia), Verifica: verifica, Pide: pideDe(c, estado),
		ParaQue: mientrasEspera(c.ParaQue, estado), Espero: mientrasEspera(c.Espero, estado), Opciones: opcionesDe(c, estado)}
	if c.RequiereAprobacion != "" {
		celda.RequiereAprobacion = c.RequiereAprobacion
	}
	// Pedir la aprobación sin decir quién la da la deja esperando a la persona: si no, el 🔑 no tendría nada que
	// aprobar y fallaría con «no espera aprobación» (FND-348).
	if c.PideAprobacion && celda.RequiereAprobacion == "" {
		celda.RequiereAprobacion = "persona"
	}
	e.Frentes[i].Celdas[c.Etapa] = celda
	e.Frentes[i].TocadaEl = now.Format(time.RFC3339)
	return guardarValidado(root, e, c.Frente, now)
}

func frenteNuevo(e Estado, c Cambio) Frente {
	nombre := c.Nombre
	if nombre == "" {
		nombre = c.Frente
	}
	f := Frente{ID: c.Frente, Nombre: nombre, Estado: EstadoAbierto, Celdas: map[string]Celda{}}
	for _, etapa := range e.Etapas {
		f.Celdas[etapa] = Celda{Estado: SinEmpezar}
	}
	return f
}

// Cerrar cierra (o descarta) un frente con su motivo (EPF-C05).
func Cerrar(root, frente, motivo string, descartado bool, now time.Time) error {
	if strings.TrimSpace(motivo) == "" {
		return errors.New("cerrar una tarea exige su motivo (--motivo)")
	}
	e, err := cargarParaEscribir(root)
	if err != nil {
		return err
	}
	if err := e.ValidarTarea(frente); err != nil {
		return err
	}
	i := e.buscar(frente)
	e.Frentes[i].Estado = EstadoCerrado
	if descartado {
		e.Frentes[i].Estado = EstadoDescartado
	}
	e.Frentes[i].MotivoCierre = motivo
	e.Frentes[i].CerradoEl = now.Format(time.RFC3339)
	if err := guardarValidado(root, e, frente, now); err != nil {
		return err
	}
	// Una tarea cerrada o descartada deja de estar en curso (§3.13); la actividad es local y su falla no deshace el cierre.
	_ = Terminar(root, frente)
	return nil
}

// guardarValidado escribe solo si el frente tocado cumple las invariantes. Las violaciones de otros frentes no bloquean
// (se ven con 'check'), para no impedir arreglar un frente por culpa de otro.
func guardarValidado(root string, e Estado, frente string, now time.Time) error {
	return guardarTareasValidadas(root, e, []string{frente}, now)
}

// guardarTareasValidadas es guardarValidado de varias tareas: las que reformó un cambio de ciclo (FND-270).
func guardarTareasValidadas(root string, e Estado, tareas []string, now time.Time) error {
	if propias := violacionesDe(e, tareas); len(propias) > 0 {
		return fmt.Errorf("no se escribió: %s", strings.Join(propias, "; "))
	}
	e.Actualizado = now.Format(time.RFC3339)
	return Save(root, e)
}

// violacionesDe son las violaciones de esas tareas; las de las demás no bloquean.
func violacionesDe(e Estado, tareas []string) []string {
	tocada := map[string]bool{}
	for _, id := range tareas {
		tocada[id] = true
	}
	var propias []string
	for _, v := range Check(e, nil) {
		if tocada[v.Frente] {
			propias = append(propias, v.String())
		}
	}
	return propias
}

// errEtapaAjena nombra las etapas de la tarea; con ciclos, también su ciclo (EPT-K02).
func errEtapaAjena(e Estado, f Frente, etapa string) error {
	etapas := strings.Join(e.EtapasDe(f), ", ")
	if !e.usaCiclos() {
		return fmt.Errorf("la etapa %q no está en el archivo (etapas: %s)", etapa, etapas)
	}
	return fmt.Errorf("la etapa %q no es del ciclo «%s» de la tarea %s (etapas: %s)", etapa, e.CicloDe(f), f.ID, etapas)
}

// puedeNombrar: una tarea que existe se usa tal cual; una que no, se crea solo con nombre, un id de QDD y sin repetir
// una abierta. Sin nombre es una referencia equivocada: el error sugiere la que era.
func (e Estado) puedeNombrar(id, nombre string, aunqueExista bool) error {
	if e.buscar(id) >= 0 {
		return nil
	}
	if strings.TrimSpace(nombre) == "" {
		return e.ValidarTarea(id)
	}
	return e.puedeCrear(id, nombre, aunqueExista)
}

// aprobacionVigente: un set nunca da una aprobación, solo conserva la que hay. La de un ✅ vale para ese ✅: si la celda
// ya estaba en ✅ y cambia de evidencia (otra versión) o de estado, el siguiente ✅ necesita la suya.
func aprobacionVigente(anterior Celda, estado, evidencia string) bool {
	if !anterior.Aprobado || NormalizarEstado(anterior.Estado) != Hecho {
		return anterior.Aprobado
	}
	return estado == Hecho && anterior.Evidencia == evidencia
}

// Aprobar da la aprobación que una celda espera. La llama solo «qdd estado aprobar», que exige el «s  Sí» de la persona
// en su pedido o su terminal: ni un set ni la IA aprueban. Entiende la tarea y la etapa como set (FND-348).
func Aprobar(root, frente, etapa string, now time.Time) error {
	e, err := cargarParaEscribir(root)
	if err != nil {
		return err
	}
	frente = e.idDeTarea(frente)
	i := e.buscar(frente)
	if i < 0 {
		return fmt.Errorf("no hay una tarea %q", frente)
	}
	etapa = e.etapaDe(e.Frentes[i], etapa)
	c, ok := e.Frentes[i].Celdas[etapa]
	if !ok || c.RequiereAprobacion == "" {
		return fmt.Errorf("%s › %s no espera aprobación", frente, etapa)
	}
	c.Aprobado = true
	e.Frentes[i].Celdas[etapa] = c
	e.Frentes[i].TocadaEl = now.Format(time.RFC3339)
	return guardarValidado(root, e, frente, now)
}
