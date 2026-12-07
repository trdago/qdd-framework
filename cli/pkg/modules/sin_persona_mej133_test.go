package modules

import (
	"strings"
	"testing"
)

func entorno(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

// Una sesión de claude -p corre con CLAUDE_CODE_ENTRYPOINT=sdk-cli (medido en el RFC 0030); la consola, con cli.
func TestSinPersona_SoloConUnaSesionDelSDK_MEJ133(t *testing.T) {
	casos := map[string]bool{"sdk-cli": true, "sdk-ts": true, "sdk-py": true, "cli": false, "claude-vscode": false, "": false}
	for entrada, quiero := range casos {
		if got := SinPersona(entorno(map[string]string{"CLAUDE_CODE_ENTRYPOINT": entrada})); got != quiero {
			t.Errorf("CLAUDE_CODE_ENTRYPOINT=%q: SinPersona=%v, quiero %v", entrada, got, quiero)
		}
	}
}

func TestContexto_SinPersonaNoPideDeclararLaTareaNiElPanel_MEJ133(t *testing.T) {
	root := t.TempDir()
	sin := BuildContext(ContextInput{Root: root, SinPersona: true})
	if strings.Contains(sin, "accion=activar") || strings.Contains(sin, "Autorización según el modo") {
		t.Fatalf("sin persona, el contexto no pide declarar la tarea ni habla del panel:\n%s", sin)
	}
	if !strings.Contains(sin, "Sesión sin persona") || !strings.Contains(sin, "respuesta final") {
		t.Fatalf("sin persona, el contexto dice qué hacer en vez del panel:\n%s", sin)
	}
	con := BuildContext(ContextInput{Root: root})
	if !strings.Contains(con, "accion=activar") || strings.Contains(con, "Sesión sin persona") {
		t.Fatalf("con persona, el contexto sigue pidiendo declarar la tarea:\n%s", con)
	}
}

func TestContexto_ValeParaLaSesion_MEJ134(t *testing.T) {
	if c := BuildContext(ContextInput{Root: t.TempDir()}); !strings.Contains(c, "vale para toda la sesión") {
		t.Fatalf("el contexto dice que basta pedirlo una vez por módulo:\n%s", c)
	}
}

func TestMetodo_AuditoriaUnaVezAlTerminar_MEJ136(t *testing.T) {
	if m := MetodoDeTrabajo(); !strings.Contains(m, "una vez, al terminar") || !strings.Contains(m, "pruebas del módulo") {
		t.Fatalf("la forma de trabajo dice que el gate corre una vez, al terminar:\n%s", m)
	}
}
