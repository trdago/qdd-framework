package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// Reportes del audit de un proyecto real con la rc.18 y adopción gradual (2026-12-08).

// contrato: reglas-ia#631a8eb4
// FND-388: SOC2-AI-03 saltaba con la palabra PASSWORD en el nombre aunque el valor fuera un texto con espacios.
func TestSecretos_UnaEtiquetaNoEsUnSecretoYUnaClaveSi_FND388(t *testing.T) {
	limpias := []string{
		`  UPDATE_PASSWORD: 'Contraseña actualizada',`,
		`  RESET_PASSWORD_LABEL: "Restablecer contraseña"`,
		`const PASSWORD_ENV = "DB_PASSWORD"`,
		`password = os.environ["DB_PASSWORD"]`,
		`secret: "",`,
	}
	for _, l := range limpias {
		if pareceSecreto(l) {
			t.Errorf("no es un secreto: %s", l)
		}
	}
	secretos := []string{
		`const openai_api_key = "sk-12345678901234567890"`,
		`apiKey := "AIzaSyD4f8e9c2b1a0Z9Y8X7W6V5U4T3S2R1Q0P"`,
		`password = "Xk9mQ2vLp8w"`,
		`  "token": "ghp_abcdefghijklmnopqrstuvwxyz0123",`,
		`aws = "AKIAIOSFODNN7EXAMPLE"`,
	}
	for _, l := range secretos {
		if !pareceSecreto(l) {
			t.Errorf("es un secreto: %s", l)
		}
	}
}

// contrato: gate-pruebas#c30cc58a
// FND-389: «qdd:ignore <REGLA>» al final de la misma línea no se respetaba, ni con # (Python, YAML, shell) ni en la
// línea 1.
func TestIgnorar_EnLaMismaLineaConCualquierComentarioYEnLaPrimera_FND389(t *testing.T) {
	dir := t.TempDir()
	casos := map[string]int{
		"misma.js":   2,
		"misma.py":   2,
		"antes.py":   3,
		"primera.go": 1,
	}
	contenido := map[string]string{
		"misma.js":   "const a = 1\nconst k = 'x' // qdd:ignore SOC2-AI-03-LEAKED-SECRETS-IN-PROMPTS\n",
		"misma.py":   "a = 1\nk = 'x'  # qdd:ignore SOC2-AI-03-LEAKED-SECRETS-IN-PROMPTS\n",
		"antes.py":   "a = 1\n# qdd:ignore SOC2-AI-03-LEAKED-SECRETS-IN-PROMPTS\nk = 'x'\n",
		"primera.go": "var k = \"x\" // qdd:ignore SOC2-AI-03-LEAKED-SECRETS-IN-PROMPTS\n",
	}
	var vs []Violation
	for nombre, linea := range casos {
		os.WriteFile(filepath.Join(dir, nombre), []byte(contenido[nombre]), 0o644)
		vs = append(vs, Violation{RuleID: "SOC2-AI-03-LEAKED-SECRETS-IN-PROMPTS", File: filepath.Join(dir, nombre), Line: linea})
	}
	vs = append(vs, Violation{RuleID: "OTRA-REGLA", File: filepath.Join(dir, "misma.js"), Line: 2})
	quedan := FilterIgnoredViolations(vs)
	if len(quedan) != 1 || quedan[0].RuleID != "OTRA-REGLA" {
		t.Fatalf("se ignora solo la regla nombrada, en la misma línea o hasta 5 antes: %+v", quedan)
	}
}

// contrato: gate-pruebas#c30cc58a
// FND-390: con el gate aprobado y 51 recomendaciones el puntaje llegaba a 0/100.
func TestPuntaje_LasRecomendacionesNoHundenUnGateAprobado_FND390(t *testing.T) {
	var recomendaciones []Violation
	for i := 0; i < 51; i++ {
		recomendaciones = append(recomendaciones, Violation{RuleID: "HEART-02-STALE-RECORD", Recomendacion: true})
	}
	if s := Score(recomendaciones); s != 100-topeDeRecomendaciones {
		t.Fatalf("las recomendaciones restan como mucho %d: %d", topeDeRecomendaciones, s)
	}
	if s := Score(recomendaciones[:3]); s != 94 {
		t.Fatalf("cada recomendación sigue restando 2: %d", s)
	}
	if s := Score(append([]Violation{{RuleID: "X"}}, recomendaciones[:3]...)); s != 84 {
		t.Fatalf("lo que bloquea resta 10: %d", s)
	}
}

