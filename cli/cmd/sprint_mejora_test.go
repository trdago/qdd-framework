package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// RFC 0034 fase 3: el sprint pregunta primero si es funcionalidad nueva o una mejora; una mejora se mide antes de
// tocar el código.

func proyectoConMejoraAnterior(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	m := modules.Module{
		ID: "avisos", Nombre: "Avisos", Rutas: []string{"src"},
		ObjetivoOperativo:   modules.ObjetivoOperativo{Problema: "el resumen diario llega tarde", CriterioDeExito: "c"},
		ObjetivoTecnologico: modules.ObjetivoTecnologico{Arquitectura: "a"},
		Pruebas:             modules.Pruebas{Comandos: []string{"go test ./..."}},
		Mejoras: []modules.Mejora{{
			Fecha: "2026-12-01", Que: "el aviso se arma más rápido", Metrica: "ms por aviso", Antes: "120",
			Despues: "40", Como: "go test -bench Aviso ./src", Calidad: "mismas pruebas", Significa: "2 s y no 6",
		}},
	}
	if _, problemas := modules.Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	return root
}

func argsDeSprint(extra map[string]interface{}) map[string]interface{} {
	args := map[string]interface{}{
		"numero":           "7",
		"goal":             "el resumen diario sale antes",
		"happy_path":       "Dado 50 avisos; Cuando se arma el resumen; Entonces sale en menos de 2 s",
		"error_paths":      "Dado un aviso roto; Entonces se salta y se informa",
		"executable_tests": "go test ./...",
	}
	for k, v := range extra {
		args[k] = v
	}
	return args
}

func sprintsCreados(t *testing.T, root string) []os.DirEntry {
	t.Helper()
	entradas, err := os.ReadDir(filepath.Join(root, ".qdd", "project", "sprints"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return entradas
}

// contrato: reporte-y-release#cf1e066d
func TestSprint_SinDecirSiEsNuevaOMejoraNoSeCrea(t *testing.T) {
	root := proyectoConMejoraAnterior(t)
	for _, tipo := range []interface{}{nil, "", "otra"} {
		extra := map[string]interface{}{}
		if tipo != nil {
			extra["tipo"] = tipo
		}
		_, err := crearSprint(root, argsDeSprint(extra))
		if err == nil || !strings.Contains(err.Error(), "nueva o una mejora") {
			t.Fatalf("tipo %v: el sprint debía preguntar si es nueva o una mejora, dio %v", tipo, err)
		}
	}
	if n := len(sprintsCreados(t, root)); n != 0 {
		t.Fatalf("sin tipo no se crea nada, quedaron %d archivos", n)
	}
}

// contrato: reporte-y-release#cf1e066d
func TestSprint_UnaMejoraSinMedidaNoEmpieza(t *testing.T) {
	root := proyectoConMejoraAnterior(t)
	for mejora, dice := range map[string]string{
		"":                           "ficha",
		" ; segundos; go test ./src": "ficha",
		"avisos; ; go test ./src":    "métrica",
		"avisos; segundos":           "comando",
		"avisos; segundos;  ":        "comando",
	} {
		_, err := crearSprint(root, argsDeSprint(map[string]interface{}{"tipo": "mejora", "mejora": mejora}))
		if err == nil || !strings.Contains(err.Error(), dice) {
			t.Fatalf("mejora=%q no empieza y dice que falta la %s, dio %v", mejora, dice, err)
		}
	}
	_, err := crearSprint(root, argsDeSprint(map[string]interface{}{"tipo": "mejora", "mejora": "no-existe; segundos; go test ./src"}))
	if err == nil || !strings.Contains(err.Error(), "no-existe") {
		t.Fatalf("una ficha que no existe no sirve para medir, dio %v", err)
	}
	if n := len(sprintsCreados(t, root)); n != 0 {
		t.Fatalf("una mejora sin medida no crea nada, quedaron %d archivos", n)
	}
}

func TestSprint_UnaMejoraMuestraLaFichaYPideElAntes(t *testing.T) {
	root := proyectoConMejoraAnterior(t)
	salida, err := crearSprint(root, argsDeSprint(map[string]interface{}{
		"tipo": "mejora", "mejora": "avisos; segundos del resumen; go test -bench Resumen ./src; echo listo",
	}))
	if err != nil {
		t.Fatal(err)
	}
	for _, debe := range []string{
		"el resumen diario llega tarde",            // la ficha a la vista
		"el aviso se arma más rápido",              // sus mejoras anteriores
		"go test -bench Resumen ./src; echo listo", // el comando entero, aunque traiga «;»
		"antes de tocar el código",                 // el antes se mide primero
		"mejoras de la ficha «avisos»",             // dónde queda el registro
	} {
		if !strings.Contains(salida, debe) {
			t.Fatalf("la salida del sprint de una mejora no dice %q:\n%s", debe, salida)
		}
	}
	cert, err := os.ReadFile(filepath.Join(root, ".qdd", "project", "sprints", "sprint-7-cert.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, debe := range []string{`tipo: "mejora"`, `modulo: "avisos"`, `metrica: "segundos del resumen"`, `como: "go test -bench Resumen ./src; echo listo"`} {
		if !strings.Contains(string(cert), debe) {
			t.Fatalf("el certificado no guarda %s:\n%s", debe, cert)
		}
	}
}

func TestSprint_LoNuevoNoPideMedida(t *testing.T) {
	root := proyectoConMejoraAnterior(t)
	salida, err := crearSprint(root, argsDeSprint(map[string]interface{}{"tipo": "nueva"}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(salida, "antes de tocar el código") {
		t.Fatalf("lo nuevo no pide medir:\n%s", salida)
	}
	cert, err := os.ReadFile(filepath.Join(root, ".qdd", "project", "sprints", "sprint-7-cert.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cert), `tipo: "nueva"`) || strings.Contains(string(cert), "mejora:") {
		t.Fatalf("el certificado de lo nuevo dice su tipo y no trae medida:\n%s", cert)
	}
}
