package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/flujo"
)

// Rule: Prohibido usar 'else'
// qdd flujo imagen <flujo> <nodo> [archivo]: con archivo la pone, sin él dice dónde está; --abrir la abre con el visor
// del sistema (el botón «Abrir imagen» del panel) y --quitar la saca.

func TestFlujoImagen_PonerVerAbrirYQuitar(t *testing.T) {
	root := proyectoConFlujo(t)
	png := filepath.Join(t.TempDir(), "pantalla.png")
	os.WriteFile(png, append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 16)...), 0o644)
	var abierta string
	abridor := func(ruta string, w io.Writer) int { abierta = ruta; return 0 }
	var salida bytes.Buffer
	if err := imagenDeNodo(&salida, root, []string{"pago", "a", png}, false, false, abridor); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(salida.String(), "a.png") {
		t.Fatalf("dice qué archivo quedó: %q", salida.String())
	}
	salida.Reset()
	if err := imagenDeNodo(&salida, root, []string{"pago", "a"}, false, false, abridor); err != nil || !strings.Contains(salida.String(), filepath.Join(flujo.CarpetaImagenes, "pago", "a.png")) {
		t.Fatalf("sin archivo dice dónde está, relativa al proyecto: %q %v", salida.String(), err)
	}
	if err := imagenDeNodo(&salida, root, []string{"pago", "a"}, true, false, abridor); err != nil || abierta != filepath.Join(root, flujo.CarpetaImagenes, "pago", "a.png") {
		t.Fatalf("--abrir pasa la imagen al visor: %q %v", abierta, err)
	}
	if err := imagenDeNodo(&salida, root, []string{"pago", "a"}, false, true, abridor); err != nil {
		t.Fatal(err)
	}
	if err := imagenDeNodo(&salida, root, []string{"pago", "a"}, true, false, abridor); err == nil || !strings.Contains(err.Error(), "no tiene imagen") {
		t.Fatalf("quitada, abrirla lo dice: %v", err)
	}
	if err := imagenDeNodo(&salida, root, []string{"pago", "a", png}, false, true, abridor); err == nil {
		t.Fatal("un archivo junto con --quitar se rechaza")
	}
}
