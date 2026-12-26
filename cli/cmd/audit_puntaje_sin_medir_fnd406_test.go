package cmd

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/audit"
)

// FND-406 (2026-12-20): qdd audit se detiene cuando una regla ya bloquea y no corre las pruebas; mostraba igual un
// puntaje calculado sin sus fallos (84) y el dashboard, que mide completo, otro (74). Un puntaje sin las pruebas no
// está medido: se dice «sin medir» y cómo medirlo, nunca un número.
func TestFormatAuditResult_SinLasPruebasElPuntajeNoEstaMedido_FND406(t *testing.T) {
	detenido := audit.Resultado{Violaciones: []audit.Violation{
		{RuleID: "HEART-02-STALE-RECORD", Category: "MODULE-HEART", Description: "ficha vieja"},
		{RuleID: audit.ReglaPruebasPendientes, Category: "COVERAGE", Description: "no se corrieron las pruebas", Recomendacion: true},
	}}
	out := formatAuditResult(detenido)
	if !strings.Contains(out, "Puntaje QDD: sin medir") || !strings.Contains(out, "qdd audit --completo") {
		t.Fatalf("detenido antes de las pruebas no hay puntaje medido:\n%s", out)
	}
	if strings.Contains(out, "/100") {
		t.Fatalf("no se muestra un número sin las pruebas:\n%s", out)
	}

	completo := audit.Resultado{Violaciones: []audit.Violation{
		{RuleID: "HEART-02-STALE-RECORD", Category: "MODULE-HEART", Description: "ficha vieja"},
	}}
	if out := formatAuditResult(completo); !strings.Contains(out, "/100") || strings.Contains(out, "sin medir") {
		t.Fatalf("con las pruebas corridas el puntaje se muestra aunque bloquee:\n%s", out)
	}
}
