package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// El CI de un PR corre los trabajos pesados (herméticas, Windows, rendimiento, certificar desde cero) solo si el PR toca su
// área; en main y al publicar, todos. Ante la duda (otro evento, una base que git no conoce, un cambio en el CI), todos.

func areasDelPR(t *testing.T, evento, base string, cambiar ...string) map[string]string {
	t.Helper()
	script, err := filepath.Abs("../../.github/areas-del-pr.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=p", "-c", "user.email=p@p.p"}, args...)...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	escribir := func(ruta string) {
		t.Helper()
		p := filepath.Join(dir, ruta)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(ruta+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "base")
	escribir("README.md")
	git("add", ".")
	git("commit", "-q", "-m", "base")
	git("checkout", "-q", "-b", "pr")
	for _, ruta := range cambiar {
		escribir(ruta)
	}
	git("add", ".")
	git("commit", "-q", "--allow-empty", "-m", "pr")
	c := exec.Command("sh", script, evento, base)
	c.Dir = dir
	out, err := c.Output()
	if err != nil {
		t.Fatalf("el script falló: %v", err)
	}
	areas := map[string]string{}
	for _, linea := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		k, v, _ := strings.Cut(linea, "=")
		areas[k] = v
	}
	return areas
}

func quiero(t *testing.T, areas map[string]string, esperado map[string]string) {
	t.Helper()
	for k, v := range esperado {
		if areas[k] != v {
			t.Errorf("%s=%q, quiero %q (todas: %v)", k, areas[k], v, areas)
		}
	}
}

func TestAreasDelPR_UnPRDeDocumentosNoCorreLoPesado(t *testing.T) {
	quiero(t, areasDelPR(t, "pull_request", "base", "docs/guia.md", "experimentos/x.py"),
		map[string]string{"go": "false", "ui": "false", "npm": "false"})
}

func TestAreasDelPR_UnPRDeGoCorreLoDeGo(t *testing.T) {
	quiero(t, areasDelPR(t, "pull_request", "base", "cli/pkg/x/x.go"), map[string]string{"go": "true", "ui": "false", "npm": "false"})
	quiero(t, areasDelPR(t, "pull_request", "base", ".qdd/core/reglas.md"), map[string]string{"go": "true"})
	quiero(t, areasDelPR(t, "pull_request", "base", "cli/ui/src/a.ts"), map[string]string{"go": "true", "ui": "true"})
	quiero(t, areasDelPR(t, "pull_request", "base", "npm/install.js"), map[string]string{"go": "false", "npm": "true"})
}

func TestAreasDelPR_AnteLaDudaCorreTodo(t *testing.T) {
	todo := map[string]string{"go": "true", "ui": "true", "npm": "true"}
	quiero(t, areasDelPR(t, "push", "base", "docs/guia.md"), todo)
	quiero(t, areasDelPR(t, "pull_request", "origin/no-existe", "docs/guia.md"), todo)
	quiero(t, areasDelPR(t, "pull_request", "base", ".github/workflows/quality.yml"), todo)
	quiero(t, areasDelPR(t, "pull_request", "base", "Makefile"), todo)
}
