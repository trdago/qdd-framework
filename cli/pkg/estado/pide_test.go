package estado

import (
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'

// «Para ti» por verbo (elegido con la opción recomendada, 2026-11-26): un ⏳ que le pregunta algo a la persona dice qué le
// pide: decidir, verificar o hacer.
func TestFaltaPide_UnaPreguntaALaPersonaDiceQuePide(t *testing.T) {
	pregunta := Cambio{Estado: "espera", DeQuien: "persona", Bloqueo: "¿Ves la ventana nueva en el panel?"}
	if FaltaPide(pregunta) == "" {
		t.Fatal("una pregunta a la persona sin pide se aceptó")
	}
	for _, p := range []string{PideDecidir, PideVerificar, PideHacer} {
		c := pregunta
		c.Pide = p
		if falta := FaltaPide(c); falta != "" {
			t.Errorf("pide %q: %s", p, falta)
		}
	}
	c := pregunta
	c.Pide = "probar"
	if falta := FaltaPide(c); !strings.Contains(falta, "decidir, verificar o hacer") {
		t.Fatalf("un pide desconocido: %q", falta)
	}
	for _, sinPregunta := range []Cambio{
		{Estado: "espera", DeQuien: "qdd-movile", Bloqueo: "¿Lo probaste en el teléfono?"},
		{Estado: "espera", DeQuien: "persona", Bloqueo: "Espera el CI del PR #12"},
		{Estado: "ok", Evidencia: "go test ./... pasa"},
	} {
		if falta := FaltaPide(sinPregunta); falta != "" {
			t.Errorf("%+v: %s", sinPregunta, falta)
		}
	}
}

func TestSet_GuardaQuePideSoloMientrasEspera(t *testing.T) {
	root := t.TempDir()
	if err := Init(root, []string{"Código", "Pruebas"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	c := Cambio{Frente: "panel", Nombre: "Panel", Etapa: "Pruebas", Estado: "espera", DeQuien: "persona", Bloqueo: "¿Funciona el botón?", Pide: PideVerificar}
	if err := Set(root, c, time.Now()); err != nil {
		t.Fatal(err)
	}
	e, _ := Load(root)
	if got := e.Frentes[0].Celdas["Pruebas"].Pide; got != PideVerificar {
		t.Fatalf("pide = %q", got)
	}
	if err := Set(root, Cambio{Frente: "panel", Etapa: "Pruebas", Estado: "ok", Evidencia: "la persona lo probó", Pide: PideVerificar}, time.Now()); err != nil {
		t.Fatal(err)
	}
	e, _ = Load(root)
	if got := e.Frentes[0].Celdas["Pruebas"].Pide; got != "" {
		t.Fatalf("un ✅ conservó pide = %q", got)
	}
}
