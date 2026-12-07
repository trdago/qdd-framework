package blueprints

import (
	"path/filepath"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-114 (encuesta a las consolas, 2026-11-28): en un proyecto sin repositorio de la organización registrado,
// qdd_blueprint_contribute con origen preparaba el aporte de un blueprint nuevo, pero el mismo tool con
// certificar=preparar y el mismo origen respondía que el proyecto no tiene repositorio: certificar ignoraba el origen.
func TestCarpetaDeAporte_UnBlueprintNuevoConOrigenSinRepositorioRegistrado_MEJ114(t *testing.T) {
	repo := gitOrgRepo(t)
	root := t.TempDir()
	ap, err := Aportar(root, "whatsapp-web", repo)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(ap.Carpeta, ManifestName), strings.Replace(strings.Replace(authBlueprint, "id: auth", "id: whatsapp-web", 1), "version: 1.0.0", "version: 0.1.0", 1))
	b, err := CarpetaDeAporte(root, "whatsapp-web", repo)
	if err != nil || b.ID != "whatsapp-web" {
		t.Fatalf("certificar encuentra el aporte en la fuente indicada: %+v %v", b, err)
	}
}
