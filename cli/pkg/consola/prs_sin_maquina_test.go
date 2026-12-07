package consola

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/puertas"
)

// Un trabajo del CI que GitHub canceló sin correr ningún paso (no le dio máquina) no es una falla del código: si qdd audit
// aprobó en esta máquina el mismo contenido del PR, el merge sigue y lo dice. Una falla real sigue bloqueando.
// (2026-12-07: cuatro PR quedaron sin integrar esperando una máquina macOS.)

// repoAprobado devuelve un repo cuyo HEAD tiene el contenido que aprobó qdd audit.
func repoAprobado(t *testing.T, aprobar bool) (string, string) {
	t.Helper()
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
	if aprobar {
		if err := puertas.RegistrarAprobado(dir); err != nil {
			t.Fatal(err)
		}
	}
	git("add", "-A")
	git("commit", "-q", "-m", "c")
	return dir, git("rev-parse", "HEAD")
}

// ghConCheck responde un PR con un check y los pasos que GitHub alcanzó a correr en su trabajo.
func ghConCheck(head, conclusion, pasos string, llamadas *[]string) gh {
	return func(dir string, args ...string) ([]byte, error) {
		*llamadas = append(*llamadas, strings.Join(args, " "))
		if args[0] == "pr" && args[1] == "view" {
			return []byte(`{"state":"OPEN","isDraft":false,"headRefOid":"` + head + `","statusCheckRollup":[` +
				`{"status":"COMPLETED","conclusion":"SUCCESS","name":"Audit"},` +
				`{"status":"COMPLETED","conclusion":"` + conclusion + `","name":"Rendimiento en macos-latest",` +
				`"detailsUrl":"https://github.com/o/r/actions/runs/1/job/4242"}]}`), nil
		}
		if args[0] == "api" {
			return []byte(pasos + "\n"), nil
		}
		return nil, nil
	}
}

func TestMergearPR_SinMaquinaYAprobadoEnLocalMergea(t *testing.T) {
	root, head := repoAprobado(t, true)
	var llamadas []string
	var salida strings.Builder
	if codigo := mergearPRCon(ghConCheck(head, "CANCELLED", "0", &llamadas), root, 69, &salida); codigo != 0 {
		t.Fatalf("sin máquina y aprobado en local, mergea: %d %s", codigo, salida.String())
	}
	if !strings.Contains(salida.String(), "Rendimiento en macos-latest") || !strings.Contains(salida.String(), "qdd audit") {
		t.Fatalf("dice qué trabajo no corrió y que valió el audit local: %s", salida.String())
	}
	if llamadas[len(llamadas)-1] != "pr merge 69 --merge" {
		t.Fatalf("mergea: %v", llamadas)
	}
}

func TestMergearPR_SinMaquinaSinAuditLocalNoMergeaYDiceQueHacer(t *testing.T) {
	root, head := repoAprobado(t, false)
	var llamadas []string
	var salida strings.Builder
	codigo := mergearPRCon(ghConCheck(head, "CANCELLED", "0", &llamadas), root, 69, &salida)
	if codigo != 1 || !strings.Contains(salida.String(), "máquina") || !strings.Contains(salida.String(), "qdd audit") {
		t.Fatalf("sin audit local no mergea y dice cómo seguir: %d %s", codigo, salida.String())
	}
}

func TestMergearPR_UnaFallaRealBloqueaAunqueElAuditLocalHayaPasado(t *testing.T) {
	root, head := repoAprobado(t, true)
	for _, c := range []struct{ conclusion, pasos string }{{"CANCELLED", "6"}, {"FAILURE", "6"}, {"TIMED_OUT", "6"}} {
		var llamadas []string
		var salida strings.Builder
		if codigo := mergearPRCon(ghConCheck(head, c.conclusion, c.pasos, &llamadas), root, 69, &salida); codigo != 1 {
			t.Fatalf("%s con pasos corridos es una falla real: %d %s", c.conclusion, codigo, salida.String())
		}
	}
}
