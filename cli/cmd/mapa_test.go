package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/mapa"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// RFC 0035: qdd mapa muestra cada funcionalidad con su estado y dónde vive; qdd mapa revisar, los avisos MAP-01 y MAP-02.
// contrato: mapa#ea0d4fc3
// contrato: mapa#bf7057b6
// contrato: mapa#1c72baa9
func TestMapa_MuestraLasFuncionalidadesYSusAvisos_RFC0035(t *testing.T) {
	root := t.TempDir()
	promesa := "La persona aprueba un pedido."
	cita := "pedidos#" + modules.IDInvariante(promesa)
	archivos := map[string]string{
		".qdd/project/modules/pedidos.yaml": "id: pedidos\nnombre: Pedidos\nestado: aprobado\nrutas: [src]\nobjetivo_operativo:\n    problema: p\n    usuarios: u\n    criterio_de_exito: c\nobjetivo_tecnologico:\n    arquitectura: a\n    invariantes:\n        - " + promesa + "\n",
		".qdd/project/flujos/mapa.yaml":     "formato: 1\nid: mapa\nnombre: Mapa\nnodos:\n    - id: aprobar\n      tipo: resultado\n      nombre: La persona aprueba un pedido\n      promesas: [" + cita + ", pedidos#00000000]\n",
	}
	for ruta, texto := range archivos {
		os.MkdirAll(filepath.Dir(filepath.Join(root, ruta)), 0o755)
		os.WriteFile(filepath.Join(root, ruta), []byte(texto), 0o644)
	}
	var salida, errores bytes.Buffer
	if c := mapaVer(root, false, &salida, &errores); c != 0 || !strings.Contains(salida.String(), "La persona aprueba un pedido") || !strings.Contains(salida.String(), mapa.Desfasado) || !strings.Contains(salida.String(), "pedidos") {
		t.Fatalf("%d %s %s", c, salida.String(), errores.String())
	}
	salida.Reset()
	if c := mapaVer(root, true, &salida, &errores); c != 0 {
		t.Fatal(errores.String())
	}
	var nodos []mapa.Nodo
	if err := json.Unmarshal(salida.Bytes(), &nodos); err != nil || len(nodos) != 1 || nodos[0].Promesas[0].Texto != promesa {
		t.Fatalf("%v %s", err, salida.String())
	}
	salida.Reset()
	if c := mapaRevisar(root, false, &salida, &errores); c != 0 || !strings.Contains(salida.String(), mapa.ReglaDesfasado) {
		t.Fatalf("revisar avisa y no falla en la fase 1: %d %s", c, salida.String())
	}
	salida.Reset()
	var avisos []map[string]any
	if c := mapaRevisar(root, true, &salida, &errores); c != 0 || json.Unmarshal(salida.Bytes(), &avisos) != nil || len(avisos) != 1 || avisos[0]["regla"] != mapa.ReglaDesfasado || avisos[0]["cita"] != "pedidos#00000000" || avisos[0]["nodo"] != "aprobar" {
		t.Fatalf("revisar --json da regla, cita y nodo: %s", salida.String())
	}
	if nodos[0].ID != "aprobar" || nodos[0].Estado != mapa.Desfasado || nodos[0].Fichas[0] != "pedidos" || nodos[0].Promesas[1].Existe {
		t.Fatalf("la forma de cada nodo: %+v", nodos[0])
	}
	salida.Reset()
	if c := mapaVer(t.TempDir(), false, &salida, &errores); c != 0 || !strings.Contains(salida.String(), "no tiene mapa") {
		t.Fatalf("sin mapa lo dice y cómo crearlo: %s", salida.String())
	}
}

// RFC 0035, fase 1b: qdd mapa proponer crea el mapa si falta y deja por ficha la operación para proponer cada nodo.
// contrato: mapa#0baa9a4d
// contrato: mapa#45b1c5fb
// contrato: mapa#facbe8f5
func TestMapaProponer_CreaElMapaYDejaLasOperaciones_RFC0035(t *testing.T) {
	root := t.TempDir()
	promesa := "La persona aprueba un pedido."
	ruta := filepath.Join(root, ".qdd/project/modules/pedidos.yaml")
	os.MkdirAll(filepath.Dir(ruta), 0o755)
	os.WriteFile(ruta, []byte("id: pedidos\nnombre: Pedidos\nestado: aprobado\nrutas: [src]\nobjetivo_operativo:\n    problema: p\n    usuarios: u\n    criterio_de_exito: c\nobjetivo_tecnologico:\n    arquitectura: a\n    invariantes:\n        - "+promesa+"\n"), 0o644)
	var salida, errores bytes.Buffer
	if c := mapaProponer(root, false, false, &salida, &errores); c != 0 {
		t.Fatal(errores.String())
	}
	if _, err := os.Stat(mapa.Ruta(root)); err != nil || !strings.Contains(salida.String(), "qdd flujo proponer mapa '") || !strings.Contains(salida.String(), "pedidos#"+modules.IDInvariante(promesa)) {
		t.Fatalf("crea el mapa y deja la operación: %v %s", err, salida.String())
	}
	salida.Reset()
	var grupos []mapa.Grupo
	if c := mapaProponer(root, false, true, &salida, &errores); c != 0 || json.Unmarshal(salida.Bytes(), &grupos) != nil || len(grupos) != 1 || grupos[0].Ficha != "pedidos" {
		t.Fatalf("la segunda vez no lo vuelve a crear y da lo mismo en JSON: %s", salida.String())
	}
	if !strings.Contains(grupos[0].Operacion, `"op":"agregar"`) || grupos[0].Promesas[0].Cita != "pedidos#"+modules.IDInvariante(promesa) {
		t.Fatalf("cada grupo trae su ficha, sus promesas y la operación: %+v", grupos[0])
	}
}
