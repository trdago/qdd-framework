package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// FND-040: un proyecto nuevo y sano fallaba su primera auditoría por reglas de
// madurez (E2E, ADR, Conventional Commits). En adopción gradual son
// recomendaciones: se informan, bajan poco el puntaje y no bloquean.
// contrato: gate-pruebas#69c2c96e
func TestMarcarRecomendaciones_Gradual(t *testing.T) {
	v := []Violation{
		{RuleID: "QA-02-E2E-TESTS"},
		{RuleID: "TRC-01-CONVENTIONAL-COMMITS"},
		{RuleID: "CERT-030-MANDATORY-ADR"},
		{RuleID: "12F-01-CODEBASE"},
		{RuleID: "QA-01-ALL-TESTS-PASS"},
		{RuleID: "QA-00-NO-TEST-COMMAND"},
		{RuleID: "OWASP-01"},
	}
	marcarRecomendaciones(QDDPolicies{Adopcion: AdopcionGradual}, nil, v)

	for _, x := range v[:4] {
		if !x.Recomendacion {
			t.Errorf("%s debería ser recomendación en adopción gradual", x.RuleID)
		}
	}
	for _, x := range v[4:] {
		if x.Recomendacion {
			t.Errorf("%s es un problema real: nunca debe dejar de bloquear", x.RuleID)
		}
	}
	if got := len(Bloqueantes(v)); got != 3 {
		t.Errorf("Bloqueantes = %d, want 3", got)
	}
}

// Los proyectos existentes no declaran adopción: siguen en modo estricto.
func TestMarcarRecomendaciones_EstrictoPorDefecto(t *testing.T) {
	v := []Violation{{RuleID: "QA-02-E2E-TESTS"}}
	marcarRecomendaciones(DefaultPolicies(), nil, v)
	if v[0].Recomendacion {
		t.Error("sin 'adopcion: gradual' todas las reglas bloquean")
	}
	if len(Bloqueantes(v)) != 1 {
		t.Error("la violación debe bloquear en modo estricto")
	}
}

func TestLoadPolicies_LeeAdopcion(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".qdd"), 0755)
	os.WriteFile(filepath.Join(dir, ".qdd", "policies.yaml"), []byte("owasp: true\nadopcion: gradual\n"), 0644)
	if p := LoadPolicies(dir); p.Adopcion != AdopcionGradual {
		t.Errorf("Adopcion = %q, want gradual", p.Adopcion)
	}
}

// FND-041: cada comando calculaba un puntaje distinto (0, 94 o 100) para el
// mismo proyecto. Score es la única fórmula.
func TestScore(t *testing.T) {
	casos := []struct {
		nombre string
		v      []Violation
		want   int
	}{
		{"limpio", nil, 100},
		{"solo recomendaciones", []Violation{{Recomendacion: true}, {Recomendacion: true}, {Recomendacion: true}}, 94},
		{"una bloqueante", []Violation{{}}, 90},
		{"mixto", []Violation{{}, {Recomendacion: true}}, 88},
		{"piso en cero", make([]Violation, 20), 0},
	}
	for _, c := range casos {
		if got := Score(c.v); got != c.want {
			t.Errorf("%s: Score = %d, want %d", c.nombre, got, c.want)
		}
	}
}

// FND-057: el dashboard y el MCP usaban escalas distintas para el mismo
// puntaje (un 92 era World-Class en uno y B en el otro). Grado es la única.
func TestGrado(t *testing.T) {
	cases := []struct {
		score int
		want  string
	}{
		{100, "World-Class"}, {90, "World-Class"}, {89, "A"}, {80, "A"},
		{79, "B"}, {70, "B"}, {69, "C"}, {50, "C"}, {49, "D (CRITICAL)"}, {0, "D (CRITICAL)"},
	}
	for _, c := range cases {
		if got := Grado(c.score); got != c.want {
			t.Errorf("Grado(%d) = %q; want %q", c.score, got, c.want)
		}
	}
}

// FND-101: en adopción gradual, marcarRecomendaciones pisaba la marca que la
// regla misma ya había puesto, y una recomendación como QA-03-SIN-MEDIR (falta
// el programa para medir una suite) pasaba a bloquear el gate.
// contrato: gate-pruebas#9bdb6c50
func TestMarcarRecomendaciones_GradualNoVuelveBloqueanteLoQueYaEraRecomendacion(t *testing.T) {
	v := []Violation{{RuleID: "QA-03-SIN-MEDIR", Recomendacion: true}}
	marcarRecomendaciones(QDDPolicies{Adopcion: AdopcionGradual}, nil, v)
	if !v[0].Recomendacion || len(Bloqueantes(v)) != 0 {
		t.Fatal("lo que la regla marca como recomendación sigue siéndolo en adopción gradual")
	}
}

// FND-386: las reglas encendidas por omisión el 2026-12-08 (module_heart, arquitectura_limpia, contratos_de_datos)
// bloqueaban también en adopción gradual, y al actualizar habrían frenado 12 proyectos gradual de la persona. En
// gradual, lo que trae una política que el proyecto no nombra se recomienda; si la nombra en true, exige. Lo que es un
// problema del código (DATA-01 sin prueba, DATA-02, ARQ-01, ARQ-02) bloquea igual.
// contrato: gate-pruebas#6664d517
func TestMarcarRecomendaciones_GradualRecomiendaLoQueSeEncendioSinNombrar_FND386(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".qdd"), 0o755)
	reglas := []string{"HEART-02-STALE-RECORD", "HEART-03-ZONE-WITHOUT-RECORD", "ARQ-03-MODULO-SIN-CAPAS", "DATA-03-CONTRATO-SIN-ANOTAR",
		"DATA-01-SIN-PRUEBA", "DATA-02-CONTRATO-CAMBIADO", "ARQ-01-DEPENDENCIA-HACIA-AFUERA", "ARQ-02-DOMINIO-CON-INFRAESTRUCTURA"}
	bloquean := func(politicas string) []string {
		os.WriteFile(filepath.Join(dir, ".qdd", "policies.yaml"), []byte(politicas), 0o644)
		var v []Violation
		for _, r := range reglas {
			v = append(v, Violation{RuleID: r})
		}
		marcarRecomendaciones(LoadPolicies(dir), ClavesNombradas(dir), v)
		var out []string
		for _, b := range Bloqueantes(v) {
			out = append(out, b.RuleID)
		}
		return out
	}
	problemas := "DATA-01-SIN-PRUEBA,DATA-02-CONTRATO-CAMBIADO,ARQ-01-DEPENDENCIA-HACIA-AFUERA,ARQ-02-DOMINIO-CON-INFRAESTRUCTURA"
	if got := strings.Join(bloquean("adopcion: gradual\n"), ","); got != problemas {
		t.Fatalf("gradual sin nombrarlas: solo bloquean los problemas del código, got %s", got)
	}
	if got := len(bloquean("adopcion: gradual\nmodule_heart: true\narquitectura_limpia: true\ncontratos_de_datos: true\n")); got != len(reglas) {
		t.Fatalf("nombradas en true, exigen también en gradual: bloquean %d de %d", got, len(reglas))
	}
	if got := len(bloquean("owasp: true\n")); got != len(reglas) {
		t.Fatalf("en adopción estricta todo bloquea: %d de %d", got, len(reglas))
	}
}
