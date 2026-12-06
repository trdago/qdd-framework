package remoto

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // un gif se decodifica con su primer cuadro
	"image/jpeg"
	_ "image/png"
	"os"
	"slices"

	"github.com/qdd-framework/qdd/pkg/flujo"
	"github.com/qdd-framework/qdd/pkg/remoto/registro"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Rule: Prohibido usar 'else'
// Imagen por nodo bajo pedido (acordado con qdd-movile, 2026-12-06, opción a): el nodo de un flujo viaja solo con el
// nombre de su imagen. Al abrir el nodo, el teléfono manda pedir_imagen y el PC contesta con la imagen achicada a JPEG
// (1280 px por el lado mayor, hasta 200 KB) en partes «imagen» de hasta 48 KB, como foto2 pero al revés: cada parte
// lleva la huella sha256 de la imagen entera, y la primera, el tipo y el total de bytes. Lo que no se puede mandar es un
// solo mensaje con de 0 y su error. La app descarta lo parcial a los 15 s y no reintenta sola.

const (
	// CapacidadImagenNodo va en la cabecera del estado: la app pide la imagen solo a un PC que la declara.
	CapacidadImagenNodo = "imagen_nodo1"

	EventoPedirImagen = "pedir_imagen"
	EventoImagen      = "imagen"

	ErrorImagenProyecto = "proyecto"
	ErrorImagenFlujo    = "flujo"
	ErrorImagenNoExiste = "no_existe"
	ErrorImagenTope     = "tope"
	ErrorImagenTipo     = "tipo"

	// LadoImagen es el lado mayor de la imagen achicada; una más chica no se agranda.
	LadoImagen = 1280
	// TopeImagen es lo más que pesa la imagen achicada; si ni con la calidad mínima cabe, es tope.
	TopeImagen = 200 * 1024
	// TopeParteImagen son los bytes de cada parte, antes del base64: el mensaje queda bajo 64 KB.
	TopeParteImagen = 48 * 1024
)

// calidadesImagen se prueban en orden hasta que la imagen quepa en TopeImagen.
var calidadesImagen = []int{85, 75, 65, 55, 45, 35}

var (
	errImagenTope = errors.New(ErrorImagenTope)
	errImagenTipo = errors.New(ErrorImagenTipo)
)

// PedidoImagen es lo que manda el teléfono al abrir un nodo con imagen. La solicitud la pone el teléfono.
type PedidoImagen struct {
	Version   int    `json:"version"`
	Proyecto  string `json:"proyecto"`
	Solicitud string `json:"solicitud"`
	Flujo     string `json:"flujo"`
	Nombre    string `json:"nombre"`
}

// ParteImagen es cada mensaje «imagen» del PC. Tipo y Bytes van solo en la parte 1; con Error, De es 0 y no hay datos.
type ParteImagen struct {
	Version   int    `json:"version"`
	Proyecto  string `json:"proyecto"`
	Solicitud string `json:"solicitud"`
	Parte     int    `json:"parte,omitempty"`
	De        int    `json:"de"`
	Datos     string `json:"datos,omitempty"`
	Huella    string `json:"huella,omitempty"`
	Tipo      string `json:"tipo,omitempty"`
	Bytes     int    `json:"bytes,omitempty"`
	Error     string `json:"error,omitempty"`
}

// alPedirImagen contesta solo con un teléfono mirando (inv. 12) y a un pedido válido; lo ilegible se ignora. Cada
// pedido deja una línea en el registro con su desenlace.
func (b *Bucle) alPedirImagen(ctx context.Context, payload json.RawMessage) {
	var p PedidoImagen
	if err := json.Unmarshal(payload, &p); err != nil {
		b.logf("pedir_imagen ignorado: ilegible (%v)", err)
		return
	}
	if !reSolicitud.MatchString(p.Solicitud) {
		b.logf("pedir_imagen ignorado: solicitud inválida")
		return
	}
	if len(b.telefonos) == 0 {
		b.logf("pedir_imagen %s (%s): ignorado, no hay teléfonos en el canal", Recortar(p.Proyecto, 80), p.Solicitud)
		return
	}
	partes, err := b.imagenPedida(p)
	if err != nil {
		partes = []ParteImagen{{Version: VersionProtocolo, Proyecto: p.Proyecto, Solicitud: p.Solicitud, Error: err.Error()}}
	}
	for _, parte := range partes {
		if !b.broadcast(ctx, EventoImagen, parte) {
			return
		}
	}
	b.logf("pedir_imagen %s (%s): %s", Recortar(p.Proyecto, 80), p.Solicitud, desenlaceImagen(partes))
}

