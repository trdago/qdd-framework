package consola

import (
	"reflect"
	"testing"
)

// Rule: Prohibido usar 'else'

// FND-349 (2026-12-04): tras un apagón, una sesión de Claude Code reabrió las 9 consolas desde su propio proceso. Cada
// terminal heredó CLAUDE_CODE_CHILD_SESSION=1, Claude Code las tomó por subsesiones y dejó de guardar su conversación
// («Transcript saving is off»): lo hecho desde entonces no se puede retomar y nada lo avisaba. Una subsesión de verdad
// corre bajo otro claude; una consola con la marca y sin un claude arriba la heredó por error.
func TestConsolasSinTranscripcion_LaMarcaSinUnClaudeArriba_FND349(t *testing.T) {
	tabla := map[int]Proceso{
		1:   {PID: 1, Nombre: "systemd"},
		10:  {PID: 10, Padre: 1, Nombre: "alacritty"},
		11:  {PID: 11, Padre: 10, Nombre: "bash"},
		12:  {PID: 12, Padre: 11, Nombre: "claude", Carpeta: "/p/heredada", Hija: true},
		20:  {PID: 20, Padre: 1, Nombre: "bash"},
		21:  {PID: 21, Padre: 20, Nombre: "claude", Carpeta: "/p/sana"},
		22:  {PID: 22, Padre: 21, Nombre: "qdd"},
		23:  {PID: 23, Padre: 22, Nombre: "claude", Carpeta: "/p/sana", Hija: true},
		30:  {PID: 30, Padre: 99, Nombre: "claude", Carpeta: "/p/huerfana", Hija: true},
		40:  {PID: 40, Padre: 41, Nombre: "claude", Carpeta: "/p/ciclo", Hija: true},
		41:  {PID: 41, Padre: 40, Nombre: "bash"},
		500: {PID: 500, Padre: 1, Nombre: "claude", Carpeta: "/p/otra-sana"},
	}
	got := ConsolasSinTranscripcion(tabla)
	quiere := []Proceso{tabla[40], tabla[12], tabla[30]}
	if !reflect.DeepEqual(got, quiere) {
		t.Fatalf("solo las que tienen la marca sin un claude arriba, por carpeta:\n got %+v\nwant %+v", got, quiere)
	}
}
