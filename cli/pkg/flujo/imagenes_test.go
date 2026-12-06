package flujo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// Imagen por nodo (propuesta de qdd-movile-42, pedido de la persona, 2026-11-09): cada nodo puede llevar una imagen, p.
// ej. la pantalla de una maqueta, guardada dentro del proyecto en .qdd/project/flujos/imagenes/<flujo>/. El nodo guarda
// solo su nombre de archivo; nada de URLs ni rutas que salgan de esa carpeta.

// png mínimo: la firma basta para que el tipo se reconozca como imagen.
var pngDePrueba = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 32)...)

func flujoConImagen(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	if err := Guardar(root, deNodos(paso("a", "Pantalla de inicio", "b"), resultado("b", "Listo"))); err != nil {
		t.Fatal(err)
	}
	origen := filepath.Join(t.TempDir(), "maqueta inicio.png")
	if err := os.WriteFile(origen, pngDePrueba, 0o644); err != nil {
		t.Fatal(err)
	}
	return root, origen
}

func TestImagen_PonerLaCopiaDentroDelProyectoYElDibujoLaMarca(t *testing.T) {
	root, origen := flujoConImagen(t)
	if err := PonerImagen(root, "pago", "a", origen); err != nil {
		t.Fatal(err)
	}
	f, err := Cargar(root, "pago")
	if err != nil || f.Nodos[0].Imagen != "a.png" {
		t.Fatalf("el nodo guarda solo su archivo, con el id del nodo: %+v %v", f.Nodos[0], err)
	}
	copia, err := RutaDeImagen(root, "pago", f.Nodos[0])
	if err != nil || copia != filepath.Join(root, CarpetaImagenes, "pago", "a.png") {
		t.Fatalf("la copia queda en la carpeta de imágenes del flujo: %q %v", copia, err)
	}
	if datos, _ := os.ReadFile(copia); string(datos) != string(pngDePrueba) {
		t.Fatal("la copia es igual al original")
	}
	_, segmentos := DibujarConSegmentos(f, 40, sinEstado, "")
	marcada := false
	for _, fila := range segmentos {
		for _, s := range fila {
			marcada = marcada || (s.Rol == RolImagen && s.Nodo == "a" && strings.Contains(s.Texto, "📷"))
		}
	}
	if !marcada {
		t.Fatalf("el dibujo marca el nodo con su imagen: %+v", segmentos)
	}
}

// contrato: flujo#4200b5a1
func TestImagen_UnaRutaQueSaleDeLaCarpetaOUnaURLSeRechaza(t *testing.T) {
	for _, imagen := range []string{"../a.png", "https://ejemplo.cl/a.png", "/tmp/a.png", "sub/a.png", "a.svg", "a.txt", `..\a.png`} {
		n := paso("a", "A")
		n.Imagen = imagen
		if p := Validar(deNodos(n)); !strings.Contains(strings.Join(p, "\n"), "imagen") {
			t.Errorf("%q no es un archivo de imagen de la carpeta del flujo: %q", imagen, p)
		}
	}
	n := paso("a", "A")
	n.Imagen = "a.webp"
	if p := Validar(deNodos(n)); len(p) != 0 {
		t.Fatalf("un archivo de imagen de la carpeta es válido: %q", p)
	}
}

func TestImagen_NoSePoneLoQueNoEsImagenNiLoQueSobraDelTope(t *testing.T) {
	root, _ := flujoConImagen(t)
	texto := filepath.Join(t.TempDir(), "notas.png")
	os.WriteFile(texto, []byte("esto no es una imagen"), 0o644)
	if err := PonerImagen(root, "pago", "a", texto); err == nil || !strings.Contains(err.Error(), "imagen") {
		t.Fatalf("un archivo que no es imagen se rechaza aunque se llame .png: %v", err)
	}
	grande := filepath.Join(t.TempDir(), "grande.png")
	os.WriteFile(grande, append(pngDePrueba, make([]byte, MaxBytesImagen)...), 0o644)
	if err := PonerImagen(root, "pago", "a", grande); err == nil || !strings.Contains(err.Error(), "MB") {
		t.Fatalf("una imagen sobre el tope se rechaza: %v", err)
	}
	if err := PonerImagen(root, "pago", "no-existe", grande); err == nil {
		t.Fatal("un nodo que no existe se rechaza")
	}
	if _, err := os.Stat(filepath.Join(root, CarpetaImagenes, "pago")); !os.IsNotExist(err) {
		t.Fatalf("lo rechazado no deja archivos: %v", err)
	}
}

// contrato: flujo#4200b5a1
func TestImagen_UnEnlaceQueSaleDeLaCarpetaNoSeAbre(t *testing.T) {
	root, origen := flujoConImagen(t)
	dir := filepath.Join(root, CarpetaImagenes, "pago")
	os.MkdirAll(dir, 0o755)
	if err := os.Symlink(origen, filepath.Join(dir, "a.png")); err != nil {
		t.Skip("sin enlaces simbólicos:", err)
	}
	n := paso("a", "A")
	n.Imagen = "a.png"
	if _, err := RutaDeImagen(root, "pago", n); err == nil {
		t.Fatal("un enlace que apunta fuera de la carpeta del flujo no se abre")
	}
	n.Imagen = "b.png"
	if _, err := RutaDeImagen(root, "pago", n); err == nil || !strings.Contains(err.Error(), "no está") {
		t.Fatalf("una imagen que falta lo dice: %v", err)
	}
}

func TestImagen_QuitarlaBorraSuArchivoYElCampo(t *testing.T) {
	root, origen := flujoConImagen(t)
	if err := PonerImagen(root, "pago", "a", origen); err != nil {
		t.Fatal(err)
	}
	if err := QuitarImagen(root, "pago", "a"); err != nil {
		t.Fatal(err)
	}
	f, _ := Cargar(root, "pago")
	if f.Nodos[0].Imagen != "" {
		t.Fatalf("el nodo queda sin imagen: %+v", f.Nodos[0])
	}
	if _, err := os.Stat(filepath.Join(root, CarpetaImagenes, "pago", "a.png")); !os.IsNotExist(err) {
		t.Fatalf("su archivo se borra: %v", err)
	}
}
