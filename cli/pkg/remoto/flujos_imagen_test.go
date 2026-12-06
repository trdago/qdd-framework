package remoto

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/flujo"
	"github.com/qdd-framework/qdd/pkg/remoto/registro"
)

// Rule: Prohibido usar 'else'
// Imagen por nodo bajo pedido (acordado con qdd-movile, 2026-12-06, opción a): el nodo viaja solo con el nombre de su
// imagen; el teléfono la pide con pedir_imagen al abrir el nodo y el PC la manda achicada (JPEG de 1280 px por el lado
// mayor, hasta 200 KB) en partes «imagen» de hasta 48 KB, con la huella sha256 de la imagen entera en cada parte.
// contrato: flujo#11bfa1ac

// imagenDePrueba es una imagen con ruido fijo (siempre los mismos bytes): pesa como una captura real.
func imagenDePrueba(ancho, alto int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	semilla := uint32(7)
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			semilla = semilla*1664525 + 1013904223
			img.Set(x, y, color.RGBA{uint8(semilla >> 24), uint8(x), uint8(y), 255})
		}
	}
	return img
}

func pngDe(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// proyectoConImagen deja el flujo «pago» con la imagen en su primer nodo y devuelve la raíz y la clave del proyecto.
func proyectoConImagen(t *testing.T, nombre string, datos []byte) (string, string) {
	t.Helper()
	root := proyectoConFlujo(t)
	f, err := flujo.Cargar(root, "pago")
	if err != nil {
		t.Fatal(err)
	}
	f.Nodos[0].Imagen = nombre
	if err := flujo.Guardar(root, f); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, flujo.CarpetaImagenes, "pago")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, nombre), datos, 0o644); err != nil {
		t.Fatal(err)
	}
	reg, _ := registro.Leer()
	for _, p := range reg.Proyectos {
		if p.Ruta == root {
			return root, p.Clave
		}
	}
	t.Fatal("el proyecto no quedó en el registro")
	return "", ""
}

func pedirImagen(proyecto, flujoID, nombre string) Evento {
	p, _ := json.Marshal(PedidoImagen{Version: VersionProtocolo, Proyecto: proyecto, Solicitud: "sol-img", Flujo: flujoID, Nombre: nombre})
	return Evento{Tipo: TipoBroadcast, Evento: EventoPedirImagen, Payload: p}
}

