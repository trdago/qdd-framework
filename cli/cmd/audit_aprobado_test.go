package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/puertas"
)

// Un qdd audit aprobado deja anotado su contenido aunque las puertas estén apagadas: el merge por pedido lo usa cuando
// GitHub no le da máquina a un trabajo del CI.
func TestAudit_AprobadoQuedaAnotadoParaElMerge(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=p", "-c", "user.email=p@p.p"}, args...)...).Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	marcaDelAudit(dir)()
	git("add", "-A")
	git("commit", "-q", "-m", "c")
	if !puertas.AprobadoEnLocal(dir, git("rev-parse", "HEAD")) {
		t.Fatal("lo que aprobó qdd audit no quedó anotado")
	}
}
