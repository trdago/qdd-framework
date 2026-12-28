package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/audit"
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

// FND-405: qdd init deja los proyectos nuevos en adopción gradual, donde HEART-03 (zona sin ficha), ARQ-03 y MED-01/02
// solo se recomiendan mientras policies.yaml no nombra su política (FND-386). init escribía module_heart: true y su
// doctor --fix escribía arquitectura_limpia y mejora_medida: nombradas, exigían, y la primera auditoría de un proyecto
// Go recién iniciado se frenaba por «zona sin ficha».
// contrato: cobertura-auditoria#7b1eda86
func TestInit_ProyectoNuevoNoEscribeLoQueEnGradualSoloRecomienda_FND405(t *testing.T) {
	root := t.TempDir()
	ensureAdopcion(root, true)
	repairPoliticas(root, buildPoliticasChecks(root))
	datos, err := os.ReadFile(filepath.Join(root, ".qdd", "policies.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, clave := range []string{"module_heart", "arquitectura_limpia", "mejora_medida", "contratos_de_datos"} {
		if strings.Contains(string(datos), clave+":") {
			t.Errorf("en adopción gradual %s no se escribe: nombrada, sus reglas exigen desde la primera auditoría:\n%s", clave, datos)
		}
	}
	for _, want := range []string{"adopcion: gradual", "zero_else: true", "promesas_aprobadas: true"} {
		if !strings.Contains(string(datos), want) {
			t.Errorf("falta %q:\n%s", want, datos)
		}
	}
	if g := buildPoliticasChecks(root); len(g.Items) != 0 {
		t.Fatalf("tras --fix, doctor queda limpio: %+v", g.Items)
	}
	if !audit.LoadPolicies(root).ModuleHeartEnabled() {
		t.Fatal("module_heart sin nombrar sigue encendida (recomienda en gradual)")
	}
}
