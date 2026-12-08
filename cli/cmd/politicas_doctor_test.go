package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// La persona, 2026-12-08: lo que QDD define como calidad viene encendido aunque policies.yaml no lo nombre. POL-01 lo
// avisa con cómo apagarlo, y --fix lo escribe encendido sin tocar lo demás del archivo.
// contrato: cobertura-auditoria#a4b8d4e4
func TestDoctorPoliticas_AvisaLoQueSeEnciendeYFixLoEscribe(t *testing.T) {
	root := t.TempDir()
	ruta := filepath.Join(root, ".qdd", "policies.yaml")
	os.MkdirAll(filepath.Dir(ruta), 0o755)
	os.WriteFile(ruta, []byte("owasp: false\nclave_futura: algo\n"), 0o644)
	g := buildPoliticasChecks(root)
	if len(g.Items) != 1 || g.Items[0].Success || !strings.Contains(g.Items[0].Error, "zero_else") || !strings.Contains(g.Items[0].Error, "false") {
		t.Fatalf("POL-01 nombra lo que se enciende y cómo apagarlo: %+v", g.Items)
	}
	repairPoliticas(root, g)
	datos, _ := os.ReadFile(ruta)
	for _, want := range []string{"owasp: false", "clave_futura: algo", "zero_else: true", "clean_code: true"} {
		if !strings.Contains(string(datos), want) {
			t.Errorf("después de --fix falta %q:\n%s", want, datos)
		}
	}
	if g := buildPoliticasChecks(root); len(g.Items) != 0 {
		t.Fatalf("todo escrito, nada que avisar: %+v", g.Items)
	}
}

func TestDoctorPoliticas_SinArchivoNoAvisa(t *testing.T) {
	if g := buildPoliticasChecks(t.TempDir()); len(g.Items) != 0 {
		t.Fatalf("sin policies.yaml todo está encendido: %+v", g.Items)
	}
}
