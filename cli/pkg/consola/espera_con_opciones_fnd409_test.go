package consola

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'
// FND-409 (qdd-movile, 2026-12-25): las opciones de un ⏳ que pide decidir llegan como botones al teléfono y a «Para
// ti», antes de «Todavía no» y «Ya no va»; elegir una deja en el ⏳ de la IA lo elegido.

func conEsperaConOpciones(t *testing.T, root, bloqueo string, opciones ...string) {
	t.Helper()
	c := estado.Cambio{Frente: "barra", Etapa: "PR", Estado: "⏳", Bloqueo: bloqueo, DeQuien: "la persona", Pide: estado.PideDecidir, Opciones: opciones}
	if err := estado.Set(root, c, enCola); err != nil {
		t.Fatal(err)
	}
}

func TestEspera_SusOpcionesSonBotonesYLaElegidaPasaALaIA_FND409(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaConOpciones(t, root, "¿Cómo bajamos los 2 audios?", "Con yt-dlp (recomendada)", "A mano", "Sin ellos")
	e := esperaDe(t, root, enCola)
	quiero := "Con yt-dlp (recomendada) | A mano | Sin ellos | Todavía no | Ya no va"
	if got := etiquetasDe(e.Preguntas[0].Opciones); got != quiero || !e.Preguntas[0].Otra {
		t.Fatalf("el teléfono recibe las opciones del ⏳ como botones: %s", got)
	}
	panel := EsperasDelPanel(root, enCola)
	if len(panel) != 1 || etiquetasDe(panel[0].Opciones) != quiero {
		t.Fatalf("«Para ti» muestra las mismas: %+v", panel)
	}
	aMano := e.Preguntas[0].Opciones[1].Valor
	r, err := ResponderPregunta(root, e.ID, `{"q1":{"opciones":["`+aMano+`"]}}`, "Pixel", enCola)
	if err != nil {
		t.Fatal(err)
	}
	est, _ := estado.Load(root)
	c := est.Frentes[0].Celdas["PR"]
	if c.DeQuien != deQuienVerifica || !strings.Contains(c.Bloqueo, "La persona eligió «A mano»") || !strings.Contains(r.Aplicado, "A mano") {
		t.Fatalf("la opción elegida pasa a la IA en el ⏳: %+v / %q", c, r.Aplicado)
	}
	if len(c.Opciones) != 0 {
		t.Fatalf("el ⏳ de la IA ya no trae botones: %q", c.Opciones)
	}
}

func TestEspera_LaIASabeQueLaElegidaEraUnaOpcionDeSuEspera_FND409(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaConOpciones(t, root, "¿Cómo bajamos los 2 audios?", "Con yt-dlp", "A mano")
	e := esperaDe(t, root, enCola)
	_, m, err := ResponderEsperaEnPC(root, e.ID, "A mano", enCola)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m, "«A mano»") && !strings.Contains(m, ": A mano.") {
		t.Fatalf("la IA sabe qué eligió: %q", m)
	}
	if !strings.Contains(m, "una de las opciones de tu ⏳") || strings.Contains(m, "terminal") {
		t.Fatalf("y que era una opción de su ⏳, no de la terminal: %q", m)
	}
}

func TestEspera_SusOpcionesVanAntesQueLasDeUnaPreguntaIgualDeLaTerminal_FND409(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaConOpciones(t, root, "¿Bajo los modelos ahora?", "Bajarlos", "Más tarde")
	registrarDeFondo(t, root, enCola)
	if got := etiquetasDe(esperaDe(t, root, enCola).Preguntas[0].Opciones); got != "Bajarlos | Más tarde | Todavía no | Ya no va" {
		t.Fatalf("las del ⏳ mandan: %s", got)
	}
}
