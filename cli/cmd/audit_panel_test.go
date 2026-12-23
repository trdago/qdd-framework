package cmd

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/audit"
)

// Rule: Prohibido usar 'else'
// Pedido de la persona por otra consola (2026-12-08, panel angosto): el resultado de «Auditar» mostraba
// la cola de qdd audit (lo no revisado y el puntaje) y se leyó como que la auditoría «no funciona». El panel muestra las
// últimas 4 líneas: el resumen son siempre esas 4, cortas, con el veredicto primero y los ids enteros.

func coberturaDePrueba() audit.Cobertura {
	return audit.Cobertura{Aplicables: 28, Evaluados: 20, Parciales: 7, NoEvaluados: 1, Desactivados: 3}
}

// contrato: gate-pruebas#7db49db6
func TestResumenParaPanel_AprobadaConRecomendaciones(t *testing.T) {
	r := audit.Resultado{Cobertura: coberturaDePrueba(), Violaciones: []audit.Violation{
		{RuleID: "HEART-04-INVARIANTE-SIN-PRUEBA", Recomendacion: true},
		{RuleID: "HEART-04-INVARIANTE-SIN-PRUEBA", Recomendacion: true},
		{RuleID: "BP-06-BEHIND", Recomendacion: true},
		{RuleID: "DEV-01-DOCKER", Recomendacion: true},
	}}
	got := resumenParaPanel(r)
	want := []string{
		"✓ Auditoría aprobada · " + puntaje(r),
		"nada bloquea el gate",
		"4 recomendaciones: HEART-04 ×2, BP-06, DEV-01",
		"8 de 28 principios sin evaluar del todo, 3 apagados · detalle: qdd audit",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// contrato: gate-pruebas#7db49db6
func TestResumenParaPanel_NoPasaDiceQueBloqueaSinCortarIds(t *testing.T) {
	r := audit.Resultado{Cobertura: audit.Cobertura{Aplicables: 28, Evaluados: 28}, Violaciones: []audit.Violation{
		{RuleID: "ARQ-01-DEPENDENCIA-HACIA-AFUERA"}, {RuleID: "DATA-01-SIN-PRUEBA"}, {RuleID: "CERT-020-ZERO-PANIC"},
		{RuleID: "OWASP-03"}, {RuleID: "ZERO-ELSE"},
	}}
	got := resumenParaPanel(r)
	if len(got) != 4 || !strings.HasPrefix(got[0], "✗ No pasa: 5 bloquean") {
		t.Fatalf("el veredicto va primero: %q", got)
	}
	if got[1] != "bloquean: ARQ-01, DATA-01, CERT-020 y 2 más" || got[2] != "sin recomendaciones" || got[3] != "los 28 principios evaluados" {
		t.Fatalf("ids enteros y cortos, y las 4 líneas siempre: %q", got)
	}
	for _, l := range got {
		if n := len([]rune(l)); n > 72 {
			t.Errorf("línea de %d caracteres, el panel angosto la corta: %q", n, l)
		}
	}
}

func TestResumenParaPanel_UnoEnSingular(t *testing.T) {
	r := audit.Resultado{Cobertura: coberturaDePrueba(), Violaciones: []audit.Violation{
		{RuleID: "ARQ-01-DEPENDENCIA-HACIA-AFUERA"}, {RuleID: "HEART-04-INVARIANTE-SIN-PRUEBA", Recomendacion: true},
	}}
	got := resumenParaPanel(r)
	if !strings.HasPrefix(got[0], "✗ No pasa: 1 bloquea ·") || got[2] != "1 recomendación: HEART-04" {
		t.Fatalf("uno va en singular: %q", got)
	}
}
