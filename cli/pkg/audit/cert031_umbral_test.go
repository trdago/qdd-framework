package audit

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'

// CERT-031 con umbral 10 (la persona, 2026-12-04, auditoría de las consolas): con 5, cada guarda suma 1 y una función
// con cinco cláusulas de guarda (el estilo de salidas tempranas que pide QDD) bloqueaba el gate. 10 es el límite clásico de McCabe.
// contrato: reglas-enterprise#2b603743
func TestCert031_ToleraHastaDiezYBloqueaDesdeOnce(t *testing.T) {
	for _, caso := range []struct {
		guardas int
		bloquea bool
	}{{5, false}, {9, false}, {10, true}} {
		var cuerpo strings.Builder
		for i := 0; i < caso.guardas; i++ {
			fmt.Fprintf(&cuerpo, "\tif x == %d {\n\t\treturn %d\n\t}\n", i, i)
		}
		src := "package p\n\nfunc f(x int) int {\n" + cuerpo.String() + "\treturn -1\n}\n"
		fset := token.NewFileSet()
		node, err := parser.ParseFile(fset, "p.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		var vs []Violation
		checkCyclomaticComplexity("p.go", node, fset, &vs)
		if (len(vs) > 0) != caso.bloquea {
			t.Errorf("%d guardas (complejidad %d): bloquea=%v, quiere %v: %v", caso.guardas, caso.guardas+1, len(vs) > 0, caso.bloquea, vs)
		}
	}
}
