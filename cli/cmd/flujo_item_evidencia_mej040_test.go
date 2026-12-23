package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// MEJ-040: qdd flujo item evidencia dice dónde está la evidencia de la última corrida de una prueba y sus capturas;
// con --abrir la abre con el visor del sistema, que es lo que hace el botón del nodo.
func TestFlujoItemEvidencia_ListaYAbreLaCarpetaDelRun_MEJ040(t *testing.T) {
	root := proyectoConFlujo(t)
	run := filepath.Join(root, ".qdd", "evidence", "run_7")
	os.MkdirAll(run, 0o755)
	for _, n := range []string{"01-entra.png", "02-paga.png"} {
		os.WriteFile(filepath.Join(run, n), []byte("\x89PNG\r\n\x1a\n"), 0o644)
	}
	correrFlujo(t, flujoItemAgregarCmd, nil, "pago", "a", "prueba", "publica")
	correrFlujo(t, flujoItemMarcarCmd, map[string]string{"evidencia": ".qdd/evidence/run_7"}, "pago", "a", "i1", "pasa")

	var abierta string
	abridor := func(ruta string, w io.Writer) int { abierta = ruta; return 0 }
	var salida bytes.Buffer
	if err := evidenciaDeItem(&salida, root, []string{"pago", "a", "i1"}, false, abridor); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(salida.String(), ".qdd/evidence/run_7") || !strings.Contains(salida.String(), "2 capturas") || !strings.Contains(salida.String(), "01-entra.png") {
		t.Fatalf("dice dónde está y qué capturas tiene: %q", salida.String())
	}
	if abierta != "" {
		t.Fatal("sin --abrir no abre nada")
	}
	if err := evidenciaDeItem(&salida, root, []string{"pago", "a", "i1"}, true, abridor); err != nil || abierta != run {
		t.Fatalf("--abrir pasa la carpeta del run al visor: %q %v", abierta, err)
	}

	correrFlujo(t, flujoItemMarcarCmd, map[string]string{"evidencia": "a mano"}, "pago", "a", "i1", "pasa")
	if err := evidenciaDeItem(&salida, root, []string{"pago", "a", "i1"}, true, abridor); err == nil {
		t.Fatal("una marca «a mano» no tiene carpeta que abrir")
	}
}