// FND-391: «PRUEBAS PENDIENTES» no decía qué regla bloqueaba.
func TestPruebasPendientes_NombraLasReglasQueBloquean_FND391(t *testing.T) {
	reglas := []Violation{
		{RuleID: "SOC2-AI-03-LEAKED-SECRETS-IN-PROMPTS", File: "a.js", Line: 3},
		{RuleID: "HEART-04-INVARIANTE-SIN-PRUEBA", Recomendacion: true},
	}
	aviso := avisoDePruebasPendientes(Bloqueantes(reglas))
	if !strings.Contains(aviso, "SOC2-AI-03-LEAKED-SECRETS-IN-PROMPTS (a.js:3)") || strings.Contains(aviso, "HEART-04") {
		t.Fatalf("el aviso nombra la regla que bloquea y dónde: %s", aviso)
	}
}

// contrato: reglas-ia#631a8eb4
// FND-393: SOC2-AI-03 marcaba el token falso de una prueba Vitest (*.spec.js); solo saltaba las pruebas de Go (_test).
func TestSecretos_LasPruebasDeCualquierLenguajeNoSeRevisan_FND393(t *testing.T) {
	dir := t.TempDir()
	linea := "const datos = { token: 'doc-2026abcd1234' }\n"
	for _, ruta := range []string{"src/portal.js", "src/views/Portal.spec.js", "src/portal.test.ts", "tests/test_portal.py", "pkg/portal_test.go"} {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, ruta)), 0o755)
		os.WriteFile(filepath.Join(dir, ruta), []byte(linea), 0o644)
	}
	var vs []Violation
	checkSOC2ProcessingIntegrity(dir, &vs)
	var marcadas []string
	for _, v := range vs {
		marcadas = append(marcadas, v.File)
	}
	if len(marcadas) != 1 || marcadas[0] != filepath.Join("src", "portal.js") {
		t.Fatalf("solo el código fuera de las pruebas: %v", marcadas)
	}
}

// FND-394: un qdd:ignore de otra regla junto a la línea no la cubre, y el mensaje no lo decía: parecía que el ignore no
// funcionaba.
func TestIgnorar_AvisaCuandoElIgnoreCercanoEsDeOtraRegla_FND394(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "main.go")
	os.WriteFile(ruta, []byte("package main\n// qdd:ignore OWASP-A02-CRYPTOGRAPHY\nvar token = \"tenderbot-2026\"\n"), 0o644)
	quedan := FilterIgnoredViolations([]Violation{{RuleID: "SOC2-AI-03-LEAKED-SECRETS-IN-PROMPTS", Description: "Secreto.", File: ruta, Line: 3}})
	if len(quedan) != 1 {
		t.Fatalf("el ignore de otra regla no la quita: %+v", quedan)
	}
	if !strings.Contains(quedan[0].Description, "qdd:ignore OWASP-A02-CRYPTOGRAPHY") || !strings.Contains(quedan[0].Description, "no cubre") {
		t.Fatalf("el mensaje debe nombrar el ignore cercano y decir que no cubre esta regla: %q", quedan[0].Description)
	}
	sola := FilterIgnoredViolations([]Violation{{RuleID: "X", Description: "Algo.", File: ruta, Line: 1}})
	if sola[0].Description != "Algo." {
		t.Fatalf("sin ignore cercano el mensaje no cambia: %q", sola[0].Description)
	}
}

// MEJ-140: en un proyecto Flutter casi todo el código es Dart, y la carcasa nativa es Kotlin. Las reglas de IA leen
// línea por línea, así que sirven igual en esos lenguajes; antes no los leían y el informe decía «sin detector para dart».
func TestReglasDeIA_LeenDartYKotlin_MEJ140(t *testing.T) {
	dir := t.TempDir()
	for ruta, linea := range map[string]string{
		"lib/api.dart": "const apiKey = 'sk-12345678901234567890abcd';\n",
		"android/app/src/main/kotlin/MainActivity.kt": "val token = \"ghp_abcdefghijklmnopqrstuvwxyz0123\"\n",
	} {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, ruta)), 0o755)
		os.WriteFile(filepath.Join(dir, ruta), []byte(linea), 0o644)
	}
	var vs []Violation
	checkSOC2ProcessingIntegrity(dir, &vs)
	if len(vs) != 2 {
		t.Fatalf("el secreto en Dart y en Kotlin se ve: %+v", vs)
	}
	for _, p := range []string{"P-NO-PROMPT-INJECTION", "P-AI-OUTPUT-VALIDATED", "P-NO-SECRETS-IN-PROMPTS"} {
		if !strings.Contains(strings.Join(detectores[p].stacks, ","), "dart") {
			t.Errorf("%s declara que lee Dart: %v", p, detectores[p].stacks)
		}
	}
}
