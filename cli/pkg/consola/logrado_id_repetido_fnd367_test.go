package consola

import (
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// FND-367 (reporte de qdd-movile, 2026-12-06): Logrado dejó de anotar los pedidos del panel. Los pedidos se numeran
// desde 1 cada vez que la cola se vacía, y lo logrado descartaba por repetido todo pedido cuyo número ya estaba
// anotado en los últimos 14 días: en qdd-movile la 150 y la 151 terminaron bien y el teléfono no las mostró.
func TestLogrado_UnPedidoConElMismoNumeroQueUnoViejoTambienQueda(t *testing.T) {
	root := proyectoConCola(t)
	viejo := mustPedir(t, root, "echo 146", "Subir la 146 a la prueba interna", "")
	terminar(root, viejo.ID, 0, "listo", false)
	despues := time.Now().Add(VidaHecho + time.Hour)
	nuevo, err := Pedir(root, "echo 150", "Subir la 150 a la prueba interna", "", despues)
	if err != nil {
		t.Fatal(err)
	}
	if nuevo.ID != viejo.ID {
		t.Fatalf("la prueba necesita que la cola vacía vuelva a numerar desde %s: salió %s", viejo.ID, nuevo.ID)
	}
	terminar(root, nuevo.ID, 0, "listo", false)
	titulos := map[string]bool{}
	for _, l := range Logrado(root, despues.Add(time.Hour)) {
		titulos[l.Titulo] = l.Tipo == LogroPedido && l.Origen == OrigenPanel
	}
	if !titulos["Subir la 146 a la prueba interna"] || !titulos["Subir la 150 a la prueba interna"] {
		t.Fatalf("los dos pedidos van en lo logrado aunque compartan número: %v", titulos)
	}
}
