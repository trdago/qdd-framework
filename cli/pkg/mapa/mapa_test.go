package mapa

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/modules"
)

const (
	aprobar  = "La persona aprueba un pedido desde el teléfono."
	verlo    = "La persona ve el pedido en el panel."
	formato  = "El archivo de la cola es JSON con candado."
	despues  = "La persona descarta un pedido desde el teléfono."
	fichaYML = `id: pedidos
nombre: Pedidos
estado: aprobado
rutas:
    - src/pedidos
objetivo_operativo:
    problema: p
    usuarios: u
    criterio_de_exito: c
objetivo_tecnologico:
    arquitectura: a
    invariantes:
`
)

func escribir(t *testing.T, root, ruta, texto string) {
	t.Helper()
	p := filepath.Join(root, ruta)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(texto), 0o644); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func ficha(invariantes ...string) string {
	texto := fichaYML
	for _, i := range invariantes {
		texto += "        - " + i + "\n"
	}
	return texto
}

func cita(texto string) string { return "pedidos#" + modules.IDInvariante(texto) }

// Un proyecto con la ficha pedidos (tres promesas; solo «aprobar» tiene prueba) y un mapa con dos nodos.
func proyecto(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init", "-q")
	escribir(t, root, ".qdd/project/modules/pedidos.yaml", ficha(aprobar, verlo, formato))
	escribir(t, root, "src/pedidos/pedidos_test.go", "// contrato: "+cita(aprobar)+"\n")
	escribir(t, root, ".qdd/project/flujos/mapa.yaml", `formato: 1
id: mapa
nombre: Mapa de funcionalidades
nodos:
    - id: aprobar
      tipo: resultado
      nombre: La persona aprueba un pedido desde el teléfono
      promesas: [`+cita(aprobar)+`]
      siguen: [ver]
    - id: ver
      tipo: resultado
      nombre: La persona ve sus pedidos
      promesas: [`+cita(verlo)+`, pedidos#00000000]
`)
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "mapa")
	return root
}

// contrato: mapa#ea0d4fc3
func TestNodos_CadaNodoDiceSiSusPromesasTienenPruebaYDondeViven(t *testing.T) {
	root := proyecto(t)
	nodos, hay, err := Nodos(root)
	if err != nil || !hay || len(nodos) != 2 {
		t.Fatalf("%v %v %+v", err, hay, nodos)
	}
	if n := nodos[0]; n.Estado != ConPrueba || len(n.Fichas) != 1 || n.Fichas[0] != "pedidos" || n.Rutas[0] != "src/pedidos" {
		t.Fatalf("aprobar tiene prueba y vive en src/pedidos: %+v", n)
	}
	if n := nodos[0].Promesas[0]; n.Texto != aprobar || len(n.Pruebas) != 1 || n.Pruebas[0] != "src/pedidos/pedidos_test.go:1" {
		t.Fatalf("la promesa trae su texto y dónde se prueba: %+v", n)
	}
	if n := nodos[1]; n.Estado != Desfasado || n.Promesas[1].Existe {
		t.Fatalf("un nodo que cita una promesa que no existe está desfasado, antes que sin prueba: %+v", n)
	}
}

// contrato: mapa#b58ef557
func TestNodos_SinMapaNoHayNadaQueRevisar(t *testing.T) {
	root := t.TempDir()
	nodos, hay, err := Nodos(root)
	if err != nil || hay || len(nodos) != 0 {
		t.Fatalf("%v %v %+v", err, hay, nodos)
	}
	if avisos, err := Revisar(root); err != nil || len(avisos) != 0 {
		t.Fatalf("sin mapa no se avisa nada: %v %+v", err, avisos)
	}
}

// contrato: mapa#5dcd4cfa
func TestRevisar_PromesaNuevaSinMapaYNodoDesfasado(t *testing.T) {
	root := proyecto(t)
	escribir(t, root, ".qdd/project/modules/pedidos.yaml", ficha(aprobar, verlo, formato, despues))
	avisos, err := Revisar(root)
	if err != nil {
		t.Fatal(err)
	}
	var reglas []string
	for _, a := range avisos {
		reglas = append(reglas, a.Regla+" "+a.Cita)
	}
	want := []string{ReglaSinMapa + " " + cita(despues), ReglaDesfasado + " pedidos#00000000"}
	if len(reglas) != 2 || reglas[0] != want[0] || reglas[1] != want[1] {
		t.Fatalf("solo la promesa agregada después del mapa pide nodo («formato» ya estaba): %v", reglas)
	}
}

// contrato: mapa#354e5228
// contrato: mapa#45b1c5fb
func TestNodos_DesdeCuandoSaleDeGit(t *testing.T) {
	root := proyecto(t)
	git(t, root, "tag", "v1.0.0")
	nodos, _, err := Nodos(root)
	if err != nil {
		t.Fatal(err)
	}
	d := nodos[0].Desde
	if len(d.Fecha) != len("2006-01-02") || d.Version != "v1.0.0" {
		t.Fatalf("la promesa llegó en el commit del tag v1.0.0: %+v", d)
	}
	datos, _ := json.Marshal(nodos[0])
	if !strings.Contains(string(datos), `"desde":{"fecha":"`+d.Fecha+`","version":"v1.0.0"}`) {
		t.Fatalf("el JSON del nodo trae desde con fecha y versión: %s", datos)
	}
	sinFecha, _ := json.Marshal(Nodo{ID: "n"})
	if strings.Contains(string(sinFecha), "desde") {
		t.Fatalf("sin origen, desde no sale: %s", sinFecha)
	}
}
