package consola

import (
	"testing"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'
// Formato de las preguntas de «Para ti» (pedido de la persona, 2026-12-06): el panel recibe de cada ⏳ suyo la pregunta
// entera, «Para qué» y «Qué espero de ti», para dibujarlos en secciones como la tarjeta antes de integrar.
func TestEsperasDelPanel_TraenSusSecciones(t *testing.T) {
	root := proyectoConTareas(t)
	c := estado.Cambio{Frente: "barra", Etapa: "PR", Estado: "⏳", DeQuien: "la persona", Pide: estado.PideDecidir,
		Bloqueo: "¿Cuántos mensajes marca el contador de Supabase ese día?",
		ParaQue: "Comprobar que qdd cuenta los mensajes igual que Supabase.", Espero: "Que me escribas el número que ves."}
	if err := estado.Set(root, c, enCola); err != nil {
		t.Fatal(err)
	}
	esperaDe(t, root, enCola)
	esperas := EsperasDelPanel(root, enCola)
	if len(esperas) != 1 {
		t.Fatalf("esperas: %+v", esperas)
	}
	q := esperas[0]
	if q.ParaQue != c.ParaQue || q.Espero != c.Espero || q.Texto != c.Bloqueo {
		t.Fatalf("el panel no recibe las secciones: %+v", q)
	}
}
