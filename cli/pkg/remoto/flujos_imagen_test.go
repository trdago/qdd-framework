package remoto

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/flujo"
)

// Rule: Prohibido usar 'else'
// Imagen por nodo: cómo viaja la imagen a QDD Móvil se acuerda con qdd-movile (tope de 256 KB del estado, FND-208).
// Hasta entonces el teléfono no recibe el campo: un nombre de archivo que no puede abrir no le sirve.

func TestFlujos_LaImagenDeUnNodoNoViajaAlTelefonoTodavia(t *testing.T) {
	root := proyectoConFlujo(t)
	f, err := flujo.Cargar(root, "pago")
	if err != nil {
		t.Fatal(err)
	}
	f.Nodos[0].Imagen = "inicio.png"
	if err := flujo.Guardar(root, f); err != nil {
		t.Fatal(err)
	}
	_, tr, _, _ := bucleDePrueba(t)
	tr.eventos <- telefono("d1", "")
	esperarMensajesDeFlujo(t, tr, 1)
	for _, e := range tr.Enviados() {
		if e.Evento == "flujo" && strings.Contains(string(e.Payload), "imagen") {
			t.Fatalf("el flujo llega sin la imagen hasta acordarlo con qdd-movile: %s", e.Payload)
		}
	}
}
