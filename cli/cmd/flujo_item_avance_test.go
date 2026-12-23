package cmd

import (
	"strings"
	"testing"
)

// Fase 2 de MEJ-039: mientras la IA corre una prueba de qdd-human anota cada paso con qdd flujo item avance; el dibujo
// que recibe el panel lo muestra en el nodo, y la marca final lo quita.
func TestFlujoItemAvance_ElDibujoMuestraElPasoYLaMarcaLoQuita(t *testing.T) {
	proyectoConFlujo(t)
	correrFlujo(t, flujoItemAgregarCmd, map[string]string{"de": "persona"}, "pago", "a", "prueba", "publica con el tag correcto")
	correrFlujo(t, flujoItemAvanceCmd, map[string]string{"paso": "abre la página de pago"}, "pago", "a", "i1")
	if d := verFlujo(t, "pago", nil); !strings.Contains(strings.Join(d.Lineas, "\n"), "▶ i1 abre la página de pago") {
		t.Fatalf("el dibujo del panel muestra el paso en curso:\n%s", strings.Join(d.Lineas, "\n"))
	}
	correrFlujo(t, flujoItemMarcarCmd, map[string]string{"evidencia": "run_2"}, "pago", "a", "i1", "pasa")
	if d := verFlujo(t, "pago", nil); strings.Contains(strings.Join(d.Lineas, "\n"), "▶") {
		t.Fatalf("marcada la prueba, el nodo ya no la muestra en curso:\n%s", strings.Join(d.Lineas, "\n"))
	}
}

// La IA que vuelve a correr una prueba (↻ del panel) recibe cómo mostrar su avance.
func TestFlujoItemProbar_LaPistaDiceComoMostrarElAvance(t *testing.T) {
	proyectoConFlujo(t)
	correrFlujo(t, flujoItemAgregarCmd, map[string]string{"de": "persona"}, "pago", "a", "prueba", "publica con el tag correcto")
	correrFlujo(t, flujoItemProbarCmd, nil, "pago", "a", "i1")
	if !strings.Contains(flujoItemAvanceCmd.Short, "en vivo") {
		t.Fatal("la ayuda de item avance dice para qué sirve")
	}
}
