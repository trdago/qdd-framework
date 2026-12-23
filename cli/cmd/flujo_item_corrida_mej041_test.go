package cmd

import (
	"strings"
	"testing"
)

// MEJ-041: qdd flujo item marcar recibe --inicio y --fin de la corrida del paso; el panel lee el tramo en el nodo.
func TestFlujoItemMarcar_GuardaElTramoDeLaCorrida_MEJ041(t *testing.T) {
	proyectoConFlujo(t)
	correrFlujo(t, flujoItemAgregarCmd, map[string]string{"de": "persona"}, "pago", "a", "prueba", "publica con el tag correcto")
	salida := correrFlujo(t, flujoItemMarcarCmd, map[string]string{"evidencia": "run_2", "inicio": "2026-11-06T10:00:00Z", "fin": "2026-11-06T10:00:12Z"}, "pago", "a", "i1", "pasa")
	if !strings.Contains(salida, "12 s") {
		t.Fatalf("la salida dice cuánto duró: %q", salida)
	}
	it := verFlujo(t, "pago", nil).Nodos[0].Items[0]
	if it.Inicio != "2026-11-06T10:00:00Z" || it.Fin != "2026-11-06T10:00:12Z" {
		t.Fatalf("el dibujo para el panel trae el tramo: %+v", it)
	}
	if !strings.Contains(flujoItemMarcarCmd.Short+flujoItemMarcarCmd.Long, "--inicio") {
		t.Fatal("la ayuda dice cómo dejar el tramo")
	}
}
