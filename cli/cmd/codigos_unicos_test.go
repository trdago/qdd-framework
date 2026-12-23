package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/audit"
)

// Rule: Prohibido usar 'else'
// FND-397: las reglas de la mejora medida (RFC 0034) salieron como MEJ-01 y MEJ-02, códigos que qdd doctor ya usaba
// para la cola de mejoras. Un código tiene que decir solo una cosa: ninguna regla del audit empieza con la familia de
// un código de qdd doctor (la tabla «Códigos | De qué» de docs/command-reference.md).

var familiaDeCodigoDoctor = regexp.MustCompile("`([A-Z]+)-[A-Z]?[0-9]+`")

func TestPrincipios_NingunaReglaUsaUnCodigoDeDoctor_FND397(t *testing.T) {
	datos, err := os.ReadFile(filepath.Join("..", "..", "docs", "command-reference.md"))
	if err != nil {
		t.Skip("sin docs/command-reference.md")
	}
	tabla := strings.SplitN(string(datos), "| Códigos | De qué |", 2)
	if len(tabla) != 2 {
		t.Fatal("docs/command-reference.md perdió la tabla de códigos de qdd doctor")
	}
	familias := map[string]bool{}
	for _, l := range strings.Split(strings.TrimLeft(tabla[1], "\n"), "\n") {
		if !strings.HasPrefix(l, "|") {
			break
		}
		for _, m := range familiaDeCodigoDoctor.FindAllStringSubmatch(l, -1) {
			familias[m[1]] = true
		}
	}
	if !familias["MEJ"] || !familias["REM"] {
		t.Fatalf("no se leyeron las familias de doctor: %v", familias)
	}
	for _, p := range audit.Principios() {
		for _, r := range p.Reglas {
			if familias[strings.SplitN(r, "-", 2)[0]] {
				t.Errorf("la regla %s (principio %s) usa la familia de un código de qdd doctor", r, p.ID)
			}
		}
	}
}
