package blueprints

import (
	"path/filepath"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-117 (encuesta a las consolas, 2026-11-28): qdd_blueprint_list con seccion=calidad sobre el id de un aporte
// respondía «el proyecto no tiene blueprints importados»: no se veía el detalle de ⚠/✂ de la receta que se estaba
// editando. Con un id, la calidad mide el aporte en curso si hay uno; sin aporte, lo importado o lo publicado.
func TestMedir_UnIdConAporteEnCursoMideElAporte_MEJ117(t *testing.T) {
	repo := gitOrgRepo(t)
	root := t.TempDir()
	if _, problems := AddManaged(AddInput{Root: root, Origen: repo, Ref: "v1.0.0", Blueprints: []string{"auth"}}); len(problems) > 0 {
		t.Fatal(problems)
	}
	ap, err := Aportar(root, "auth", "")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(ap.Carpeta, ManifestName), strings.Replace(authBlueprint, "version: 1.0.0", "version: 1.1.0-aporte", 1))
	c, _, err := Medir(root, []string{"auth"})
	if err != nil || len(c) != 1 || c[0].Ref != "auth@1.1.0-aporte" {
		t.Fatalf("la calidad de un id con aporte en curso mide el aporte: %+v %v", c, err)
	}
}

func TestMedir_UnIdNuevoSinFuenteDiceComoMedirElAporte_MEJ117(t *testing.T) {
	_, _, err := Medir(t.TempDir(), []string{"whatsapp-web"})
	if err == nil || !strings.Contains(err.Error(), "carpeta del aporte") {
		t.Fatalf("sin fuente ni importados, dice que se puede pasar la carpeta del aporte: %v", err)
	}
}
