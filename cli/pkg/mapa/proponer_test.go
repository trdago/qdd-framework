package mapa

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/flujo"
	"github.com/qdd-framework/qdd/pkg/modules"
)

func fichaDe(id, estado string, invariantes ...string) modules.Module {
	m := modules.Module{ID: id, Nombre: "Ficha " + id, Estado: estado, Rutas: []string{"src/" + id}}
	m.ObjetivoTecnologico.Invariantes = invariantes
	return m
}

// RFC 0035, fase 1b: qdd mapa proponer junta por ficha las promesas aprobadas que se ven desde afuera y ningún nodo cita.
// contrato: mapa#0baa9a4d
func TestCandidatas_PorFichaSoloLasQueSeVenDesdeAfueraYSinNodo(t *testing.T) {
	visto := "La persona aprueba un pedido desde el teléfono."
	citado := "El panel muestra el pedido."
	interno := "El archivo de la cola es JSON con candado."
	mods := []modules.Module{
		fichaDe("pedidos", modules.EstadoAprobado, visto, citado, interno),
		fichaDe("borrador", modules.EstadoBorrador, "La persona ve un borrador."),
		fichaDe("cola", modules.EstadoAprobado, interno+" Otro."),
	}
	nodos := []Nodo{{ID: "ver", Promesas: []Promesa{{Cita: "pedidos#" + modules.IDInvariante(citado), Existe: true}}}}
	grupos := Candidatas(nodos, mods, false)
	if len(grupos) != 1 || grupos[0].Ficha != "pedidos" || len(grupos[0].Promesas) != 1 || grupos[0].Promesas[0].Texto != visto {
		t.Fatalf("solo «aprueba desde el teléfono»: %+v", grupos)
	}
	if todas := Candidatas(nodos, mods, true); len(todas) != 2 || len(todas[0].Promesas) != 1 || todas[1].Ficha != "pedidos" || len(todas[1].Promesas) != 2 {
		t.Fatalf("con todas entran también las internas, nunca las citadas ni las de un borrador: %+v", todas)
	}
	if op := grupos[0].Operacion; !strings.Contains(op, `"promesas":["pedidos#`+modules.IDInvariante(visto)+`"]`) || !strings.Contains(op, `"nodo":"`+Inicio+`"`) {
		t.Fatalf("la operación lista para qdd flujo proponer: %s", op)
	}
}

// contrato: mapa#354e5228
func TestCalcular_DesdeCuandoEsLaPromesaMasAntigua(t *testing.T) {
	a, b := "La persona aprueba.", "La persona descarta."
	mods := []modules.Module{fichaDe("pedidos", modules.EstadoAprobado, a, b)}
	f := flujo.Flujo{Nodos: []flujo.Nodo{{ID: "n", Nombre: "N", Promesas: []string{"pedidos#" + modules.IDInvariante(b), "pedidos#" + modules.IDInvariante(a)}}}}
	origen := func(ficha, texto string) Origen {
		return map[string]Origen{a: {Fecha: "2026-11-02", Version: "v2.6.0"}, b: {Fecha: "2026-12-01", Version: "v2.11.0-rc.20"}}[texto]
	}
	n := CalcularConOrigen(f, mods, nil, origen)[0]
	if n.Desde != (Origen{Fecha: "2026-11-02", Version: "v2.6.0"}) || n.Promesas[0].Desde.Version != "v2.11.0-rc.20" {
		t.Fatalf("el nodo existe desde su promesa más antigua: %+v", n)
	}
	if n := Calcular(f, mods, nil)[0]; n.Desde != (Origen{}) {
		t.Fatalf("sin origen no se inventa una fecha: %+v", n)
	}
}
