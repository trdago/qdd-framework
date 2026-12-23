package estado

import (
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// Formato de las preguntas de «Para ti» (pedido de la persona, 2026-12-06: «deberían ser auto explicativas con un
// formato definido … el objetivo, cuál es la pregunta y qué esperas de mí … que entienda cualquier persona si lo ve hoy
// o en 3 meses más»). Las tarjetas antes de integrar ya lo traían; los ⏳ que le preguntan algo a la persona seguían en
// una línea cortada, sin «Para qué» ni «Qué espero de ti».
func TestFaltaFormato_UnaPreguntaALaPersonaTraeSusTresSecciones(t *testing.T) {
	pregunta := Cambio{Estado: "espera", DeQuien: "persona", Pide: PideDecidir, Bloqueo: "¿Cuántos mensajes marca el contador de Supabase ese día?"}
	if falta := FaltaFormato(pregunta); !strings.Contains(falta, "Para qué") || !strings.Contains(falta, "Qué espero de ti") {
		t.Fatalf("sin secciones se aceptó o no dice cuáles faltan: %q", falta)
	}
	completa := pregunta
	completa.ParaQue = "Comprobar que qdd cuenta los mensajes igual que Supabase, que es quien cobra por ellos."
	completa.Espero = "Que me escribas el número que ves en el contador de mensajes en tiempo real de ese día."
	if falta := FaltaFormato(completa); falta != "" {
		t.Fatalf("una pregunta completa: %s", falta)
	}
	for _, viejo := range []string{"como te dije en el chat", "lo que vimos hoy", "el PR #398", "la tarea MEJ-028"} {
		c := completa
		c.ParaQue = "Para cerrar " + viejo + "."
		if falta := FaltaFormato(c); !strings.Contains(falta, "3 meses") {
			t.Errorf("«%s» no se entiende en 3 meses y se aceptó: %q", viejo, falta)
		}
	}
	for _, noPregunta := range []Cambio{
		{Estado: "espera", DeQuien: "qdd-movile", Bloqueo: "¿Lo probaste en el teléfono?"},
		{Estado: "espera", DeQuien: "persona", Bloqueo: "Espera el CI del PR #12"},
		{Estado: "ok", Evidencia: "go test ./... pasa"},
	} {
		if falta := FaltaFormato(noPregunta); falta != "" {
			t.Errorf("%+v no le pregunta nada a la persona: %s", noPregunta, falta)
		}
	}
}

func TestSet_GuardaLasSeccionesSoloMientrasEspera(t *testing.T) {
	root := t.TempDir()
	if err := Init(root, []string{"Código", "Pruebas"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	c := Cambio{Frente: "panel", Nombre: "Panel", Etapa: "Pruebas", Estado: "espera", DeQuien: "persona", Bloqueo: "¿Funciona el botón?", Pide: PideVerificar,
		ParaQue: "Saber si el botón nuevo sirve antes de publicarlo.", Espero: "Que lo toques una vez y me digas si abrió la ventana."}
	if err := Set(root, c, time.Now()); err != nil {
		t.Fatal(err)
	}
	e, _ := Load(root)
	celda := e.Frentes[0].Celdas["Pruebas"]
	if celda.ParaQue != c.ParaQue || celda.Espero != c.Espero {
		t.Fatalf("la celda no guardó las secciones: %+v", celda)
	}
	if err := Set(root, Cambio{Frente: "panel", Etapa: "Pruebas", Estado: "ok", Evidencia: "la persona lo probó", ParaQue: "x", Espero: "y"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	e, _ = Load(root)
	if celda := e.Frentes[0].Celdas["Pruebas"]; celda.ParaQue != "" || celda.Espero != "" {
		t.Fatalf("un ✅ conservó las secciones: %+v", celda)
	}
}
