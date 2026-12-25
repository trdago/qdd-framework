package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadPolicies(t *testing.T) {
	tempDir := t.TempDir()

	// 1. No existe el archivo -> Default
	p1 := LoadPolicies(tempDir)
	if !p1.ZeroElse {
		t.Errorf("Expected ZeroElse true as default, got false")
	}

	// 2. Archivo corrupto (yaml inválido) -> Default
	os.MkdirAll(filepath.Join(tempDir, ".qdd"), 0755)
	os.WriteFile(filepath.Join(tempDir, ".qdd", "policies.yaml"), []byte("invalid:\n  yaml: :"), 0644)

	p2 := LoadPolicies(tempDir)
	if !p2.ZeroElse {
		t.Errorf("Expected ZeroElse true as default on corrupt yaml")
	}

	// 3. Archivo válido
	validYaml := `
zero_else: false
owasp: false
`
	os.WriteFile(filepath.Join(tempDir, ".qdd", "policies.yaml"), []byte(validYaml), 0644)
	p3 := LoadPolicies(tempDir)
	if p3.ZeroElse {
		t.Errorf("Expected ZeroElse false from yaml")
	}
}

func TestSavePolicies(t *testing.T) {
	tempDir := t.TempDir()

	p := DefaultPolicies()
	p.ZeroElse = false

	err := SavePolicies(tempDir, p)
	if err != nil {
		t.Errorf("Error saving policies: %v", err)
	}

	// Read back
	p2 := LoadPolicies(tempDir)
	if p2.ZeroElse {
		t.Errorf("Expected ZeroElse false after save/load")
	}
}

// La persona, 2026-12-08: «los elementos técnicos que nosotros en QDD definimos como parte de la calidad pueden ser
// opcionales, pero por defecto tienen que venir activados». Una política de calidad que policies.yaml no nombra queda
// encendida; se apaga con false. Permitir ejecutar comandos no es calidad: sin nombrarla, sigue apagada.
// contrato: cobertura-auditoria#a4b8d4e4
func TestLoadPolicies_LaCalidadQueNoSeNombraQuedaEncendida(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".qdd"), 0o755)
	os.WriteFile(filepath.Join(root, ".qdd", "policies.yaml"), []byte("owasp: false\n"), 0o644)
	p := LoadPolicies(root)
	if p.OWASP {
		t.Fatal("owasp: false la apaga")
	}
	encendidas := map[string]bool{"clean_code": p.CleanCode, "zero_else": p.ZeroElse, "beyond_limits": p.BeyondLimits, "traceability": p.Traceability,
		"enterprise": p.Enterprise, "ai_governance": p.AIGovernance, "data_uniqueness": p.DataUniqueness}
	for clave, on := range encendidas {
		if !on {
			t.Errorf("%s no se nombra y tiene que quedar encendida", clave)
		}
	}
	if p.AllowExecution {
		t.Error("allow_execution es un permiso, no calidad: sin nombrarla queda apagada")
	}
	sin := CalidadSinNombrar(root)
	if !p.ModuleHeart {
		t.Error("module_heart se enciende en el segundo paso, con las fichas de QDD al día (la persona eligió dos pasos, 2026-12-08)")
	}
	if !p.ArquitecturaLimpiaEnabled() {
		t.Error("arquitectura_limpia (RFC 0033) no se nombra y tiene que quedar encendida")
	}
	if !p.MejoraMedidaEnabled() {
		t.Error("mejora_medida (RFC 0034) no se nombra y tiene que quedar encendida")
	}
	if !p.PromesasAprobadasEnabled() {
		t.Error("promesas_aprobadas (HEART-07) no se nombra y tiene que quedar encendida")
	}
	if len(sin) != 11 || sin[0] != "ai_governance" || sin[1] != "arquitectura_limpia" || sin[6] != "mejora_medida" || sin[7] != "module_heart" || sin[8] != "promesas_aprobadas" {
		t.Fatalf("doctor dice qué se enciende sin estar escrito, en orden: %v", sin)
	}
}

// contrato: cobertura-auditoria#b4fcb4ff
// contrato: cobertura-auditoria#c5a0895f
func TestEscribirCalidadSinNombrar_AgregaLoQueFaltaUnaSolaVez(t *testing.T) {
	root := t.TempDir()
	ruta := filepath.Join(root, ".qdd", "policies.yaml")
	os.MkdirAll(filepath.Dir(ruta), 0o755)
	os.WriteFile(ruta, []byte("# de la persona\nowasp: false\nclave_futura: algo\n"), 0o644)
	for range 2 {
		if err := EscribirCalidadSinNombrar(root); err != nil {
			t.Fatal(err)
		}
	}
	datos, _ := os.ReadFile(ruta)
	texto := string(datos)
	for _, want := range []string{"# de la persona", "owasp: false", "clave_futura: algo", "zero_else: true"} {
		if !strings.Contains(texto, want) {
			t.Errorf("falta %q:\n%s", want, texto)
		}
	}
	for _, k := range append(politicasDeCalidad, "clave_futura") {
		if n := strings.Count("\n"+texto, "\n"+k+":"); n != 1 {
			t.Errorf("%s aparece %d veces:\n%s", k, n, texto)
		}
	}
	if len(CalidadSinNombrar(root)) != 0 {
		t.Fatal("después de escribirlas, ninguna queda sin nombrar")
	}
}

// FND-405: module_heart era un bool con omitempty: guardar las políticas (init, el dashboard, las puertas) escribía
// module_heart: true aunque no se nombrara, y un module_heart: false escrito se perdía al guardar.
func TestPolicies_ModuleHeartSinNombrarNoSeEscribeYElFalseSeConserva_FND405(t *testing.T) {
	root := t.TempDir()
	if err := SavePolicies(root, DefaultPolicies()); err != nil {
		t.Fatal(err)
	}
	datos, _ := os.ReadFile(filepath.Join(root, ".qdd", "policies.yaml"))
	if strings.Contains(string(datos), "module_heart") {
		t.Fatalf("las políticas por omisión no nombran module_heart:\n%s", datos)
	}
	if !LoadPolicies(root).ModuleHeartEnabled() {
		t.Fatal("sin nombrar, module_heart queda encendida")
	}
	os.WriteFile(filepath.Join(root, ".qdd", "policies.yaml"), []byte("module_heart: false\n"), 0o644)
	if err := SavePolicies(root, LoadPolicies(root)); err != nil {
		t.Fatal(err)
	}
	if LoadPolicies(root).ModuleHeartEnabled() {
		t.Fatal("module_heart: false escrito se conserva al guardar las políticas")
	}
}
