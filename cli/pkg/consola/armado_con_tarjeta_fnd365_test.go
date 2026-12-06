package consola

import (
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// FND-365: la persona confirmó el merge de un PR y quedó armado esperando su CI. Después la IA le preparó la tarjeta
// antes de integrar. mergear-pr decía «todavía no» cada 30 s y el pedido seguía armado, pero el panel solo muestra la
// tarjeta en un pedido pendiente: la persona no la veía y el merge esperaba para siempre sin decirle por qué.
func TestArmado_UnMergeConTarjetaSinResponderVuelveAPendiente_FND365(t *testing.T) {
	root := proyectoConCola(t)
	p := mustPedir(t, root, ComandoMergearPR(77), "Integrar el formato de las preguntas", "")
	if _, err := aceptar(root, p.ID, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	prepararMergeConPreguntas(t, root, 77)
	terminar(root, p.ID, CodigoTodaviaNo, "Todavía no: Antes de integrar #77: responde su tarjeta (sin responder).", true)
	a := accionDelPedido(t, root)
	if a.Estado != EstadoPendiente || a.Comprension == nil || !strings.Contains(a.Bloqueo, "responde su tarjeta") {
		t.Fatalf("vuelve a pendiente con su tarjeta a la vista: estado %q, bloqueo %q, tarjeta %v", a.Estado, a.Bloqueo, a.Comprension != nil)
	}
}

// Un «todavía no» de otra cosa (el CI, otro pedido) sigue armado como siempre.
func TestArmado_UnMergeSinTarjetaSigueArmado_FND365(t *testing.T) {
	root := proyectoConCola(t)
	p := mustPedir(t, root, ComandoMergearPR(78), "Integrar otra cosa", "")
	if _, err := aceptar(root, p.ID, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	terminar(root, p.ID, CodigoTodaviaNo, "Todavía no: el CI del PR #78 sigue corriendo.", true)
	if a := accionDelPedido(t, root); a.Estado != EstadoArmado {
		t.Fatalf("sin tarjeta sigue armado: %q", a.Estado)
	}
}
