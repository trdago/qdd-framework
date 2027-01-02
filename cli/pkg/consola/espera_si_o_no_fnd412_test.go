package consola

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'
// FND-412 (la persona, 2026-12-26): un ⏳ que pide decidir con una pregunta de sí o no llegaba a «Para ti» y al teléfono
// solo con «Todavía no» y «Ya no va»: no había un Sí ni un No que apretar.

func TestEspera_UnaPreguntaDeSiONoTraeSiYNo_FND412(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaConOpciones(t, root, "¿Lo arreglo ahora y lo publico?")
	e := esperaDe(t, root, enCola)
	quiero := "Sí | No | Todavía no | Ya no va"
	if got := etiquetasDe(e.Preguntas[0].Opciones); got != quiero || !e.Preguntas[0].Otra {
		t.Fatalf("el teléfono recibe Sí y No: %s", got)
	}
	panel := EsperasDelPanel(root, enCola)
	if len(panel) != 1 || etiquetasDe(panel[0].Opciones) != quiero {
		t.Fatalf("«Para ti» muestra las mismas: %+v", panel)
	}
	_, m, err := ResponderEsperaEnPC(root, e.ID, "No", enCola)
	if err != nil {
		t.Fatal(err)
	}
	est, _ := estado.Load(root)
	c := est.Frentes[0].Celdas["PR"]
	if c.DeQuien != deQuienVerifica || !strings.Contains(c.Bloqueo, "La persona eligió «No»") || !strings.Contains(m, "No") {
		t.Fatalf("el No pasa a la IA en el ⏳: %+v / %q", c, m)
	}
}

func TestEspera_UnaPreguntaQueNoEsDeSiONoSigueSinEllos_FND412(t *testing.T) {
	casos := map[string]string{
		"abierta":            "¿Cuándo lo publico?",
		"entre alternativas": "¿Lo publico hoy o espero al lunes?",
		"con opciones a o b": "¿Ves un hueco, falta solo qdd o no ves ningún proyecto?",
	}
	for nombre, bloqueo := range casos {
		root := proyectoConTareas(t)
		conEsperaConOpciones(t, root, bloqueo)
		if got := etiquetasDe(esperaDe(t, root, enCola).Preguntas[0].Opciones); got != "Todavía no | Ya no va" {
			t.Fatalf("%s: un Sí o un No no responde esa pregunta: %s", nombre, got)
		}
	}
}

func TestEspera_LasOpcionesPropiasMandanSobreSiYNo_FND412(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaConOpciones(t, root, "¿Bajo los modelos ahora?", "Bajarlos", "Más tarde")
	if got := etiquetasDe(esperaDe(t, root, enCola).Preguntas[0].Opciones); got != "Bajarlos | Más tarde | Todavía no | Ya no va" {
		t.Fatalf("las del ⏳ mandan: %s", got)
	}
}

func TestEspera_UnaQuePideHacerNoTraeSiYNo_FND412(t *testing.T) {
	root := proyectoConTareas(t)
	c := estado.Cambio{Frente: "barra", Etapa: "PR", Estado: "⏳", Bloqueo: "¿Puedes iniciar sesión en el sitio?", DeQuien: "la persona", Pide: estado.PideHacer}
	if err := estado.Set(root, c, enCola); err != nil {
		t.Fatal(err)
	}
	if got := etiquetasDe(esperaDe(t, root, enCola).Preguntas[0].Opciones); got != "Listo | No puedo | Todavía no" {
		t.Fatalf("una que pide hacer sigue con sus botones: %s", got)
	}
}
