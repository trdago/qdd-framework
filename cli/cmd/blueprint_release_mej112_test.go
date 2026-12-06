package cmd

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/blueprints"
)

// Rule: Prohibido usar 'else'
// MEJ-112: «qdd blueprint release» sin nada que etiquetar sale con 0 y dice que ya está publicado; otro error sigue
// saliendo con 1.
func TestBlueprintRelease_YaPublicadoSaleConCero_MEJ112(t *testing.T) {
	dice, codigo := salidaDeRelease(fmt.Errorf("%w desde v3.1.0", blueprints.ErrSinCambios))
	if codigo != 0 || !strings.Contains(dice, "Ya publicado") || !strings.Contains(dice, "v3.1.0") {
		t.Fatalf("ya publicado: %d %q", codigo, dice)
	}
	if _, codigo := salidaDeRelease(errors.New("sin red")); codigo != 1 {
		t.Fatalf("otro error sale con 1: %d", codigo)
	}
}
