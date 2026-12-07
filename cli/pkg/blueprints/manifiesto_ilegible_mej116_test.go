package blueprints

import (
	"path/filepath"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-116 (encuesta a las consolas, 2026-11-28): un «:» dentro de un texto dejó el blueprint.yaml de un aporte sin
// poder leerse. contribute omitió la línea de calidad sin avisar y recién certify mostró «YAML inválido: line 230».
// contribute tiene que fallar ahí, con el archivo y la línea.
func TestManifiestoIlegible_DiceElArchivoYLaLinea_MEJ116(t *testing.T) {
	roto := t.TempDir()
	writeFile(t, filepath.Join(roto, ManifestName), "id: auth\nnombre: Auth\ndescripcion: dice: algo: con dos puntos\n  mal: sangrado\n")
	err := ManifiestoIlegible(roto)
	if err == nil || !strings.Contains(err.Error(), ManifestName) || !strings.Contains(err.Error(), "line") {
		t.Fatalf("un blueprint.yaml que no se puede leer se informa con su archivo y su línea: %v", err)
	}
	if err := ManifiestoIlegible(t.TempDir()); err != nil {
		t.Fatalf("un aporte nuevo todavía sin blueprint.yaml no es un error: %v", err)
	}
	bien := t.TempDir()
	writeFile(t, filepath.Join(bien, ManifestName), authBlueprint)
	if err := ManifiestoIlegible(bien); err != nil {
		t.Fatalf("uno que se lee bien no es un error: %v", err)
	}
}
