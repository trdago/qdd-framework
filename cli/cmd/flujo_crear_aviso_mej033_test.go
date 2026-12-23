package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// MEJ-033 (FND-374): un panel que se abre o se recarga después de crear el flujo no abre la pestaña (la primera lista
// no abre nada, decisión de la ficha). qdd flujo crear no puede prometer que se abre: dice dónde encontrarlo.
func TestFlujoCrear_NoPrometeAbrirYDiceDondeEncontrarlo(t *testing.T) {
	root := proyectoConFlujo(t)
	archivo := filepath.Join(root, "h.yaml")
	if err := os.WriteFile(archivo, []byte(flujoDePrueba), 0o644); err != nil {
		t.Fatal(err)
	}
	salida := correrFlujo(t, flujoCrearCmd, nil, archivo)
	for _, prohibido := range []string{"lo abre", "lo muestra en la pestaña"} {
		if strings.Contains(salida, prohibido) {
			t.Errorf("no debe prometer «%s»: un panel recargado no abre la pestaña: %q", prohibido, salida)
		}
	}
	if !strings.Contains(salida, "botón Flujos") {
		t.Errorf("debe decir dónde encontrarlo si la pestaña no se abre: %q", salida)
	}
	if strings.Contains(flujoCmd.Long+flujoCrearCmd.Long, "lo abre en su propia pestaña") {
		t.Error("la ayuda no debe prometer una pestaña propia: todos van en la pestaña Flujos")
	}
}
