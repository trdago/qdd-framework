package consola

import (
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'

// FND-348: el pedido 🔑 de una aprobación extiende la celda que aprueba. Antes tomaba la tarea en curso de la sesión
// (otra, si la consola trabajaba en otra) y se retiraba con cualquier cambio de esa fila: anotar la Validación real
// retiraba el 🔑 de Producción, y las consolas aprendieron a «no tocar ninguna celda mientras haya un 🔑».
func TestPedidoDeAprobacion_SoloSuCeldaLoRetira_FND348(t *testing.T) {
	root := proyectoConTareas(t)
	p := mustPedirEnOrden(t, root, "qdd estado aprobar 'barra' 'PR'", Orden{Tarea: "barra", Etapa: "PR", DePersona: true})
	if err := MarcarCiclo(root, "auto", enCola.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	cambiarTarea(t, root, "barra", "otra celda de la misma tarea")
	if got := pedidoDe(t, root, p.ID, enCola.Add(2*time.Minute)); got.Estado == EstadoRetirado {
		t.Fatalf("otra celda no cambia lo que se aprueba: %+v", got)
	}
	if err := MarcarCiclo(root, "auto", enCola.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := estado.Set(root, estado.Cambio{Frente: "barra", Etapa: "PR", Estado: "espera", Bloqueo: "otra cosa", DeQuien: "persona"}, enCola); err != nil {
		t.Fatal(err)
	}
	if got := pedidoDe(t, root, p.ID, enCola.Add(4*time.Minute)); got.Estado != EstadoRetirado {
		t.Fatalf("si cambia la celda que aprueba, se retira: %+v", got)
	}
}
