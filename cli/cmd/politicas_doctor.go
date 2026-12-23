package cmd

import (
	"fmt"
	"strings"

	"github.com/qdd-framework/qdd/pkg/audit"
)

// Rule: Prohibido usar 'else'
// Políticas de calidad (la persona, 2026-12-08: «lo que QDD define como calidad puede ser opcional, pero por defecto
// tiene que venir activado»). POL-01: policies.yaml no nombra alguna; queda encendida igual, y doctor lo dice con cómo
// apagarla. --fix la escribe encendida, sin tocar las demás claves.

const grupoPoliticas = "Políticas de calidad (.qdd/policies.yaml)"

const itemPoliticas = "Políticas de calidad escritas (POL-01)"

func buildPoliticasChecks(projectPath string) *CheckGroup {
	g := &CheckGroup{Name: grupoPoliticas}
	sin := audit.CalidadSinNombrar(projectPath)
	if len(sin) == 0 {
		return g
	}
	g.Items = append(g.Items, &CheckItem{Name: itemPoliticas, Error: fmt.Sprintf(
		"%s no están en .qdd/policies.yaml y quedan encendidas. qdd doctor --fix las escribe en true; para apagar una, ponle false (p. ej. «%s: false»).",
		strings.Join(sin, ", "), sin[0])})
	return g
}

func repairPoliticas(projectPath string, g *CheckGroup) {
	if !groupHasFailures(g) {
		return
	}
	fmt.Println("  [~] Escribiendo encendidas las políticas de calidad que no se nombraban...")
	if err := audit.EscribirCalidadSinNombrar(projectPath); err != nil {
		fmt.Printf("  [!] %v\n", err)
	}
}
