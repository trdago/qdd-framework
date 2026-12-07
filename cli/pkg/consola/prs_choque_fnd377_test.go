package consola

import (
	"os/exec"
	"strings"
	"testing"
)

// FND-377 (2026-12-07): el merge de #437 falló con «No se pudo mergear el #437: exit status 1». El PR chocaba con su
// base y gh lo decía en stderr, pero el pedido no lo leía ni lo mostraba: la persona y la IA no sabían por qué.
func TestMergearPR_UnPRQueChocaConSuBaseLoDiceSinIntentar_FND377(t *testing.T) {
	var llamadas []string
	gh := func(dir string, args ...string) ([]byte, error) {
		llamadas = append(llamadas, strings.Join(args, " "))
		return []byte(`{"state":"OPEN","isDraft":false,"mergeable":"CONFLICTING","baseRefName":"feat/panel-flujo","statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`), nil
	}
	var salida strings.Builder
	codigo := mergearPRCon(gh, t.TempDir(), 437, &salida)
	if codigo != 1 || !strings.Contains(salida.String(), "choca con feat/panel-flujo") {
		t.Fatalf("dice que choca con su base: %d %q", codigo, salida.String())
	}
	if len(llamadas) != 1 {
		t.Fatalf("no intenta el merge: %v", llamadas)
	}
}

func TestMergearPR_MientrasGitHubCalculaSiChocaEsperaTodaviaNo_FND377(t *testing.T) {
	codigo, dice := veredictoPR(437, VistaPR{Estado: "OPEN", Mergeable: "UNKNOWN"})
	if codigo != CodigoTodaviaNo || !strings.Contains(dice, "Todavía no") {
		t.Fatalf("UNKNOWN espera: %d %q", codigo, dice)
	}
}

func TestErrorDeGH_MuestraLoQueDijoGHEnStderr_FND377(t *testing.T) {
	err := &exec.ExitError{Stderr: []byte("X Pull request #437 is not mergeable: the merge commit cannot be cleanly created.\n")}
	if dice := errorDeGH(err); !strings.Contains(dice, "is not mergeable") {
		t.Fatalf("muestra el stderr de gh: %q", dice)
	}
}
