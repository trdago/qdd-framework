package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'

const fichaNuevaComprension = `id: mod-a
nombre: Módulo A
estado: borrador
rutas:
    - cli/a.go
objetivo_operativo:
    problema: Algo que resolver.
objetivo_tecnologico:
    arquitectura: Una función.
    invariantes:
        - Nunca borra nada.
`

// repoConPRNuevo: main con un README y la rama pr, que agrega la ficha mod-a y cli/a.go. Devuelve la carpeta y el
// commit del PR.
func repoConPRNuevo(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	gitEn(t, dir, "init", "-q", "-b", "main")
	gitEn(t, dir, "config", "user.name", "p")
	gitEn(t, dir, "config", "user.email", "p@p")
	gitEn(t, dir, "config", "commit.gpgsign", "false")
	escribirEnPR(t, dir, "README.md", "hola\n")
	gitEn(t, dir, "add", ".")
	gitEn(t, dir, "commit", "-q", "-m", "base")
	gitEn(t, dir, "update-ref", "refs/remotes/origin/main", "main")
	gitEn(t, dir, "checkout", "-q", "-b", "pr")
	escribirEnPR(t, dir, ".qdd/project/modules/mod-a.yaml", fichaNuevaComprension)
	escribirEnPR(t, dir, "cli/a.go", "package a\n")
	gitEn(t, dir, "add", ".")
	gitEn(t, dir, "commit", "-q", "-m", "feat: a")
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return dir, strings.TrimSpace(string(head))
}

func escribirEnPR(t *testing.T, dir, ruta, contenido string) {
	t.Helper()
	p := filepath.Join(dir, ruta)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
}

func preguntaComprension(texto, evidencia string) string {
	return fmt.Sprintf(`{"texto": %q, "alternativas": ["Se reintenta solo", "Se pierde el dato", "Avisa a la persona", "Corta el proceso"], "correcta": 0, "por_que": "Lo dice la ficha.", "evidencia": %q}`, texto, evidencia)
}

func bancoComprension() string {
	cita := "mod-a#" + modules.IDInvariante("Nunca borra nada.")
	var puntos []string
	for i, tipo := range []string{"negocio", "tecnico", "tecnico"} {
		puntos = append(puntos, fmt.Sprintf(`{"tipo": %q, "ficha": "mod-a", "principal": %s, "reserva": %s}`, tipo,
			preguntaComprension(fmt.Sprintf("¿Qué pasa si falla la red? (%d)", i), cita),
			preguntaComprension(fmt.Sprintf("¿Y si falla el disco? (%d)", i), "cli/a.go:1")))
	}
	return `{"puntos": [` + strings.Join(puntos, ", ") + `]}`
}

func TestComprension_PrepararGuardaYEstadoNoMuestraLasPreguntas(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	dir, _ := repoConPRNuevo(t)

	msg, err := prepararComprension(dir, []byte(bancoComprension()), 7, "main", "feat: a")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg, "PR #7: 3 puntos listos") {
		t.Fatalf("msg = %q", msg)
	}
	estado, err := estadoComprension(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(estado, "#7 · 3 puntos (1 de negocio, 2 técnicos)") || strings.Contains(estado, "falla la red") {
		t.Fatalf("estado = %q", estado)
	}
}

func TestComprension_UnBancoMalHechoDiceCadaMotivo(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	dir, _ := repoConPRNuevo(t)

	banco := strings.Replace(bancoComprension(), `"cli/a.go:1"`, `"cli/a.go:9"`, 1)
	_, err := prepararComprension(dir, []byte(banco), 7, "main", "feat: a")
	if err == nil || !strings.Contains(err.Error(), "punto 1, reserva: la evidencia cli/a.go:9") {
		t.Fatalf("err = %v", err)
	}
}

func TestComprension_SinNumeroDePRNiYAMLNoPrepara(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	dir, _ := repoConPRNuevo(t)
	if _, err := prepararComprension(dir, []byte(bancoComprension()), 0, "main", "feat: a"); err == nil || !strings.Contains(err.Error(), "--pr") {
		t.Fatalf("sin PR: err = %v", err)
	}
	if _, err := prepararComprension(dir, []byte("puntos: [\n"), 7, "main", "feat: a"); err == nil || !strings.Contains(err.Error(), "YAML") {
		t.Fatalf("YAML roto: err = %v", err)
	}
}

// ghFalso deja en el PATH un gh que responde el PR con ese commit.
func ghFalso(t *testing.T, head string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("el gh falso es un script de sh")
	}
	bin := t.TempDir()
	script := fmt.Sprintf("#!/bin/sh\necho '{\"title\":\"feat: a\",\"baseRefName\":\"main\",\"headRefOid\":\"%s\"}'\n", head)
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestComprension_SinBaseLaLeeDelPRYExigeSuUltimoCommit(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	dir, head := repoConPRNuevo(t)

	ghFalso(t, head)
	if _, err := prepararComprension(dir, []byte(bancoComprension()), 7, "", ""); err != nil {
		t.Fatalf("en el último commit del PR: %v", err)
	}

	ghFalso(t, strings.Repeat("0", 40))
	_, err := prepararComprension(dir, []byte(bancoComprension()), 7, "", "")
	if err == nil || !strings.Contains(err.Error(), "no es el último commit del PR #7") {
		t.Fatalf("err = %v", err)
	}
}

func TestComprension_UnPRSinNadaNuevoNoPidePreguntas(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	dir, _ := repoConPRNuevo(t)
	gitEn(t, dir, "rm", "-q", ".qdd/project/modules/mod-a.yaml")
	gitEn(t, dir, "-c", "user.name=p", "-c", "user.email=p@p", "commit", "-q", "-m", "fix: sin ficha")

	msg, err := prepararComprension(dir, []byte(bancoComprension()), 7, "main", "fix: sin ficha")
	if err != nil || !strings.Contains(msg, "se integra sin preguntas") {
		t.Fatalf("msg = %q, err = %v", msg, err)
	}
}
