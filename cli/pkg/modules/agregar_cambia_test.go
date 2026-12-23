package modules

import (
	"fmt"
	"strings"
	"testing"
)

// Plan 1 de tiempo (la persona, 2026-12-07): en la repetición 5 del RFC 0030, la única ficha que se reescribió entera
// fuera de su creación fue para cambiar el texto de una decisión (la regla del redondeo del IVA). «agregar» solo sumaba;
// ahora «cambia <id>: texto» reemplaza una decisión o invariante por su id, sin reescribir la ficha.

func idDe(texto string) string { return IDInvariante(texto) }

func TestAgregar_CambiaUnaDecisionPorSuIdSinTocarElResto(t *testing.T) {
	root := fichaParaAgregar(t)
	id := idDe("usa PostgreSQL")
	m, problemas := Agregar(root, "crm", Agregado{Cambios: []Cambio{{ID: id[:4], Texto: "usa PostgreSQL 16 con particiones por mes"}}})
	if len(problemas) > 0 {
		t.Fatal(problemas)
	}
	if m.Estado != EstadoBorrador {
		t.Fatalf("un cambio vuelve a borrador: %q", m.Estado)
	}
	g, _ := Find(root, "crm")
	if len(g.ObjetivoTecnologico.Decisiones) != 1 || g.ObjetivoTecnologico.Decisiones[0] != "usa PostgreSQL 16 con particiones por mes" {
		t.Fatalf("la decisión se reemplaza en su lugar: %v", g.ObjetivoTecnologico.Decisiones)
	}
	if g.ObjetivoOperativo.Problema != "embudo" || len(g.Pruebas.Comandos) != 1 {
		t.Fatalf("el resto de la ficha queda igual: %+v", g)
	}
}

func TestAgregar_CambiaUnaInvarianteConSuIdEntero(t *testing.T) {
	root := fichaParaAgregar(t)
	if _, problemas := Agregar(root, "crm", Agregado{Invariantes: []string{"el total cuadra"}}); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	if _, problemas := Agregar(root, "crm", Agregado{Cambios: []Cambio{{ID: idDe("el total cuadra"), Texto: "el total cuadra al centavo"}}}); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	g, _ := Find(root, "crm")
	if strings.Join(g.ObjetivoTecnologico.Invariantes, "|") != "el total cuadra al centavo" {
		t.Fatalf("la invariante se reemplaza: %v", g.ObjetivoTecnologico.Invariantes)
	}
}

// contrato: fichas#afddaf26
func TestAgregar_CambiaUnIdQueNoExisteOAmbiguoNoGuardaNada(t *testing.T) {
	root := fichaParaAgregar(t)
	_, problemas := Agregar(root, "crm", Agregado{Cambios: []Cambio{{ID: "zzzz", Texto: "x"}}, Decisiones: []string{"otra"}})
	if len(problemas) == 0 || !strings.Contains(strings.Join(problemas, " "), "qdd modules context") {
		t.Fatalf("un id desconocido dice dónde ver los ids: %v", problemas)
	}
	g, _ := Find(root, "crm")
	if len(g.ObjetivoTecnologico.Decisiones) != 1 {
		t.Fatalf("si un cambio falla no se guarda nada: %v", g.ObjetivoTecnologico.Decisiones)
	}

	a, b := dosTextosConElMismoPrefijo()
	if _, problemas := Agregar(root, "crm", Agregado{Decisiones: []string{a, b}}); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	_, problemas = Agregar(root, "crm", Agregado{Cambios: []Cambio{{ID: idDe(a)[:4], Texto: "x"}}})
	if len(problemas) == 0 || !strings.Contains(strings.Join(problemas, " "), "más de una") {
		t.Fatalf("un prefijo que calza con dos pide más letras: %v", problemas)
	}
}

func dosTextosConElMismoPrefijo() (string, string) {
	vistos := map[string]string{}
	for i := 0; ; i++ {
		texto := fmt.Sprintf("decisión %d", i)
		p := IDInvariante(texto)[:4]
		if otro, ok := vistos[p]; ok {
			return otro, texto
		}
		vistos[p] = texto
	}
}

func TestLeerAgregado_LeeCambia(t *testing.T) {
	id, a, problemas := LeerAgregado("id: crm\ncambia a1b2: usa PostgreSQL 16\ndecision: nueva")
	if len(problemas) > 0 || id != "crm" {
		t.Fatal(id, problemas)
	}
	if len(a.Cambios) != 1 || a.Cambios[0].ID != "a1b2" || a.Cambios[0].Texto != "usa PostgreSQL 16" || len(a.Decisiones) != 1 {
		t.Fatalf("lee el cambio y lo demás: %+v", a)
	}
	if _, _, problemas := LeerAgregado("id: crm\ncambia: sin id"); len(problemas) == 0 {
		t.Fatal("«cambia» sin id se rechaza")
	}
}

func TestContexto_CadaDecisionLlevaSuIdCorto(t *testing.T) {
	ctx, mods := contextoDeTresFichas(t, false)
	d := mods[0].ObjetivoTecnologico.Decisiones[0]
	if !strings.Contains(ctx, "["+IDInvariante(d)[:4]+"] ") {
		t.Fatalf("la decisión lleva su id corto para cambiarla con «cambia <id>: …»")
	}
	if !strings.Contains(ctx, "cambia <id>") {
		t.Fatal("el contexto dice cómo cambiar una decisión sin reescribir la ficha")
	}
}
