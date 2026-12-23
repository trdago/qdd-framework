package flujo

import (
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// MEJ-041 (pedido de la persona, 2026-11-07): cada prueba del nodo guarda cuándo entró y salió la corrida de ese paso,
// para ver cuánto tardó cada uno y encontrar los lentos. La duración queda también en el historial, para comparar corridas.

func conPruebaEnB(t *testing.T) string {
	t.Helper()
	root := flujoGuardado(t, cadena()...)
	editar(t, root, DeIA, AgregarItem("b", ItemPrueba, "rechaza una firma vencida", ahoraDePrueba))
	return root
}

// contrato: flujo#02db3dd8
func TestItem_LaMarcaGuardaInicioYFinYLaDuracionVaAlHistorial_MEJ041(t *testing.T) {
	root := conPruebaEnB(t)
	corrida := Corrida{Inicio: "2026-11-06T10:00:00Z", Fin: "2026-11-06T10:01:05Z"}
	f, linea := editar(t, root, DeIA, MarcarItemConCorrida("b", "i1", PruebaPasa, ".qdd/evidence/run_2", corrida, ahoraDePrueba))
	got := nodoDe(t, f, "b").Items[0]
	if got.Inicio != corrida.Inicio || got.Fin != corrida.Fin {
		t.Fatalf("guarda cuándo entró y salió la corrida: %+v", got)
	}
	if !strings.Contains(linea, "1 min 05 s") {
		t.Fatalf("la línea del historial lleva la duración, para comparar corridas: %q", linea)
	}
}

// contrato: flujo#02db3dd8
func TestItem_UnTramoIncompletoOAlRevesSeRechaza_MEJ041(t *testing.T) {
	root := conPruebaEnB(t)
	malos := map[string]Corrida{
		"solo inicio":   {Inicio: "2026-11-06T10:00:00Z"},
		"solo fin":      {Fin: "2026-11-06T10:00:00Z"},
		"fin antes":     {Inicio: "2026-11-06T10:01:00Z", Fin: "2026-11-06T10:00:00Z"},
		"sin formato":   {Inicio: "ayer", Fin: "hoy"},
		"más de un día": {Inicio: "2026-11-06T10:00:00Z", Fin: "2026-11-07T10:00:01Z"},
	}
	for caso, c := range malos {
		if _, _, err := Editar(root, "pago", DeIA, ahoraDePrueba, MarcarItemConCorrida("b", "i1", PruebaPasa, "", c, ahoraDePrueba)); err == nil {
			t.Errorf("%s: se rechaza", caso)
		}
	}
}

func TestItem_UnaMarcaSinTramoBorraElAnteriorYVolverAProbarLoConserva_MEJ041(t *testing.T) {
	root := conPruebaEnB(t)
	corrida := Corrida{Inicio: "2026-11-06T10:00:00Z", Fin: "2026-11-06T10:00:12Z"}
	editar(t, root, DeIA, MarcarItemConCorrida("b", "i1", PruebaPasa, "run_2", corrida, ahoraDePrueba))
	f, _ := editar(t, root, DePersona, VolverAProbar("b", "i1"))
	if got := nodoDe(t, f, "b").Items[0]; got.Inicio != corrida.Inicio || got.Fin != corrida.Fin {
		t.Fatalf("pendiente de nuevo, el tramo es la última corrida: %+v", got)
	}
	f, _ = editar(t, root, DePersona, MarcarItem("b", "i1", PruebaFalla, "a mano", ahoraDePrueba))
	if got := nodoDe(t, f, "b").Items[0]; got.Inicio != "" || got.Fin != "" {
		t.Fatalf("una marca nueva sin tramo no hereda el de otra corrida: %+v", got)
	}
}

func TestDuracionTexto_MEJ041(t *testing.T) {
	casos := map[time.Duration]string{
		400 * time.Millisecond:        "<1 s",
		12 * time.Second:              "12 s",
		65 * time.Second:              "1 min 05 s",
		time.Hour + 2*time.Minute + 3: "1 h 02 min",
	}
	for d, quiero := range casos {
		if got := DuracionTexto(d); got != quiero {
			t.Errorf("%v: %q, quiero %q", d, got, quiero)
		}
	}
}
