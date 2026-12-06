package estado

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-107 (encuesta a las consolas, 2026-11-28): «qdd estado ver <id>» ignoraba el id e imprimía todo el tablero
// (28-43 KB) sin avisar. Con un id, ver muestra solo esa tarea: cada etapa con su evidencia o lo que espera y de quién.
// Un id que no existe es un error que sugiere la más parecida, como en set.

const conUnaEspera = `formato: 2
etapas: [Código, Pruebas]
frentes:
  - {id: barra-estado, nombre: Segmento de estado en la barra, estado: abierto, objetivo: gemini, depende_de: [otra], celdas: {Código: {estado: ✅, evidencia: commit abc}, Pruebas: {estado: ⏳, bloqueo: falta el CI de Windows, de_quien: CI}}}
  - {id: estado-por-frente, nombre: qdd estado (RFC 0006), estado: abierto, celdas: {Código: {estado: ·}, Pruebas: {estado: ·}}}
`

func TestUnaTarea_MuestraSoloEsaConSusEtapas_MEJ107(t *testing.T) {
	e, err := Parse([]byte(conUnaEspera))
	if err != nil {
		t.Fatal(err)
	}
	out, err := e.UnaTarea("barra-estado")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"barra-estado", "Segmento de estado en la barra", "Código ✅ commit abc", "Pruebas ⏳ falta el CI de Windows (de CI)", "gemini", "otra"} {
		if !strings.Contains(out, s) {
			t.Fatalf("falta «%s» en:\n%s", s, out)
		}
	}
	if strings.Contains(out, "RFC 0006") || strings.Contains(out, "|---") {
		t.Fatalf("muestra solo esa tarea, no el tablero:\n%s", out)
	}
}

func TestUnaTarea_UnIDQueNoExisteSugiereElParecido_MEJ107(t *testing.T) {
	e, err := Parse([]byte(conUnaEspera))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.UnaTarea("barra-estad"); err == nil || !strings.Contains(err.Error(), "barra-estado") {
		t.Fatalf("un id que no existe es un error que sugiere el parecido: %v", err)
	}
}
