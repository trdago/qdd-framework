package cmd

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// qddSuelto corre este binario como qdd con esos argumentos en una carpeta vacía, con HOME y QDD_HOME temporales.
func qddSuelto(t *testing.T, args ...string) (string, int) {
	t.Helper()
	home := t.TempDir()
	c := exec.Command(os.Args[0], args...)
	c.Dir = t.TempDir()
	c.Env = append(os.Environ(), envComoQDD+"=1", "HOME="+home, "USERPROFILE="+home, "QDD_HOME="+filepath.Join(home, "qdd"), "XDG_CONFIG_HOME="+filepath.Join(home, ".config"))
	out, err := c.CombinedOutput()
	var salida *exec.ExitError
	if errors.As(err, &salida) {
		return string(out), salida.ExitCode()
	}
	if err != nil {
		t.Fatalf("qdd %v no corrió: %v", args, err)
	}
	return string(out), 0
}

// FND-411 (2026-12-26): un comando que no existe (qdd status, o un error de tipeo como qdd audti) imprimía un aviso
// sobre un «motor cognitivo deprecado» y salía con 0: «qdd audti && git commit» commiteaba sin auditar. Un comando
// desconocido sale distinto de 0, lo dice en una línea y sugiere el parecido.
func TestComandoDesconocido_SaleConErrorYSugiereElParecido_FND411(t *testing.T) {
	casos := []struct{ escrito, sugiere string }{
		{"audti", "qdd audit"},
		{"status", "qdd estado"},
		{"nada-parecido-a-ningun-comando", "qdd --help"},
	}
	for _, c := range casos {
		out, codigo := qddSuelto(t, c.escrito)
		if codigo == 0 {
			t.Errorf("qdd %s salió con 0:\n%s", c.escrito, out)
		}
		if !strings.Contains(out, "«"+c.escrito+"»") || !strings.Contains(out, c.sugiere) {
			t.Errorf("qdd %s no dice qué falló ni sugiere %q:\n%s", c.escrito, c.sugiere, out)
		}
		if strings.Contains(out, "motor cognitivo") {
			t.Errorf("qdd %s sigue hablando del motor deprecado:\n%s", c.escrito, out)
		}
	}
	if out, codigo := qddSuelto(t, "version"); codigo != 0 {
		t.Errorf("un comando que existe sigue saliendo con 0: %d\n%s", codigo, out)
	}
}
