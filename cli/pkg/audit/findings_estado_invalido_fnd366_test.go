package audit

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// FND-366 (MEJ-113, encuesta a las consolas, 2026-11-28): un finding con «status: verified» bloqueaba el gate diciendo
// que «no dice su estado», como si faltara la línea. La IA buscaba un status que sí estaba. Ahora nombra el valor que
// no sirve y los que sí; sin status el mensaje sigue igual.
func TestRunFindingsCheck_EstadoInvalidoDiceCualYLosValidos_FND366(t *testing.T) {
	cwd := t.TempDir()
	conFinding(t, cwd, "FND-001.yaml", "id: FND-001\nstatus: verified\n")
	vs := RunFindingsCheck(cwd)
	if len(vs) != 1 || vs[0].RuleID != "FND-01-SIN-ESTADO" {
		t.Fatalf("un status inválido sigue bloqueando con su regla: %+v", vs)
	}
	d := vs[0].Description
	for _, want := range []string{"«verified» no es un estado válido", "open", "resolved", "wontfix"} {
		if !strings.Contains(d, want) {
			t.Errorf("falta %q en %q", want, d)
		}
	}
	if strings.Contains(d, "no dice su estado") {
		t.Errorf("sí dice un estado: %q", d)
	}

	sin := t.TempDir()
	conFinding(t, sin, "FND-002.yaml", "id: FND-002\n")
	if d := RunFindingsCheck(sin)[0].Description; !strings.Contains(d, "no dice su estado") {
		t.Errorf("sin status: %q", d)
	}
}
