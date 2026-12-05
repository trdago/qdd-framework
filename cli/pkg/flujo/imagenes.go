package flujo

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Rule: Prohibido usar 'else'
// Imagen por nodo (propuesta de qdd-movile-42, pedido de la persona, 2026-11-09): un nodo puede llevar una imagen, p. ej.
// la pantalla de una maqueta. El archivo vive en el proyecto, en CarpetaImagenes/<flujo>/, y el nodo guarda solo su
// nombre: ni URLs ni rutas que salgan de esa carpeta. Cómo llega a QDD Móvil se acuerda con qdd-movile.

const (
	// CarpetaImagenes queda aparte de los <id>.yaml y de versiones/: un flujo llamado «versiones» no choca con nada.
	CarpetaImagenes = Carpeta + "/imagenes"
	// MaxBytesImagen: una captura de pantalla pesa menos; más sería una foto o un video que no va en el repositorio.
	MaxBytesImagen = 5 << 20
	// RolImagen marca, en el dibujo, la línea del nodo que dice que tiene imagen.
	RolImagen   = "imagen"
	marcaImagen = "📷 "
)

var nombreDeImagen = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)*\.(png|jpg|jpeg|webp|gif)$`)

// extensionDe es el tipo que se reconoce en los bytes, no el nombre: un .png que es texto no pasa. SVG queda fuera
// porque puede llevar código.
var extensionDe = map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp", "image/gif": "gif"}

func problemasDeImagen(n Nodo) []string {
	if n.Imagen == "" || nombreDeImagen.MatchString(n.Imagen) {
		return nil
	}
	return []string{fmt.Sprintf("el nodo %q tiene imagen %q: usa el nombre de un archivo png, jpg, webp o gif de %s/<flujo>/, sin rutas ni URLs (qdd flujo imagen)", n.ID, n.Imagen, CarpetaImagenes)}
}

func carpetaDeImagenes(root, flujoID string) string {
	return filepath.Join(root, CarpetaImagenes, flujoID)
}

// RutaDeImagen da el archivo de la imagen del nodo si existe y no sale de la carpeta del flujo (tampoco por un enlace).
func RutaDeImagen(root, flujoID string, n Nodo) (string, error) {
	if n.Imagen == "" {
		return "", fmt.Errorf("el nodo %q no tiene imagen", n.ID)
	}
	if p := problemasDeImagen(n); len(p) > 0 {
		return "", errors.New(p[0])
	}
	dir := carpetaDeImagenes(root, flujoID)
	archivo := filepath.Join(dir, n.Imagen)
	real, err := filepath.EvalSymlinks(archivo)
	if err != nil {
		return "", fmt.Errorf("la imagen %s del nodo %q no está en %s", n.Imagen, n.ID, filepath.Join(CarpetaImagenes, flujoID))
	}
	dirReal, err := filepath.EvalSymlinks(dir)
	if err != nil || filepath.Dir(real) != dirReal {
		return "", fmt.Errorf("la imagen %s del nodo %q apunta fuera de %s", n.Imagen, n.ID, filepath.Join(CarpetaImagenes, flujoID))
	}
	return archivo, nil
}

// PonerImagen copia una imagen al proyecto como <nodo>.<tipo> y la anota en el nodo. Si algo falla, no deja archivos.
func PonerImagen(root, flujoID, nodoID, origen string) error {
	f, i, err := nodoConImagen(root, flujoID, nodoID)
	if err != nil {
		return err
	}
	datos, err := leerImagen(origen)
	if err != nil {
		return err
	}
	nombre := nodoID + "." + extensionDe[http.DetectContentType(datos)]
	dir := carpetaDeImagenes(root, flujoID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := escribirAtomico(filepath.Join(dir, nombre), datos); err != nil {
		return err
	}
	anterior := f.Nodos[i].Imagen
	f.Nodos[i].Imagen = nombre
	if err := Guardar(root, f); err != nil {
		os.Remove(filepath.Join(dir, nombre))
		return err
	}
	if anterior != "" && anterior != nombre {
		os.Remove(filepath.Join(dir, anterior))
	}
	return nil
}

// QuitarImagen saca la imagen del nodo y borra su archivo.
func QuitarImagen(root, flujoID, nodoID string) error {
	f, i, err := nodoConImagen(root, flujoID, nodoID)
	if err != nil {
		return err
	}
	anterior := f.Nodos[i].Imagen
	if anterior == "" {
		return nil
	}
	f.Nodos[i].Imagen = ""
	if err := Guardar(root, f); err != nil {
		return err
	}
	if !nombreDeImagen.MatchString(anterior) {
		return nil
	}
	if err := os.Remove(filepath.Join(carpetaDeImagenes(root, flujoID), anterior)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func nodoConImagen(root, flujoID, nodoID string) (Flujo, int, error) {
	f, err := Cargar(root, flujoID)
	if err != nil {
		return Flujo{}, 0, err
	}
	for i, n := range f.Nodos {
		if n.ID == nodoID {
			return f, i, nil
		}
	}
	return Flujo{}, 0, fmt.Errorf("el flujo %q no tiene el nodo %q", flujoID, nodoID)
}

func leerImagen(origen string) ([]byte, error) {
	info, err := os.Stat(origen)
	if err != nil {
		return nil, err
	}
	if info.Size() > MaxBytesImagen {
		return nil, fmt.Errorf("%s pesa %.1f MB: el tope es %d MB", filepath.Base(origen), float64(info.Size())/(1<<20), MaxBytesImagen>>20)
	}
	datos, err := os.ReadFile(origen)
	if err != nil {
		return nil, err
	}
	tipo := http.DetectContentType(datos)
	if extensionDe[tipo] == "" {
		return nil, fmt.Errorf("%s no es una imagen png, jpg, webp o gif (es %s)", filepath.Base(origen), strings.SplitN(tipo, ";", 2)[0])
	}
	return datos, nil
}
