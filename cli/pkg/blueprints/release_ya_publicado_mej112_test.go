package blueprints

import (
	"errors"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-112 (encuesta a las consolas, 2026-11-28): un pedido de «qdd blueprint release» falló con exit 1 cuando ya estaba
// publicado. Sin cambios desde el último tag no hay nada que hacer: es ErrSinCambios, que el comando dice con exit 0.
func TestPublicar_SinCambiosEsYaPublicado_MEJ112(t *testing.T) {
	sinGH(t)
	repo := gitOrgRepo(t)
	root := t.TempDir()
	if _, problems := AddManaged(AddInput{Root: root, Origen: repo, Blueprints: []string{"auth"}}); len(problems) > 0 {
		t.Fatal(problems)
	}
	_, err := Publicar(root, "")
	if !errors.Is(err, ErrSinCambios) {
		t.Fatalf("sin cambios es «ya publicado», no un error cualquiera: %v", err)
	}
}
