package consola

import (
	"os"
	"path/filepath"
	"testing"
)

// Rule: Prohibido usar 'else'

// FND-349: la tabla sale de /proc: nombre y padre de status, carpeta de cwd y la marca de environ (exacta: una
// variable que solo empieza igual no cuenta).
func TestTablaProcesos_LeeNombrePadreCarpetaYMarca_FND349(t *testing.T) {
	raiz := t.TempDir()
	proceso := func(pid, status, environ, cwd string) {
		dir := filepath.Join(raiz, pid)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "status"), []byte(status), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "environ"), []byte(environ), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(cwd, filepath.Join(dir, "cwd")); err != nil {
			t.Fatal(err)
		}
	}
	proceso("12", "Name:\tclaude\nPPid:\t11\n", "HOME=/h\x00CLAUDE_CODE_CHILD_SESSION=1\x00", "/p/heredada")
	proceso("13", "Name:\tclaude\nPPid:\t11\n", "CLAUDE_CODE_CHILD_SESSION=10\x00", "/p/otra")
	if err := os.MkdirAll(filepath.Join(raiz, "self"), 0o700); err != nil {
		t.Fatal(err)
	}
	tabla, ok := tablaProcesos(raiz)
	if !ok || len(tabla) != 2 {
		t.Fatalf("dos procesos: %v %+v", ok, tabla)
	}
	if p := tabla[12]; p.Nombre != "claude" || p.Padre != 11 || p.Carpeta != "/p/heredada" || !p.Hija {
		t.Fatalf("12: %+v", p)
	}
	if tabla[13].Hija {
		t.Fatalf("otra variable no es la marca: %+v", tabla[13])
	}
}
