package modules

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'

// FND-340 (auditoría de las consolas, 2026-12-04): el método pide la ficha y las pruebas antes del código, pero
// qdd_module_save rechazaba la ficha porque sus rutas todavía no existían (19 rechazos en 6 proyectos). Guardar y aprobar
// aceptan una ruta que todavía no existe; qdd audit (HEART-01) sigue exigiendo que exista, y ahí se atrapa una ruta mal
// escrita: al commitear, el código ya tiene que estar.
func TestFicha_SeGuardaYApruebaAntesQueSuCodigo_FND340(t *testing.T) {
	root := gitRepo(t)
	put(t, root, "README.md", "hola\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "init")

	if _, problems := Save(root, validador()); len(problems) > 0 {
		t.Fatalf("una ficha nueva puede nombrar el código que todavía no existe: %v", problems)
	}
	if _, problems := Approve(root, "validador"); len(problems) > 0 {
		t.Fatalf("y se puede aprobar antes de escribirlo: %v", problems)
	}
	m, _ := Find(root, "validador")
	if problems := m.Validate(root); !strings.Contains(strings.Join(problems, "\n"), "'internal/validador' no existe") {
		t.Fatalf("el audit sigue exigiendo que exista: %v", problems)
	}
}
