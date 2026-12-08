package modules

import "testing"

// Rule: Prohibido usar 'else'
// FND-385: una prueba de pytest se llama test_*.py esté donde esté; su cita «contrato: ficha#id» se leía solo dentro
// de una carpeta tests/. Y un .venv trae miles de test_*.py ajenos que no se recorren.
func TestCitas_PytestFueraDeTestsYSinVenv_FND385(t *testing.T) {
	root := t.TempDir()
	escribir(t, root, "experimentos/pruebas/test_repetir.py", "# contrato: experimentos#e2e3755b\n")
	escribir(t, root, "experimentos/.venv/lib/site-packages/x/test_ajeno.py", "# contrato: experimentos#00000000\n")
	escribir(t, root, "experimentos/venv/lib/test_ajeno.py", "# contrato: experimentos#11111111\n")
	citas := CitasDePruebas(root)
	if len(citas["experimentos#e2e3755b"]) != 1 {
		t.Fatalf("la cita de pruebas/test_repetir.py se lee: %v", citas)
	}
	if len(citas["experimentos#00000000"])+len(citas["experimentos#11111111"]) != 0 {
		t.Fatalf("un entorno virtual no se recorre: %v", citas)
	}
}
