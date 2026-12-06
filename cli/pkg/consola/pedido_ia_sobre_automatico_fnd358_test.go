package consola

import "testing"

// Rule: Prohibido usar 'else'
// FND-358 (2026-12-06): la IA pidió «qdd consola mergear-pr 389», el mismo comando del pedido automático «🔀 Mergear #389»
// que qdd ya había dejado. Pedir lo encontró abierto con el mismo comando y lo reactivó tal cual: siguió siendo el
// automático (con su PR), sin el motivo ni la tarea de la IA, y el modo goal, que no ejecuta los automáticos, lo dejó
// parado 30 minutos con su CI verde. El pedido de la IA reemplaza al automático también con el mismo comando.

func TestPedir_ElMismoComandoQueElAutomaticoLoReemplazaPorElDeLaIA_FND358(t *testing.T) {
	root := proyectoConCola(t)
	if err := OfrecerPRs(root, []PR{{Numero: 69, Titulo: "chore(release): v1"}}, enCola); err != nil {
		t.Fatal(err)
	}
	p := mustPedir(t, root, ComandoMergearPR(69), "Integrar la versión 1 (#69)", "")
	if p.PR != 0 || p.Motivo != "Integrar la versión 1 (#69)" {
		t.Fatalf("el pedido es de la IA, no el automático: PR %d, motivo «%s»", p.PR, p.Motivo)
	}
	if prs := pedidosDePR(t, root); len(prs) != 0 {
		t.Fatalf("no queda el automático al lado: %v", prs)
	}
	if err := OfrecerPRs(root, []PR{{Numero: 69, Titulo: "chore(release): v1"}}, enCola); err != nil {
		t.Fatal(err)
	}
	if prs := pedidosDePR(t, root); len(prs) != 0 {
		t.Fatalf("mientras el de la IA siga abierto, el automático no vuelve: %v", prs)
	}
}
