package puertas

import "testing"

// Rule: Prohibido usar 'else'
// MEJ-109: en un repositorio con los .pyc versionados, correr pytest los regenera y la puerta pedía otro audit aunque
// el código no había cambiado. Las cachés de Python (__pycache__, *.pyc) no cuentan para la huella.
func TestHuella_LasCachesDePythonNoLaCambian_MEJ109(t *testing.T) {
	dir := repoDePrueba(t)
	escribir(t, dir, "app.py", "x = 1\n")
	escribir(t, dir, "tests/__pycache__/test_app.cpython-314.pyc", "a")
	escribir(t, dir, "viejo.pyc", "a")
	git(t, dir, "add", "-A")
	git(t, dir, "-c", "user.name=p", "-c", "user.email=p@p", "commit", "-q", "-m", "con pyc versionados")
	h := mustHuella(t, dir)
	escribir(t, dir, "tests/__pycache__/test_app.cpython-314.pyc", "b")
	escribir(t, dir, "viejo.pyc", "b")
	if h != mustHuella(t, dir) {
		t.Fatal("correr pytest no deja viejo el audit")
	}
	escribir(t, dir, "app.py", "x = 2\n")
	if h == mustHuella(t, dir) {
		t.Fatal("el código sí cambia la huella")
	}
}