func desenlaceImagen(partes []ParteImagen) string {
	if partes[0].Error != "" {
		return "error " + partes[0].Error
	}
	return fmt.Sprintf("respondido en %d partes", len(partes))
}

// imagenPedida busca la imagen en un proyecto publicado, en un nodo del flujo pedido, y la parte.
func (b *Bucle) imagenPedida(p PedidoImagen) ([]ParteImagen, error) {
	root, ok := b.rutaPublicada(p.Proyecto)
	if !ok {
		return nil, errors.New(ErrorImagenProyecto)
	}
	f, err := flujo.Cargar(root, p.Flujo)
	if err != nil {
		return nil, errors.New(ErrorImagenFlujo)
	}
	i := slices.IndexFunc(f.Nodos, func(n flujo.Nodo) bool { return n.Imagen != "" && n.Imagen == p.Nombre })
	if i < 0 {
		return nil, errors.New(ErrorImagenNoExiste)
	}
	ruta, err := flujo.RutaDeImagen(root, f.ID, f.Nodos[i])
	if err != nil {
		return nil, errors.New(ErrorImagenNoExiste)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, errors.New(ErrorImagenNoExiste)
	}
	return partesDeImagen(datos, p.Solicitud, p.Proyecto, VersionProtocolo)
}

// rutaPublicada es la carpeta de un proyecto del registro que está dentro del plan.
func (b *Bucle) rutaPublicada(clave string) (string, bool) {
	if !reClaveProyecto.MatchString(clave) {
		return "", false
	}
	reg, err := registro.Leer()
	if err != nil {
		return "", false
	}
	publicables := Publicables(reg, b.plan.LimiteProyectos())
	i := slices.IndexFunc(publicables, func(p registro.Proyecto) bool { return p.Clave == clave })
	if i < 0 {
		return "", false
	}
	return publicables[i].Ruta, true
}

// partesDeImagen achica la imagen y la reparte; errImagenTipo si no es una imagen que se pueda leer, errImagenTope si
// ni con la calidad mínima cabe.
func partesDeImagen(datos []byte, solicitud, proyecto string, version int) ([]ParteImagen, error) {
	jpg, err := achicar(datos)
	if err != nil {
		return nil, err
	}
	suma := sha256.Sum256(jpg)
	huella := hex.EncodeToString(suma[:])
	de := (len(jpg) + TopeParteImagen - 1) / TopeParteImagen
	partes := make([]ParteImagen, 0, de)
	for i := 0; i < de; i++ {
		trozo := jpg[i*TopeParteImagen : min((i+1)*TopeParteImagen, len(jpg))]
		partes = append(partes, ParteImagen{Version: version, Proyecto: proyecto, Solicitud: solicitud, Parte: i + 1, De: de, Datos: base64.StdEncoding.EncodeToString(trozo), Huella: huella})
	}
	partes[0].Tipo, partes[0].Bytes = "image/jpeg", len(jpg)
	return partes, nil
}

// achicar decodifica png, jpeg, gif (su primer cuadro) o webp, la deja en LadoImagen por el lado mayor sin agrandarla
// y la codifica en JPEG con la mejor calidad que quepa en TopeImagen.
func achicar(datos []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(datos))
	if err != nil {
		return nil, errImagenTipo
	}
	img = alLado(img, LadoImagen)
	for _, calidad := range calidadesImagen {
		var out bytes.Buffer
		if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: calidad}); err != nil {
			return nil, errImagenTipo
		}
		if out.Len() <= TopeImagen {
			return out.Bytes(), nil
		}
	}
	return nil, errImagenTope
}

// alLado escala la imagen para que su lado mayor sea lado, sin deformarla; una más chica queda igual.
func alLado(img image.Image, lado int) image.Image {
	b := img.Bounds()
	ancho, alto := b.Dx(), b.Dy()
	if max(ancho, alto) <= lado {
		return img
	}
	nuevoAncho, nuevoAlto := lado, alto*lado/ancho
	if alto > ancho {
		nuevoAncho, nuevoAlto = ancho*lado/alto, lado
	}
	dst := image.NewRGBA(image.Rect(0, 0, max(nuevoAncho, 1), max(nuevoAlto, 1)))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}
