package comprension

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'

const fichaB = `id: mod-b
nombre: Módulo B
estado: aprobado
rutas:
    - cli/b.go
objetivo_operativo:
    problema: Algo que resolver.
objetivo_tecnologico:
    arquitectura: Una función.
    decisiones:
        - Sin red.
    invariantes:
        - Nunca borra nada.
ultima_revision: "2026-11-01"
`

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=p", "-c", "user.email=p@p", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func escribir(t *testing.T, dir, ruta, contenido string) {
	t.Helper()
	p := filepath.Join(dir, ruta)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repoConBase: un repositorio con la ficha mod-b y cli/b.go de 3 líneas, y una rama pr que sale de ahí.
func repoConBase(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	escribir(t, dir, ".qdd/project/modules/mod-b.yaml", fichaB)
	escribir(t, dir, "cli/b.go", "uno\ndos\ntres\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	git(t, dir, "checkout", "-q", "-b", "pr")
	return dir
}

func commitear(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "cambio")
}

// contrato: comprension#2b0eb042
func TestDetectar_UnaFichaNuevaEsAlgoNuevo(t *testing.T) {
	dir := repoConBase(t)
	escribir(t, dir, ".qdd/project/modules/mod-a.yaml", strings.ReplaceAll(fichaB, "mod-b", "mod-a"))
	commitear(t, dir)

	n, err := Detectar(dir, "main", "HEAD", "docs: algo")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(n.Fichas, []string{"mod-a"}) || !n.Nueva() {
		t.Fatalf("fichas nuevas o cambiadas = %v, nueva = %v", n.Fichas, n.Nueva())
	}
}

// contrato: comprension#2b0eb042
func TestDetectar_UnaInvarianteCambiadaEsAlgoNuevo(t *testing.T) {
	dir := repoConBase(t)
	escribir(t, dir, ".qdd/project/modules/mod-b.yaml", strings.Replace(fichaB, "Nunca borra nada.", "Nunca borra nada sin preguntar.", 1))
	commitear(t, dir)

	n, err := Detectar(dir, "main", "HEAD", "fix: algo")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(n.Fichas, []string{"mod-b"}) {
		t.Fatalf("fichas nuevas o cambiadas = %v", n.Fichas)
	}
}

// contrato: comprension#2b0eb042
func TestDetectar_RutasORevisionDeUnaFichaNoSonAlgoNuevo(t *testing.T) {
	dir := repoConBase(t)
	ficha := strings.Replace(fichaB, `"2026-11-01"`, `"2026-11-29"`, 1)
	ficha = strings.Replace(ficha, "    - cli/b.go\n", "    - cli/b.go\n    - cli/c.go\n", 1)
	escribir(t, dir, ".qdd/project/modules/mod-b.yaml", ficha)
	escribir(t, dir, "cli/b.go", "uno\nDOS\ntres\n")
	commitear(t, dir)

	n, err := Detectar(dir, "main", "HEAD", "fix(b): corrige dos")
	if err != nil {
		t.Fatal(err)
	}
	if n.Nueva() {
		t.Fatalf("un fix que solo toca rutas y revisión trae algo nuevo: %+v", n)
	}
}

// contrato: comprension#2b0eb042
func TestDetectar_UnTituloFeatEsAlgoNuevo(t *testing.T) {
	dir := repoConBase(t)
	escribir(t, dir, "cli/b.go", "uno\ndos\ntres\ncuatro\n")
	commitear(t, dir)

	for titulo, nueva := range map[string]bool{"feat(b): cuatro": true, "feat: cuatro": true, "feature: x": false, "fix: feat": false} {
		n, err := Detectar(dir, "main", "HEAD", titulo)
		if err != nil {
			t.Fatal(err)
		}
		if n.Nueva() != nueva {
			t.Errorf("%q: nueva = %v, se esperaba %v", titulo, n.Nueva(), nueva)
		}
	}
}

func TestDetectar_LineasCambiadasYCitablesDelPR(t *testing.T) {
	dir := repoConBase(t)
	escribir(t, dir, "cli/b.go", "uno\nDOS\ntres\ncuatro\n")
	commitear(t, dir)

	n, err := Detectar(dir, "main", "HEAD", "feat: x")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(n.Lineas["cli/b.go"], map[int]bool{2: true, 4: true}) {
		t.Fatalf("líneas cambiadas = %v", n.Lineas)
	}
	for _, texto := range []string{"Nunca borra nada.", "Sin red."} {
		cita := "mod-b#" + modules.IDInvariante(texto)
		if !n.Citables[cita] {
			t.Errorf("%s (%q) no es citable: %v", cita, texto, n.Citables)
		}
	}
	if !n.Decisiones["mod-b#"+modules.IDInvariante("Sin red.")] || n.Decisiones["mod-b#"+modules.IDInvariante("Nunca borra nada.")] {
		t.Fatalf("decisiones = %v", n.Decisiones)
	}
}

func TestDetectar_UnaBaseQueNoExisteFallaConElMotivo(t *testing.T) {
	dir := repoConBase(t)
	_, err := Detectar(dir, "no-existe", "HEAD", "feat: x")
	if err == nil || !strings.Contains(err.Error(), "no-existe") {
		t.Fatalf("err = %v", err)
	}
}

// Las preguntas que la IA prepara en un worktree son las que el panel busca desde el checkout principal.
func TestClaveDelRepositorio_EsLaMismaEnCadaWorktree(t *testing.T) {
	dir := repoConBase(t)
	otro := filepath.Join(t.TempDir(), "otra-carpeta")
	git(t, dir, "worktree", "add", "-q", otro, "main")

	if a, b := ClaveDelRepositorio(dir), ClaveDelRepositorio(otro); a != b {
		t.Fatalf("checkout principal = %q, worktree = %q", a, b)
	}
	sinGit := t.TempDir()
	if got := ClaveDelRepositorio(sinGit); got != ClaveProyecto(sinGit) {
		t.Fatalf("sin git = %q, se esperaba %q", got, ClaveProyecto(sinGit))
	}
}
