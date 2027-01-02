package consola

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'
// «Para ti» por verbo (2026-11-26): cada ⏳ de la persona trae los botones de lo que le pide. Verificar: Funciona o No
// funciona; hacer: Listo o No puedo; decidir se responde con texto. Uno anterior, sin pide, sigue con los de siempre.

func conEsperaQuePide(t *testing.T, root, bloqueo, pide string) {
	t.Helper()
	if err := estado.Set(root, estado.Cambio{Frente: "barra", Etapa: "PR", Estado: "⏳", Bloqueo: bloqueo, DeQuien: "la persona", Pide: pide}, enCola); err != nil {
		t.Fatal(err)
	}
}

func valoresDe(p Pregunta) []string {
	var out []string
	for _, o := range p.Preguntas[0].Opciones {
		out = append(out, o.Valor)
	}
	return out
}

func TestEsperaPide_CadaUnaTraeSusBotones(t *testing.T) {
	casos := map[string][]string{
		estado.PideVerificar: {EsperaHecho, EsperaNoFunciona, EsperaTodaviaNo},
		estado.PideHacer:     {EsperaHecho, EsperaNoPuedo, EsperaTodaviaNo},
		estado.PideDecidir:   {"Sí", "No", EsperaTodaviaNo, EsperaYaNoVa}, // de sí o no: FND-412
		"":                   {EsperaHecho, EsperaTodaviaNo, EsperaYaNoVa},
	}
	for pide, valores := range casos {
		root := proyectoConTareas(t)
		conEsperaQuePide(t, root, "¿Funciona el botón nuevo?", pide)
		p := esperaDe(t, root, enCola)
		if got := strings.Join(valoresDe(p), ","); got != strings.Join(valores, ",") || p.Pide != pide || !p.Preguntas[0].Otra {
			t.Errorf("pide %q: opciones %s, pide %q", pide, got, p.Pide)
		}
		a, err := BuscarAccion(panel(root, enCola).Acciones, prefijoPregunta+p.ID)
		if err != nil || a.Pide != pide {
			t.Errorf("pide %q: la acción del panel dice %q (%v)", pide, a.Pide, err)
		}
	}
}

func TestEsperaPide_NoFuncionaPasaALaIAConLoQueFalla(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaQuePide(t, root, "¿Funciona el botón nuevo?", estado.PideVerificar)
	p := esperaDe(t, root, enCola)
	r, mensaje, err := ResponderEsperaEnPC(root, p.ID, EsperaNoFunciona, enCola)
	if err != nil {
		t.Fatal(err)
	}
	e, _ := estado.Load(root)
	c := e.Frentes[0].Celdas["PR"]
	if c.DeQuien != deQuienVerifica || !strings.Contains(c.Bloqueo, "no funciona") || !strings.Contains(r.Aplicado, "no funciona") {
		t.Fatalf("celda %+v, aplicado %q", c, r.Aplicado)
	}
	if !strings.Contains(mensaje, "No funciona") || !strings.Contains(mensaje, "revisa") {
		t.Fatalf("mensaje = %q", mensaje)
	}
}

func TestEsperaPide_NoPuedoPasaALaIA(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaQuePide(t, root, "¿Creaste el secreto en el relay?", estado.PideHacer)
	p := esperaDe(t, root, enCola)
	_, mensaje, err := ResponderEsperaEnPC(root, p.ID, EsperaNoPuedo, enCola)
	if err != nil {
		t.Fatal(err)
	}
	e, _ := estado.Load(root)
	if c := e.Frentes[0].Celdas["PR"]; c.DeQuien != deQuienVerifica || !strings.Contains(c.Bloqueo, "no puede") {
		t.Fatalf("celda %+v", c)
	}
	if !strings.Contains(mensaje, "No puedo") {
		t.Fatalf("mensaje = %q", mensaje)
	}
}

func TestEsperaPide_ElPanelRecibeSusBotones(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaQuePide(t, root, "¿Funciona el botón nuevo?", estado.PideVerificar)
	esperaDe(t, root, enCola)
	esperas := EsperasDelPanel(root, enCola)
	if len(esperas) != 1 || esperas[0].Pide != estado.PideVerificar || len(esperas[0].Opciones) != 3 || esperas[0].Opciones[0].Etiqueta != "Funciona" {
		t.Fatalf("esperas = %+v", esperas)
	}
}
