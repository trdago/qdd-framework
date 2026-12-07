package puertas

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Lo que qdd audit aprobó en local queda anotado por contenido, para todos los worktrees: así el merge puede saber que un
// commit ya pasó las pruebas en la máquina de quien lo hizo aunque GitHub no le haya dado máquina a un trabajo del CI.

func repoAprobados(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, a := range [][]string{{"init", "-q"}, {"config", "user.email", "p@p.p"}, {"config", "user.name", "p"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, a...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", a, err, out)
		}
	}
	escribirAprobados(t, dir, "codigo.go", "package x\n")
	return dir
}

func escribirAprobados(t *testing.T, dir, ruta, texto string) {
	t.Helper()
	p := filepath.Join(dir, ruta)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(texto), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commitear(t *testing.T, dir string) string {
	t.Helper()
	for _, a := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", "c"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, a...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", a, err, out)
		}
	}
	head, err := gitSalida(dir, nil, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return head
}

func TestAprobados_ElCommitDeLoQueAproboElAuditCuenta(t *testing.T) {
	dir := repoAprobados(t)
	if err := RegistrarAprobado(dir); err != nil {
		t.Fatal(err)
	}
	escribirAprobados(t, dir, Tablero, "tareas: []\n")
	head := commitear(t, dir)
	if !AprobadoEnLocal(dir, head) {
		t.Fatal("el audit aprobó este mismo contenido (el tablero no cuenta) y no se reconoce")
	}
}

func TestAprobados_OtroContenidoNoCuenta(t *testing.T) {
	dir := repoAprobados(t)
	if err := RegistrarAprobado(dir); err != nil {
		t.Fatal(err)
	}
	escribirAprobados(t, dir, "codigo.go", "package x // otro\n")
	head := commitear(t, dir)
	if AprobadoEnLocal(dir, head) {
		t.Fatal("un commit con código que el audit no vio cuenta como aprobado")
	}
}

func TestAprobados_UnCommitDesconocidoNoCuenta(t *testing.T) {
	dir := repoAprobados(t)
	if AprobadoEnLocal(dir, "0123456789abcdef0123456789abcdef01234567") || AprobadoEnLocal(dir, "") {
		t.Fatal("un commit que git no tiene no puede contar como aprobado")
	}
}
