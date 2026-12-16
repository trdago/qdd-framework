package flujo

import (
	"strings"
	"testing"
)

// RFC 0035, fase 1b: una propuesta de nodo para el mapa trae las promesas que cumple, y la persona las ve al aprobarla.
// contrato: flujo#f88a117d
func TestOperacion_AgregarYModificarLlevanPromesas_RFC0035(t *testing.T) {
	if _, err := LeerOperacion(`{"op":"agregar","flujo":"pago","nodo":"a","nombre":"Paga","promesas":["Pago#1"]}`); err == nil {
		t.Fatal("una cita sin la forma ficha#id no entra")
	}
	if _, err := LeerOperacion(`{"op":"quitar","flujo":"pago","nodo":"a","promesas":["pago#0000aaaa"]}`); err == nil {
		t.Fatal("solo agregar y modificar llevan promesas")
	}
	root := flujoGuardado(t, cadena()...)
	aplicar(t, root, `{"op":"agregar","flujo":"pago","nodo":"a","nombre":"Paga con tarjeta","promesas":["pago#0000aaaa","cobro#1111bbbb"]}`)
	aplicar(t, root, `{"op":"modificar","flujo":"pago","nodo":"b","promesas":["pago#2222cccc"]}`)
	f, err := Cargar(root, "pago")
	if err != nil {
		t.Fatal(err)
	}
	nuevo, b := f.Nodos[1], f.Nodos[2]
	if strings.Join(nuevo.Promesas, ",") != "pago#0000aaaa,cobro#1111bbbb" || strings.Join(b.Promesas, ",") != "pago#2222cccc" {
		t.Fatalf("las promesas quedan en el nodo: %+v %+v", nuevo, b)
	}
	o, _ := LeerOperacion(`{"op":"agregar","flujo":"pago","nodo":"a","nombre":"Paga","promesas":["pago#0000aaaa"]}`)
	if d := o.Describir(f); !strings.Contains(d, "pago#0000aaaa") {
		t.Fatalf("la persona ve qué promesas cumple antes de aprobar: %s", d)
	}
	o, _ = LeerOperacion(`{"op":"modificar","flujo":"pago","nodo":"b","promesas":[]}`)
	if d := o.Describir(f); !strings.Contains(d, "sin promesas") {
		t.Fatalf("quitar las promesas también se dice: %s", d)
	}
}
