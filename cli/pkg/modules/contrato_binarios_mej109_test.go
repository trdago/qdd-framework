package modules

import "testing"

// Rule: Prohibido usar 'else'
// MEJ-109 (encuesta a las consolas, 2026-11-28): qdd modules context dijo «probado en
// tests/__pycache__/test_x.cpython-314-pytest-9.1.1.pyc:115». Un .pyc está bajo tests/ y lleva el texto de la prueba
// compilado; no es una prueba. Las citas no se buscan en __pycache__ ni en archivos binarios.
func TestCitas_NoSeBuscanEnCachesNiEnBinarios_MEJ109(t *testing.T) {
	root := t.TempDir()
	cita := CitaInvariante("pagos", "1234abcd")
	escribir(t, root, "tests/test_x.py", "# "+cita+"\n")
	escribir(t, root, "tests/__pycache__/test_x.cpython-314.pyc", "\x00\x01"+cita+"\n")
	escribir(t, root, "tests/datos_test.bin", "\x00"+cita+"\n")
	got := CitasDePruebas(root)["pagos#1234abcd"]
	if len(got) != 1 || got[0] != "tests/test_x.py:1" {
		t.Fatalf("solo la prueba de verdad: %v", got)
	}
}
