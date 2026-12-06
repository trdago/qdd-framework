package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/qdd-framework/qdd/pkg/consola"
)

// Rule: Prohibido usar 'else'
// FND-355 (2026-12-05): la regla de los motivos en palabras entró sin revisar los scripts del propio repo, y la
// certificación desde cero (e2e/limpio) quedó roja en toda la cadena: pedía con el motivo «Probar el ambiente», de dos
// palabras simples. Con un check rojo, mergear-pr no integra nada.

// reMotivoEnScript: un «qdd consola pedir -m '<motivo>'» escrito en un script.
var reMotivoEnScript = regexp.MustCompile(`consola pedir[^'"\n]*-m '([^']*)'`)

func TestMotivo_LosScriptsDelRepoPidenConMotivosQueSeEntienden_FND355(t *testing.T) {
	scripts, err := filepath.Glob(filepath.Join("..", "..", "e2e", "*", "*.sh"))
	if err != nil || len(scripts) == 0 {
		t.Fatalf("no encontré los scripts de e2e: %v", err)
	}
	vistos := 0
	for _, s := range scripts {
		datos, err := os.ReadFile(s)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range reMotivoEnScript.FindAllStringSubmatch(string(datos), -1) {
			vistos++
			if dice := consola.MotivoSinPalabras(m[1]); dice != "" {
				t.Errorf("%s: %s", s, dice)
			}
		}
	}
	if vistos == 0 {
		t.Fatal("ningún script pide un pedido: la prueba no revisa nada")
	}
}
