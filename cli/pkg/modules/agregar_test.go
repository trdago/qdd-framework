package modules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// RFC 0030 (2026-12-07): en las repeticiones 1 a 4, 85–90 % de cada guardado de ficha repetía la versión anterior
// completa para sumarle una decisión. Agregar recibe solo lo nuevo y conserva el resto de la ficha.
func fichaParaAgregar(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "internal", "crm"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := Module{ID: "crm", Nombre: "CRM", Rutas: []string{"internal/crm"},
		ObjetivoOperativo:   ObjetivoOperativo{Problema: "embudo", CriterioDeExito: "nada vencido"},
		ObjetivoTecnologico: ObjetivoTecnologico{Arquitectura: "Go", Decisiones: []string{"usa PostgreSQL"}},
		Pruebas:             Pruebas{Comandos: []string{"go test ./internal/crm/..."}}}
	if _, problemas := Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	if _, problemas := Approve(root, "crm"); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	return root
}

func TestAgregar_SumaLoNuevoYConservaElResto(t *testing.T) {
	root := fichaParaAgregar(t)
	m, problemas := Agregar(root, "crm", Agregado{
		Decisiones:  []string{"el CSV se exporta en UTF-8"},
		Invariantes: []string{"el total cuadra con la suma de las líneas"},
		Comandos:    []string{"pytest tests/test_csv.py"},
	})
	if len(problemas) > 0 {
		t.Fatal(problemas)
	}
	if m.Estado != EstadoBorrador {
		t.Fatalf("un cambio a la ficha vuelve a borrador para que la persona lo apruebe: %q", m.Estado)
	}
	guardada, _ := Find(root, "crm")
	got := strings.Join(append(append(guardada.ObjetivoTecnologico.Decisiones, guardada.ObjetivoTecnologico.Invariantes...), guardada.Pruebas.Comandos...), "|")
	for _, want := range []string{"usa PostgreSQL", "el CSV se exporta en UTF-8", "el total cuadra", "go test ./internal/crm/...", "pytest tests/test_csv.py"} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q en la ficha guardada: %s", want, got)
		}
	}
	if guardada.ObjetivoOperativo.Problema != "embudo" {
		t.Fatalf("el resto de la ficha queda igual: %+v", guardada.ObjetivoOperativo)
	}
}

func TestAgregar_NoDuplicaLoQueYaEsta(t *testing.T) {
	root := fichaParaAgregar(t)
	if _, problemas := Agregar(root, "crm", Agregado{Decisiones: []string{" usa PostgreSQL ", "nueva"}}); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	guardada, _ := Find(root, "crm")
	if n := len(guardada.ObjetivoTecnologico.Decisiones); n != 2 {
		t.Fatalf("una decisión repetida no se suma dos veces: %q", guardada.ObjetivoTecnologico.Decisiones)
	}
}

func TestAgregar_RechazaLoVacioYLaFichaQueNoExiste(t *testing.T) {
	root := fichaParaAgregar(t)
	if _, problemas := Agregar(root, "crm", Agregado{Decisiones: []string{"  "}}); len(problemas) == 0 {
		t.Fatal("sin nada que agregar no se toca la ficha")
	}
	if _, problemas := Agregar(root, "otra", Agregado{Decisiones: []string{"x"}}); len(problemas) == 0 || !strings.Contains(strings.Join(problemas, " "), "otra") {
		t.Fatalf("una ficha que no existe se rechaza diciendo cuál: %q", problemas)
	}
	if _, problemas := Agregar(root, "crm", Agregado{Rutas: []string{"../fuera"}}); len(problemas) == 0 {
		t.Fatal("lo agregado pasa por la misma validación que una ficha entera")
	}
}

func TestLeerAgregado_LineasPlanasConSuCampo(t *testing.T) {
	id, a, problemas := LeerAgregado("id: crm\ndecision: usa UTF-8: siempre\n\ninvariante: total cuadra\ndecision: fechas ISO\ncomando: pytest\nruta: app/csv.py\nfuente: docs/csv.md")
	if len(problemas) > 0 {
		t.Fatal(problemas)
	}
	if id != "crm" || len(a.Decisiones) != 2 || a.Decisiones[0] != "usa UTF-8: siempre" || len(a.Invariantes) != 1 ||
		len(a.Comandos) != 1 || len(a.Rutas) != 1 || len(a.Fuentes) != 1 {
		t.Fatalf("cada línea va a su campo y el texto conserva sus «:»: %q %+v", id, a)
	}
	if _, _, problemas := LeerAgregado("decision: x"); len(problemas) == 0 {
		t.Fatal("sin id no se sabe a qué ficha sumar")
	}
	if _, _, problemas := LeerAgregado("id: crm\nobjetivo: otro"); len(problemas) == 0 || !strings.Contains(problemas[0], "decision") {
		t.Fatalf("un campo que no se suma se rechaza diciendo cuáles sí: %q", problemas)
	}
}
