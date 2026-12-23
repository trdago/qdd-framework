package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

// MEJ-039: desde el nodo, la persona vuelve a probar una prueba (o todas las del nodo); la IA lo recibe en el acto con
// cómo correrla y marcarla, y la última corrida sigue a la vista.
func TestFlujoItemProbar_VuelveAPendienteYLlegaALaIA(t *testing.T) {
	proyectoConFlujo(t)
	correrFlujo(t, flujoItemAgregarCmd, map[string]string{"de": "persona"}, "pago", "a", "prueba", "publica con el tag correcto")
	correrFlujo(t, flujoItemMarcarCmd, map[string]string{"evidencia": ".qdd/evidence/run_1"}, "pago", "a", "i1", "falla")
	correrFlujo(t, flujoEnviarCmd, map[string]string{"json": "true"}, "pago")

	correrFlujo(t, flujoItemProbarCmd, map[string]string{"de": "persona"}, "pago", "a", "i1")
	var envio flujoEnvio
	if err := json.Unmarshal([]byte(correrFlujo(t, flujoEnviarCmd, map[string]string{"json": "true"}, "pago")), &envio); err != nil {
		t.Fatal(err)
	}
	if envio.N != 1 || !strings.Contains(envio.Mensaje, "qdd certify human") || !strings.Contains(envio.Mensaje, "qdd flujo item marcar pago a i1") {
		t.Fatalf("la IA recibe el pedido con cómo correrla y marcarla: %+v", envio)
	}
	it := verFlujo(t, "pago", nil).Nodos[0].Items[0]
	if it.Estado != "pendiente" || it.Evidencia != ".qdd/evidence/run_1" || it.Cuando == "" {
		t.Fatalf("pendiente, con la última corrida a la vista: %+v", it)
	}
}
