package consola

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/comprension"
)

// Rule: Prohibido usar 'else'
// Otra oportunidad (la persona, 2026-12-07): con un punto sin entender, el bloqueo dice que hay un botón; tocarlo
// anota el pedido, devuelve el mensaje para la IA y el bloqueo pasa a decir que la IA prepara preguntas nuevas.
// contrato: comprension#46f8fd3e
func TestComprension_OtraOportunidadDesdeElPanel(t *testing.T) {
	root := proyectoConCola(t)
	prepararMergeConPreguntas(t, root, 69)
	colaCon(t, root, Pedido{Comando: ComandoMergearPR(69), Motivo: "Integrar #69", Estado: EstadoPendiente})
	id := prefijoPedido + accionDelPedido(t, root).pedido

	if _, _, err := OtraOportunidad(root, id, comprension.DispositivoPanel, enCola); err == nil {
		t.Fatal("sin un punto sin entender no hay otra oportunidad")
	}
	for _, eleccion := range []string{"1", "2"} {
		if _, err := ResponderComprension(root, id, eleccion, comprension.DispositivoPanel, enCola); err != nil {
			t.Fatal(err)
		}
	}
	a := accionDelPedido(t, root)
	if !strings.Contains(a.Bloqueo, "Otra oportunidad") || strings.Contains(a.Bloqueo, "pídele a la IA") {
		t.Fatalf("sin entender, el bloqueo nombra el botón en vez de pedir escribirle a la IA: %q", a.Bloqueo)
	}

	v, mensaje, err := OtraOportunidad(root, id, comprension.DispositivoPanel, enCola)
	if err != nil || !v.OtraPedida || !strings.Contains(mensaje, "qdd comprension preparar --pr 69") {
		t.Fatalf("vista %+v, mensaje %q, err %v", v, mensaje, err)
	}
	a = accionDelPedido(t, root)
	if a.Tecla != "" || !strings.Contains(a.Bloqueo, "prepara preguntas nuevas") || !a.Comprension.OtraPedida {
		t.Fatalf("pedida, el merge sigue bloqueado y dice que la IA prepara preguntas nuevas: tecla %q, bloqueo %q", a.Tecla, a.Bloqueo)
	}
}
