package consola

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// FND-354 (2026-12-05): rearmando la cadena de merges #374 → #384, la fila de pedidos se rompió dos veces sin avisar.
// Con la fila llena, un pedido nuevo de la IA hizo ceder el PR automático más viejo aunque otro pedido lo esperaba. Y
// un pedido retirado seguía bloqueando a los que lo esperaban, nombrado por su tecla vieja, que ya tenía otro pedido.

func TestPRs_UnPRDeUnaCadenaNoCedeSuLugar_FND354(t *testing.T) {
	root := proyectoConCola(t)
	if err := OfrecerPRs(root, []PR{{Numero: 101, Titulo: "a"}, {Numero: 102, Titulo: "b"}, {Numero: 103, Titulo: "c"}}, enCola); err != nil {
		t.Fatal(err)
	}
	prs := pedidosDePR(t, root)
	// La IA encadena el 102 después del 101: los dos son parte de una cadena; el 103 no. Su pedido reemplaza al
	// automático del 102 (FND-358).
	merge102 := mustPedirEnOrden(t, root, prs[102].Comando, Orden{Despues: []string{prs[101].ID}})
	for i := 0; i < MaxPedidos-MaxPRs; i++ {
		mustPedir(t, root, "echo "+string(rune('a'+i)), "pedido de la IA", "")
	}

	if _, err := Pedir(root, "echo lleno", "uno más de la IA", "", enCola); err != nil {
		t.Fatalf("el PR que no es de una cadena cede su lugar: %v", err)
	}
	quedan := pedidosDePR(t, root)
	if _, ok := quedan[103]; ok {
		t.Fatal("cedió el PR suelto")
	}
	if _, ok := quedan[101]; !ok {
		t.Fatal("el 101 no cede: el 102 lo espera")
	}
	if !abierto(root, merge102.ID) {
		t.Fatal("el 102 no cede: la IA lo puso en una cadena")
	}

	if _, err := Pedir(root, "echo otro más", "otro más de la IA", "", enCola); err == nil {
		t.Fatal("sin un PR suelto que ceda, la fila llena se dice, no rompe la cadena")
	}
	if _, ok := pedidosDePR(t, root)[101]; !ok || !abierto(root, merge102.ID) {
		t.Fatal("la cadena sigue entera")
	}
}

func TestPedido_LoQueEsperabaAUnRetiradoQuedaBloqueadoYSeReengancha_FND354(t *testing.T) {
	root := proyectoConTareas(t)
	merge41 := mustPedirEnOrden(t, root, "gh pr merge 41", Orden{Tarea: "barra"})
	merge42 := mustPedirEnOrden(t, root, "gh pr merge 42", Orden{Tarea: "otra", Despues: []string{merge41.ID}})
	if err := MarcarCiclo(root, "auto", enCola.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := AnotarHuellas(root, enCola.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	cambiarTarea(t, root, "barra", "commit b2 (la tarea siguió)")
	if got := pedidoDe(t, root, merge41.ID, enCola.Add(2*time.Minute)); got.Estado != EstadoRetirado {
		t.Fatalf("el 41 se retira: su tarea siguió: %+v", got)
	}
	// Otro pedido toma la tecla que tenía el retirado.
	otro, err := Pedir(root, "echo otro", "otro de la IA", "", enCola.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	a, err := BuscarAccion(Acciones(root, false), "pedido:"+merge42.ID)
	if err != nil {
		t.Fatal(err)
	}
	if a.Tecla != "" || a.Estado != EstadoEspera {
		t.Fatalf("el que esperaba al retirado no se puede confirmar: %+v", a)
	}
	if slices.Contains(a.Espera, otro.Tecla) {
		t.Fatalf("no dice que espera a la tecla que ahora es de otro pedido: %v", a.Espera)
	}
	if !strings.Contains(a.Bloqueo, "se retiró") || !strings.Contains(a.Bloqueo, "m gh pr merge 41") {
		t.Fatalf("el panel dice qué se retiró y por eso espera: %q", a.Bloqueo)
	}

	nuevo := mustPedirEnOrden(t, root, "gh pr merge 41", Orden{Tarea: "barra"})
	got := pedidoDe(t, root, merge42.ID, enCola.Add(3*time.Minute))
	if !slices.Contains(got.Despues, nuevo.ID) || len(got.Descartados) > 0 {
		t.Fatalf("pedido de nuevo el 41, el 42 vuelve a esperarlo: %+v", got)
	}
}

func abierto(root, id string) bool {
	return slices.ContainsFunc(PedidosA(root, enCola), func(p Pedido) bool { return p.ID == id && p.Abierto() })
}
