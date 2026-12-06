package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/baul"
)

// Rule: Prohibido usar 'else'
// Auto-baúl: qdd baul importar muestra el plan (nombres y direcciones, nunca valores) y escribe solo con el sí de la
// persona en su terminal. Sin terminal (una IA, un pedido) muestra el plan y dice dónde correrlo.

const valorImportado = "ghp_VALOR-IMPORTADO-1234567890"

// contrato: baul#d66e3930
// contrato: baul#46369f54
func TestBaulImportar_SinTerminalSoloMuestraElPlan(t *testing.T) {
	baulDePrueba(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("GITHUB_TOKEN="+valorImportado+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var salida bytes.Buffer
	if err := importarEnBaul(&salida, root, nil, baul.EnLlavero, nil); err != nil {
		t.Fatal(err)
	}
	texto := salida.String()
	if strings.Contains(texto, valorImportado) || !strings.Contains(texto, "GITHUB_TOKEN") || !strings.Contains(texto, "tu terminal") {
		t.Fatalf("muestra la variable y dónde correrlo, nunca el valor: %q", texto)
	}
	if indice, _ := baul.Indice(); len(indice) != 0 {
		t.Fatalf("sin terminal no escribe: %+v", indice)
	}
	if err := importarEnBaul(&salida, root, nil, baul.EnLlavero, func(string) bool { return false }); err != nil {
		t.Fatal(err)
	}
	if indice, _ := baul.Indice(); len(indice) != 0 {
		t.Fatal("si la persona dice que no, no escribe")
	}
	salida.Reset()
	if err := importarEnBaul(&salida, root, nil, baul.EnLlavero, func(string) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if indice, _ := baul.Indice(); len(indice) != 1 || indice[0].Variable != "GITHUB_TOKEN" {
		t.Fatalf("con su sí, la variable queda en el baúl: %+v", indice)
	}
	if strings.Contains(salida.String(), valorImportado) || !strings.Contains(salida.String(), "quedó igual") {
		t.Fatalf("dice que el .env quedó igual y nunca muestra el valor: %q", salida.String())
	}
}
