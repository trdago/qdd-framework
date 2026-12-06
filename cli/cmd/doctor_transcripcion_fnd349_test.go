package cmd

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/consola"
)

// Rule: Prohibido usar 'else'

// FND-349: doctor dice qué consolas no guardan su conversación y cómo arreglarlo, sin cerrarlas por su cuenta (lo que
// no guardaron se pierde al cerrarlas: primero dejan su estado en el tablero).
func TestDoctor_ConsolasQueNoGuardanSuConversacion_FND349(t *testing.T) {
	heredada := map[int]consola.Proceso{
		11: {PID: 11, Padre: 1, Nombre: "bash"},
		12: {PID: 12, Padre: 11, Nombre: "claude", Carpeta: "/p/a", Hija: true},
		13: {PID: 13, Padre: 11, Nombre: "claude", Carpeta: "/p/b", Hija: true},
	}
	item := checkTranscripcion(heredada, true)
	if item.Success {
		t.Fatalf("dos consolas sin transcripción no es éxito: %+v", item)
	}
	for _, quiere := range []string{"2 consolas", "/p/a", "/p/b", "CLAUDE_CODE_CHILD_SESSION", "claude --resume", "tablero"} {
		if !strings.Contains(item.Error, quiere) {
			t.Errorf("dice %q: %s", quiere, item.Error)
		}
	}
	if item := checkTranscripcion(map[int]consola.Proceso{}, true); !item.Success {
		t.Fatalf("sin consolas afectadas está bien: %+v", item)
	}
	if item := checkTranscripcion(nil, false); !item.Success || !strings.Contains(item.Error, "sin medir") {
		t.Fatalf("sin tabla de procesos no se sabe, no es una falla: %+v", item)
	}
}
