package flujo

import (
	"os"
	"path/filepath"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-040 (pedido de la persona, 2026-11-07): desde cada prueba del nodo se mira la evidencia de su última corrida sin
// salir del panel. Las capturas no se copian al flujo: quedan en la carpeta del run que la marca ya cita en evidencia.

func runConCapturas(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	run := filepath.Join(".qdd", "evidence", "run_7")
	dir := filepath.Join(root, run)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	png := []byte("\x89PNG\r\n\x1a\n" + "resto")
	for _, nombre := range []string{"02-paga.png", "01-entra.png", "pasos.log"} {
		if err := os.WriteFile(filepath.Join(dir, nombre), png, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, run
}

func TestEvidencia_UnaCarpetaDelProyectoSeAbreYListaSusCapturas_MEJ040(t *testing.T) {
	root, run := runConCapturas(t)
	ruta, capturas, err := EvidenciaDe(root, Item{Tipo: ItemPrueba, Evidencia: run})
	if err != nil {
		t.Fatal(err)
	}
	if ruta != filepath.Join(root, run) {
		t.Fatalf("la ruta es la carpeta del run: %s", ruta)
	}
	if len(capturas) != 2 || capturas[0] != "01-entra.png" || capturas[1] != "02-paga.png" {
		t.Fatalf("las capturas en orden de paso, sin lo que no es imagen: %v", capturas)
	}
}

func TestEvidencia_UnArchivoDeImagenEsSuPropiaCaptura_MEJ040(t *testing.T) {
	root, run := runConCapturas(t)
	_, capturas, err := EvidenciaDe(root, Item{Tipo: ItemPrueba, Evidencia: filepath.Join(run, "01-entra.png")})
	if err != nil || len(capturas) != 1 || capturas[0] != "01-entra.png" {
		t.Fatalf("una captura sola se abre tal cual: %v %v", capturas, err)
	}
}

// El run de qdd-human guarda sus capturas en screenshots/: la evidencia abre esa carpeta, que es lo que se quiere mirar.
func TestEvidencia_UnRunDeQddHumanAbreSusScreenshots_MEJ040(t *testing.T) {
	root, run := runConCapturas(t)
	shots := filepath.Join(root, run, "screenshots")
	os.MkdirAll(shots, 0o755)
	os.WriteFile(filepath.Join(shots, "step_01_desktop.png"), []byte("\x89PNG\r\n\x1a\n"), 0o644)
	ruta, capturas, err := EvidenciaDe(root, Item{Tipo: ItemPrueba, Evidencia: run})
	if err != nil {
		t.Fatal(err)
	}
	if ruta != shots || len(capturas) != 1 || capturas[0] != "step_01_desktop.png" {
		t.Fatalf("abre screenshots/ y lista sus capturas: %s %v", ruta, capturas)
	}
}

// contrato: flujo#95835624
func TestEvidencia_LoQueNoEsUnaRutaDelProyectoNoSeAbre_MEJ040(t *testing.T) {
	root, _ := runConCapturas(t)
	afuera := t.TempDir()
	if err := os.Symlink(afuera, filepath.Join(root, "enlace")); err != nil {
		t.Fatal(err)
	}
	casos := map[string]Item{
		"a mano":           {Tipo: ItemPrueba, Evidencia: "a mano"},
		"vacía":            {Tipo: ItemPrueba},
		"sale del repo":    {Tipo: ItemPrueba, Evidencia: "../otro"},
		"absoluta":         {Tipo: ItemPrueba, Evidencia: afuera},
		"enlace afuera":    {Tipo: ItemPrueba, Evidencia: "enlace"},
		"no existe":        {Tipo: ItemPrueba, Evidencia: ".qdd/evidence/run_9"},
		"no es una prueba": {Tipo: ItemNota, Evidencia: ".qdd/evidence/run_7"},
	}
	for caso, it := range casos {
		if _, _, err := EvidenciaDe(root, it); err == nil {
			t.Errorf("%s: no se abre", caso)
		}
	}
}
