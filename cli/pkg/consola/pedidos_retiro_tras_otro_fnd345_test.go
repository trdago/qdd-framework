package consola

import (
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'

// FND-345 (MEJ-108): el pedido b esperaba al a, de la misma tarea. Terminó a, la IA anotó su resultado en otra celda de
// la tarea y el panel retiró b («su tarea siguió cambiando») aunque seguía esperando a la persona. Retirar supone que la
// persona prefirió seguir trabajando; anotar lo que dio un pedido terminado no es eso.
func TestPedido_NoSeRetiraPorAnotarLoQueDioOtroPedidoDeSuTarea_FND345(t *testing.T) {
	root := proyectoConTareas(t)
	a := mustPedirEnOrden(t, root, "exit 0 # merge", Orden{Tarea: "barra"})
	b := mustPedirEnOrden(t, root, "exit 0 # tag", Orden{Tarea: "barra", Despues: []string{a.ID}})
	if err := MarcarCiclo(root, "auto", enCola.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := HechoPorLaPersona(root, a.ID, "", enCola.Add(90*time.Second)); err != nil {
		t.Fatal(err)
	}
	cambiarTarea(t, root, "barra", "merge de a hecho")
	if got := pedidoDe(t, root, b.ID, enCola.Add(2*time.Minute)); got.Estado == EstadoRetirado {
		t.Fatalf("b sigue esperando a la persona: %+v", got)
	}
}