// imagenEnviada espera al menos minimo partes y todas las que anuncia la primera (De): con la máquina cargada, volver con
// las primeras dejaba a armar con una imagen a medias (FND-360).
func imagenEnviada(t *testing.T, tr *transporteFalso, minimo int) []ParteImagen {
	t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for time.Now().Before(limite) {
		var partes []ParteImagen
		for _, e := range tr.Enviados() {
			if e.Evento != EventoImagen {
				continue
			}
			var p ParteImagen
			if err := json.Unmarshal(e.Payload, &p); err != nil {
				t.Fatal(err)
			}
			partes = append(partes, p)
		}
		if len(partes) >= minimo && len(partes) >= partes[0].De {
			return partes
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no llegaron %d partes «imagen», ni todas las que anuncia la primera", minimo)
	return nil
}

// armar junta las partes como lo hace la app y revisa la huella.
func armar(t *testing.T, partes []ParteImagen) []byte {
	t.Helper()
	var todo []byte
	for i, p := range partes {
		if p.Parte != i+1 || p.De != len(partes) || p.Huella != partes[0].Huella || p.Solicitud != partes[0].Solicitud {
			t.Fatalf("parte %d fuera de orden o de otra imagen: %+v", i+1, p)
		}
		if (i == 0) != (p.Tipo != "" && p.Bytes > 0) {
			t.Fatalf("tipo y bytes van solo en la parte 1: %+v", p)
		}
		datos, err := base64.StdEncoding.DecodeString(p.Datos)
		if err != nil || len(datos) > TopeParteImagen {
			t.Fatalf("parte %d: base64 de hasta %d bytes: %d %v", i+1, TopeParteImagen, len(datos), err)
		}
		todo = append(todo, datos...)
	}
	suma := sha256.Sum256(todo)
	if hex.EncodeToString(suma[:]) != partes[0].Huella || len(todo) != partes[0].Bytes {
		t.Fatalf("la huella y los bytes son los de la imagen entera")
	}
	return todo
}

func TestFlujos_ElNodoViajaConElNombreDeSuImagenSinLosBytes(t *testing.T) {
	proyectoConImagen(t, "inicio.png", pngDe(t, imagenDePrueba(40, 30)))
	_, tr, _, _ := bucleDePrueba(t)
	tr.eventos <- telefono("d1", "")
	m := esperarMensajesDeFlujo(t, tr, 1)
	if m[0].Flujo.Nodos[0].Imagen != "inicio.png" {
		t.Fatalf("el nodo dice qué imagen tiene, para pedirla: %+v", m[0].Flujo.Nodos[0])
	}
	for _, e := range tr.Enviados() {
		if e.Evento == EventoImagen {
			t.Fatalf("la imagen viaja solo si el teléfono la pide: %s", e.Payload)
		}
	}
}

func TestImagen_GrandeLlegaAchicadaEnPartesConSuHuella(t *testing.T) {
	_, clave := proyectoConImagen(t, "inicio.png", pngDe(t, imagenDePrueba(2000, 1500)))
	_, tr, _, _ := bucleDePrueba(t)
	tr.eventos <- telefono("d1", "")
	tr.esperar(t, time.Second, "estado")
	tr.eventos <- pedirImagen(clave, "pago", "inicio.png")
	partes := imagenEnviada(t, tr, 2)
	if partes[0].Tipo != "image/jpeg" {
		t.Fatalf("llega como JPEG: %q", partes[0].Tipo)
	}
	datos := armar(t, partes)
	if len(datos) > TopeImagen {
		t.Fatalf("hasta %d bytes: %d", TopeImagen, len(datos))
	}
	img, err := jpeg.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != LadoImagen || b.Dy() != 960 {
		t.Fatalf("1280 px por el lado mayor, sin deformar: %v", b)
	}
}

func TestImagen_UnGifVaConSuPrimerCuadro(t *testing.T) {
	paleta := color.Palette{color.Black, color.White}
	primero, segundo := image.NewPaletted(image.Rect(0, 0, 20, 10), paleta), image.NewPaletted(image.Rect(0, 0, 20, 10), paleta)
	for x := 0; x < 20; x++ {
		for y := 0; y < 10; y++ {
			segundo.SetColorIndex(x, y, 1)
		}
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, &gif.GIF{Image: []*image.Paletted{primero, segundo}, Delay: []int{10, 10}}); err != nil {
		t.Fatal(err)
	}
	_, clave := proyectoConImagen(t, "anima.gif", b.Bytes())
	_, tr, _, _ := bucleDePrueba(t)
	tr.eventos <- telefono("d1", "")
	tr.esperar(t, time.Second, "estado")
	tr.eventos <- pedirImagen(clave, "pago", "anima.gif")
	img, err := jpeg.Decode(bytes.NewReader(armar(t, imagenEnviada(t, tr, 1))))
	if err != nil {
		t.Fatal(err)
	}
	if r, _, _, _ := img.At(10, 5).RGBA(); r > 0x2000 {
		t.Fatalf("va el primer cuadro (negro), no el segundo (blanco): %v", img.At(10, 5))
	}
}

func TestImagen_LoQueNoSePuedeMandarResponde_UnSoloErrorConSuMotivo(t *testing.T) {
	_, clave := proyectoConImagen(t, "inicio.png", []byte("no soy una imagen"))
	casos := []struct{ proyecto, flujo, nombre, error string }{
		{"no-esta", "pago", "inicio.png", ErrorImagenProyecto},
		{clave, "otro", "inicio.png", ErrorImagenFlujo},
		{clave, "pago", "otra.png", ErrorImagenNoExiste},
		{clave, "pago", "inicio.png", ErrorImagenTipo},
	}
	for _, c := range casos {
		_, tr, _, _ := bucleDePrueba(t)
		tr.eventos <- telefono("d1", "")
		tr.esperar(t, time.Second, "estado")
		tr.eventos <- pedirImagen(c.proyecto, c.flujo, c.nombre)
		partes := imagenEnviada(t, tr, 1)
		p := partes[0]
		if len(partes) != 1 || p.De != 0 || p.Error != c.error || p.Datos != "" || p.Solicitud != "sol-img" {
			t.Fatalf("%s/%s/%s: un solo mensaje con de 0 y error %q: %+v", c.proyecto, c.flujo, c.nombre, c.error, partes)
		}
	}
}

func TestImagen_UnaImagenQueNoCabeAunAchicadaEsTope(t *testing.T) {
	if _, err := partesDeImagen(pngDe(t, imagenDePrueba(1280, 1280)), "sol", "p", 1); err != errImagenTope {
		t.Fatalf("ruido de 1280×1280 no cabe en %d bytes ni en la calidad mínima: %v", TopeImagen, err)
	}
}

func TestImagen_SinTelefonoNoSeContesta(t *testing.T) {
	_, clave := proyectoConImagen(t, "inicio.png", pngDe(t, imagenDePrueba(40, 30)))
	_, tr, _, _ := bucleDePrueba(t)
	tr.eventos <- pedirImagen(clave, "pago", "inicio.png")
	time.Sleep(300 * time.Millisecond)
	for _, e := range tr.Enviados() {
		if e.Evento == EventoImagen {
			t.Fatalf("sin un teléfono mirando no se publica nada (inv. 12): %s", e.Payload)
		}
	}
}

// El fixture testdata/imagen_partes.json va a qdd-movile: dos partes de una imagen fija, como las manda el PC. Se
// revisa su forma (no sus bytes, que cambian con el codificador JPEG de Go). QDD_FIXTURE_IMAGEN=1 lo vuelve a escribir.
func TestImagen_FixtureDeDosPartesParaQDDMovil(t *testing.T) {
	ruta := filepath.Join("testdata", "imagen_partes.json")
	if os.Getenv("QDD_FIXTURE_IMAGEN") == "1" {
		partes, err := partesDeImagen(pngDe(t, imagenDePrueba(420, 280)), "fixture-1", "mi-proyecto", VersionProtocolo)
		if err != nil {
			t.Fatal(err)
		}
		datos, _ := json.MarshalIndent(partes, "", "  ")
		if err := os.WriteFile(ruta, append(datos, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	guardado, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var partes []ParteImagen
	if err := json.Unmarshal(guardado, &partes); err != nil {
		t.Fatal(err)
	}
	if len(partes) != 2 || partes[0].Tipo != "image/jpeg" || partes[0].Version != VersionProtocolo {
		t.Fatalf("el fixture trae dos partes JPEG con la versión del protocolo: %d", len(partes))
	}
	img, err := jpeg.Decode(bytes.NewReader(armar(t, partes)))
	if err != nil || img.Bounds().Dx() != 420 {
		t.Fatalf("las dos partes juntas son la imagen: %v", err)
	}
}

// Con imagen_nodo1 en la cabecera del estado, la app pide la imagen solo a un PC que sabe mandarla; con un PC viejo
// muestra «📷 imagen en el PC» de inmediato (acordado con qdd-movile, 2026-12-06).
// contrato: flujo#fb1c46c4
func TestImagen_ElPCDeclaraQueMandaImagenesDeNodos(t *testing.T) {
	e := Armar("v", registro.Registro{}, time.Now(), 3)
	if !slices.Contains(e.Capacidades, CapacidadImagenNodo) || CapacidadImagenNodo != "imagen_nodo1" {
		t.Fatalf("la cabecera del estado declara imagen_nodo1: %v", e.Capacidades)
	}
}
