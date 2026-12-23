package audit

import (
	"os"
	"path/filepath"
	"testing"
)

// Rule: Prohibido usar 'else'
// La persona, 2026-12-08: «el tener contrato para los datos debería ser como el else, que viene activado por defecto».
// contratos_de_datos está encendida aunque policies.yaml no la nombre (como deploy_gate) y se apaga con false.

// contrato: fichas#e49b250f
func TestPolitica_ContratosDeDatosVieneEncendida(t *testing.T) {
	root := t.TempDir()
	if !LoadPolicies(root).ContratosDeDatosEnabled() {
		t.Fatal("sin policies.yaml, encendida")
	}
	os.MkdirAll(filepath.Join(root, ".qdd"), 0o755)
	os.WriteFile(filepath.Join(root, ".qdd", "policies.yaml"), []byte("clean_code: true\n"), 0o644)
	if !LoadPolicies(root).ContratosDeDatosEnabled() {
		t.Fatal("un policies.yaml que no la nombra la deja encendida")
	}
	os.WriteFile(filepath.Join(root, ".qdd", "policies.yaml"), []byte("contratos_de_datos: false\n"), 0o644)
	if LoadPolicies(root).ContratosDeDatosEnabled() {
		t.Fatal("contratos_de_datos: false la apaga")
	}
}

// contrato: fichas#e49b250f
func TestPolitica_EncendidaElContratoSinAnotarBloquea(t *testing.T) {
	vs := []Violation{
		{RuleID: "DATA-03-CONTRATO-SIN-ANOTAR", Recomendacion: true, Description: "«exportar_csv» (cobros) toca datos"},
		{RuleID: "HEART-06-PRUEBA-ESPERA-OTRA-COSA", Recomendacion: true},
	}
	exigidas := exigirContratos(vs, true)
	if exigidas[0].Recomendacion || !exigidas[1].Recomendacion || !vs[0].Recomendacion {
		t.Fatalf("encendida, solo DATA-03 pasa a bloquear (sin tocar la lista original): %+v", exigidas)
	}
	if apagada := exigirContratos(vs, false); !apagada[0].Recomendacion {
		t.Fatalf("apagada, DATA-03 sigue como recomendación: %+v", apagada)
	}
}
