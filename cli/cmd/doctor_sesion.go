package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'

// nombreSesionLate es el nombre del check de la sesión que late en doctor.
const nombreSesionLate = "Sesión de Claude Code que late (baúl, teléfono)"

// checkSesionLate revisa, desde una sesión de Claude Code, que el panel la anote como viva en el proyecto: el baúl le
// pide permiso solo a una sesión que late (FND-191). Fuera de una sesión no hay qué revisar.
func checkSesionLate(projectPath string, now time.Time) *CheckItem {
	sesion := estado.SesionActual()
	if sesion == "" {
		return nil
	}
	if consola.SesionLate(projectPath, sesion, now) {
		return &CheckItem{Name: nombreSesionLate, Success: true, Error: "la sesión " + sesion + " late en este proyecto"}
	}
	if arriba := carpetaDondeLate(projectPath, sesion, now); arriba != "" {
		return &CheckItem{Name: nombreSesionLate, Error: "la sesión " + sesion + " late en " + arriba + ", no en este proyecto: Claude Code se abrió en la carpeta de arriba. Abre Claude Code en esta carpeta para usar el baúl aquí"}
	}
	return &CheckItem{Name: nombreSesionLate, Error: "la sesión " + sesion + " no late en este proyecto: el baúl no puede pedir permiso ni llegan las instrucciones del teléfono. Escribe /reload-plugins y abre el panel; si sigue igual, actualiza qdd (FND-191 lo corrigió en 2.10.0-rc.55)"}
}

// carpetaDondeLate busca la sesión en las carpetas de arriba que también son proyectos de QDD.
func carpetaDondeLate(projectPath, sesion string, now time.Time) string {
	abs, err := filepath.Abs(projectPath)
	if err != nil {
		return ""
	}
	for dir := filepath.Dir(abs); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".qdd")); err != nil {
			continue
		}
		if consola.SesionLate(dir, sesion, now) {
			return dir
		}
	}
	return ""
}

// tablaDeProcesos lee los procesos de la máquina; las pruebas la reemplazan.
var tablaDeProcesos = consola.TablaProcesos

// nombreTranscripcion es el nombre del check de las consolas que guardan su conversación.
const nombreTranscripcion = "Consolas que guardan su conversación"

// checkTranscripcion avisa de las consolas que heredaron la marca de subsesión (FND-349): no guardan su conversación y
// no se podrán retomar. No las cierra: lo que no guardaron se pierde al cerrarlas.
func checkTranscripcion(tabla map[int]consola.Proceso, medida bool) *CheckItem {
	if !medida {
		return &CheckItem{Name: nombreTranscripcion, Success: true, Error: "sin medir: en este sistema no se lee la tabla de procesos"}
	}
	afectadas := consola.ConsolasSinTranscripcion(tabla)
	if len(afectadas) == 0 {
		return &CheckItem{Name: nombreTranscripcion, Success: true, Error: "todas la guardan"}
	}
	carpetas := make([]string, 0, len(afectadas))
	for _, p := range afectadas {
		carpetas = append(carpetas, p.Carpeta)
	}
	return &CheckItem{Name: nombreTranscripcion, Error: fmt.Sprintf("%d consolas no guardan su conversación (%s): se abrieron desde otra sesión de Claude Code y heredaron "+
		"CLAUDE_CODE_CHILD_SESSION. Pide a cada una que deje su estado en el tablero, ciérrala y ábrela tú desde una terminal nueva con "+
		"'claude --resume <id>' o 'claude -c' en su carpeta", len(afectadas), strings.Join(carpetas, ", "))}
}
