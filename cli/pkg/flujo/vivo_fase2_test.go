package flujo

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// Fase 2 de MEJ-039 (pedido de la persona, 2026-11-07): ver en vivo, sobre el nodo, la corrida de qdd-human. Mientras la IA
// corre la prueba anota cada paso con qdd flujo item avance; el nodo lo dibuja («▶ paso») y el panel lo ve porque el
// avance entra en la huella. Vive fuera del YAML versionado: un paso no es un cambio del flujo. La marca final lo borra.

func idDelFlujo(t *testing.T, root string) string {
	t.Helper()
	l := Listar(root, func(string) string { return "" })
	if len(l) != 1 {
		t.Fatalf("se esperaba un flujo: %+v", l)
	}
	return l[0].ID
}

func TestAvance_ElNodoDibujaElPasoEnCurso(t *testing.T) {
	root := conPruebaEnB(t)
	id := idDelFlujo(t, root)
	if err := AnotarAvance(root, id, "b", "i1", "abre el carrito", ".qdd/evidence/run_2/03.png", ahoraDePrueba); err != nil {
		t.Fatal(err)
	}
	f, err := Cargar(root, id)
	if err != nil {
		t.Fatal(err)
	}
	enVivo := EnVivo(root, id, ahoraDePrueba.Add(time.Minute))
	lineas, _ := DibujarConOpciones(f, 60, func(string) string { return "" }, Opciones{EnVivo: enVivo})
	dibujo := strings.Join(lineas, "\n")
	if !strings.Contains(dibujo, "▶") || !strings.Contains(dibujo, "abre el carrito") {
		t.Fatalf("el nodo b dibuja el paso en curso:\n%s", dibujo)
	}
	sinVivo, _ := DibujarConOpciones(f, 60, func(string) string { return "" }, Opciones{})
	if strings.Contains(strings.Join(sinVivo, "\n"), "▶") {
		t.Fatal("sin avance, el nodo no dibuja nada en curso")
	}
}

func TestAvance_CambiaLaHuellaParaQueElPanelLoVea(t *testing.T) {
	root := conPruebaEnB(t)
	id := idDelFlujo(t, root)
	antes := Listar(root, func(string) string { return "" })[0].Huella
	if err := AnotarAvance(root, id, "b", "i1", "abre el carrito", "", ahoraDePrueba); err != nil {
		t.Fatal(err)
	}
	if despues := Listar(root, func(string) string { return "" })[0].Huella; despues == antes {
		t.Fatal("un paso nuevo cambia la huella del flujo: si no, el panel no lo redibuja")
	}
}

func TestAvance_NoTocaElFlujoVersionado(t *testing.T) {
	root := conPruebaEnB(t)
	id := idDelFlujo(t, root)
	antes, _ := os.ReadFile(ruta(root, id))
	if err := AnotarAvance(root, id, "b", "i1", "abre el carrito", "", ahoraDePrueba); err != nil {
		t.Fatal(err)
	}
	despues, _ := os.ReadFile(ruta(root, id))
	if string(antes) != string(despues) {
		t.Fatal("un paso de la corrida no es un cambio del flujo: no toca su YAML ni su historial")
	}
}

func TestAvance_LaMarcaFinalLoBorra(t *testing.T) {
	root := conPruebaEnB(t)
	id := idDelFlujo(t, root)
	if err := AnotarAvance(root, id, "b", "i1", "abre el carrito", "", ahoraDePrueba); err != nil {
		t.Fatal(err)
	}
	TerminarAvance(root, id, "b", "i1")
	if len(EnVivo(root, id, ahoraDePrueba)) != 0 {
		t.Fatal("al marcar la prueba, el nodo deja de mostrarla en curso")
	}
}

func TestAvance_SinNoticiasSeVeViejo(t *testing.T) {
	root := conPruebaEnB(t)
	id := idDelFlujo(t, root)
	if err := AnotarAvance(root, id, "b", "i1", "abre el carrito", "", ahoraDePrueba); err != nil {
		t.Fatal(err)
	}
	texto := EnVivo(root, id, ahoraDePrueba.Add(VigenciaAvance+time.Minute))["b"]
	if strings.Contains(texto, "▶") || !strings.Contains(texto, "sin noticias") {
		t.Fatalf("un avance sin noticias por más de %s no se muestra como si corriera: %q", VigenciaAvance, texto)
	}
}

func TestAvance_RechazaLoQueNoEsUnaPruebaDelNodo(t *testing.T) {
	root := conPruebaEnB(t)
	id := idDelFlujo(t, root)
	editar(t, root, DeIA, AgregarItem("b", ItemNota, "una nota", ahoraDePrueba))
	casos := map[string][4]string{
		"nodo que no existe": {"z", "i1", "paso", ""},
		"ítem que no existe": {"b", "i9", "paso", ""},
		"una nota":           {"b", "i2", "paso", ""},
		"paso vacío":         {"b", "i1", "  ", ""},
		"paso muy largo":     {"b", "i1", strings.Repeat("x", maxPasoAvance+1), ""},
		"captura fuera":      {"b", "i1", "paso", "../afuera.png"},
	}
	for nombre, c := range casos {
		if err := AnotarAvance(root, id, c[0], c[1], c[2], c[3], ahoraDePrueba); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
}
