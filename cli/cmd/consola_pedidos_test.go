package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/qdd-framework/qdd/pkg/consola"
)

// Rule: Prohibido usar 'else'

func TestConsolaPedir_UnArgumentoConEspaciosLlegaEntero_FND212(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	var salida, errores bytes.Buffer
	args := []string{"git", "-c", "credential.helper=!gh auth git-credential", "push"}
	if codigo := consolaPedir(root, "Push con gh", "", consola.Orden{}, args, &salida, &errores); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, errores.String())
	}
	if got, want := consola.Pedidos(root)[0].Comando, consola.ComandoDeArgs(args, runtime.GOOS); got != want || got == strings.Join(args, " ") {
		t.Fatalf("el argumento con espacios queda citado para la shell: %q (want %q)", got, want)
	}
}

var ahoraPrueba = time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)

func TestConsolaPedir_DejaElComandoEnElPanel_CCC_C17(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	var salida, errores bytes.Buffer
	if codigo := consolaPedir(root, "Publicar v2.5.1", "", consola.Orden{}, []string{"git", "push", "origin", "v2.5.1"}, &salida, &errores); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, errores.String())
	}
	cola := consola.Pedidos(root)
	if len(cola) != 1 || cola[0].Comando != "git push origin v2.5.1" {
		t.Fatalf("los argumentos forman el comando: %+v", cola)
	}
	if !strings.Contains(salida.String(), "panel") || !strings.Contains(salida.String(), "tecla a") {
		t.Fatalf("la salida dice que quedó en el panel y con qué tecla: %q", salida.String())
	}
	if codigo := consolaPedir(root, "", "", consola.Orden{}, []string{"ls"}, &salida, &errores); codigo != 1 || !strings.Contains(errores.String(), "motivo") {
		t.Fatalf("sin motivo se rechaza: %d %q", codigo, errores.String())
	}
}

// contrato: estado#fc9c5b05
func TestConsolaAccion_UnPedidoSinConfirmarNoCorre_CCC_C18(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	p, err := consola.Pedir(root, "exit 0", "m", "", ahoraPrueba)
	if err != nil {
		t.Fatal(err)
	}
	var salida, errores bytes.Buffer
	if codigo := consolaAccion(root, "pedido:"+p.ID, false, "", &salida, &errores); codigo != 1 || !strings.Contains(errores.String(), "--confirmado") {
		t.Fatalf("un pedido no corre sin --confirmado: %d %q", codigo, errores.String())
	}
	if len(consola.Pedidos(root)) != 1 {
		t.Fatal("el pedido sigue en la cola")
	}
	if codigo := consolaAccion(root, "pedido:"+p.ID, true, "", &salida, &errores); codigo != 0 || esperarFin(t, root, p.ID).Estado != consola.EstadoHecho {
		t.Fatalf("confirmado corre (aparte, FND-089) y queda hecho: %d %q", codigo, salida.String())
	}
	salida.Reset()
	errores.Reset()
	if codigo := consolaAccion(root, "pedido:"+p.ID, true, "", &salida, &errores); codigo == 0 {
		t.Fatalf("FND-070: un pedido hecho no se acepta dos veces: %q %q", salida.String(), errores.String())
	}
}

func TestConsolaPedirTool_NuncaEjecutaYDiceQueEsperaALaPersona_CCC_C17(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".qdd"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	root, _ = os.Getwd()
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"comando": "echo hola > marca.txt", "motivo": "Probar que escribe un archivo de marca"}
	res, err := handleConsolaPedirTool(context.Background(), req)
	if err != nil || res.IsError {
		t.Fatalf("%v %+v", err, res)
	}
	texto := res.Content[0].(mcp.TextContent).Text
	if !strings.Contains(texto, "persona") || !strings.Contains(texto, "No lo ejecutes") {
		t.Fatalf("la respuesta le dice a la IA que espere a la persona: %q", texto)
	}
	if cola := consola.Pedidos(root); len(cola) != 1 || cola[0].Carpeta != root {
		t.Fatalf("queda en la cola del proyecto, sin ejecutarse: %+v", cola)
	}
}

func TestConsolaPedidos_ListaCadaPedidoConSuEstado(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	hecho, _ := consola.Pedir(root, "exit 0", "Ya hecho", "", ahoraPrueba)
	consola.Pedir(root, "exit 0; echo", "Por hacer", "", ahoraPrueba)
	var salida, errores bytes.Buffer
	consolaAccion(root, "pedido:"+hecho.ID, true, "", &salida, &errores)
	esperarFin(t, root, hecho.ID)
	salida.Reset()
	listarPedidos(root, &salida)
	texto := salida.String()
	if !strings.Contains(texto, "[✓] Ya hecho · hecho") || !strings.Contains(texto, "[b] Por hacer · pendiente") {
		t.Fatalf("cada pedido dice su tecla (o ✓) y su estado: %q", texto)
	}
	salida.Reset()
	listarPedidos(t.TempDir(), &salida)
	if !strings.Contains(salida.String(), "No hay comandos") {
		t.Fatalf("sin pedidos lo dice: %q", salida.String())
	}
}

// FND-080: el orden se da al pedir (--despues/--antes, o despues/antes en la tool) y se ve en la lista.
func TestConsolaPedir_ConOrdenDiceQueEsperaYLaListaLoMuestra_FND080(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	var salida, errores bytes.Buffer
	consolaPedir(root, "Tag v2.7.0", "", consola.Orden{}, []string{"exit", "0"}, &salida, &errores)
	salida.Reset()
	if codigo := consolaPedir(root, "Merge #14", "", consola.Orden{Despues: []string{"a"}}, []string{"exit", "0;", "echo"}, &salida, &errores); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, errores.String())
	}
	if !strings.Contains(salida.String(), "tecla b") || !strings.Contains(salida.String(), "espera a [a]") {
		t.Fatalf("la salida dice su tecla y qué espera: %q", salida.String())
	}
	salida.Reset()
	listarPedidos(root, &salida)
	if !strings.Contains(salida.String(), "[b] Merge #14 · espera a [a]") {
		t.Fatalf("la lista dice qué espera: %q", salida.String())
	}
	if codigo := consolaPedir(root, "Otro", "", consola.Orden{Despues: []string{"z"}}, []string{"ls"}, &salida, &errores); codigo != 1 || !strings.Contains(errores.String(), "'z'") {
		t.Fatalf("una referencia que no está se rechaza: %d %q", codigo, errores.String())
	}
}

func TestConsolaPedirTool_AceptaDespuesYAntes_FND080(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	t.Chdir(root)
	root, _ = os.Getwd()
	consola.Pedir(root, "exit 0", "Merge #14", "", ahoraPrueba)
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"comando": "exit 0; echo", "motivo": "Publicar la versión con el arreglo (v2.6.1)", "antes": "a"}
	res, err := handleConsolaPedirTool(context.Background(), req)
	if err != nil || res.IsError {
		t.Fatalf("%v %+v", err, res)
	}
	cola := consola.Pedidos(root)
	if len(cola) != 2 || cola[0].Motivo != "Publicar la versión con el arreglo (v2.6.1)" {
		t.Fatalf("lo que va antes queda primero en la cola: %+v", cola)
	}
	req.Params.Arguments = map[string]any{"comando": "ls", "motivo": "Listar los archivos del proyecto", "despues": "a, z"}
	if res, _ := handleConsolaPedirTool(context.Background(), req); !res.IsError {
		t.Fatal("una referencia que no está se rechaza")
	}
}

// FND-081: si el comando corre en otro proyecto, la salida dice en qué panel quedó.
func TestConsolaPedir_DiceEnQuePanelQuedo_FND081(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root, otro := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(root, ".qdd"), 0755)
	os.MkdirAll(filepath.Join(otro, ".qdd"), 0755)
	var salida, errores bytes.Buffer
	if codigo := consolaPedir(root, "Mergear", otro, consola.Orden{}, []string{"exit", "0"}, &salida, &errores); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, errores.String())
	}
	if !strings.Contains(salida.String(), "tecla a") || !strings.Contains(salida.String(), "panel de "+filepath.Base(otro)) {
		t.Fatalf("la salida dice su tecla y el panel del otro proyecto: %q", salida.String())
	}
}

// esperarFin espera a que un pedido lanzado aparte (FND-089) termine: hecho o con falla.
func esperarFin(t *testing.T, root, id string) consola.Pedido {
	t.Helper()
	tope := time.Now().Add(10 * time.Second)
	for time.Now().Before(tope) {
		for _, p := range consola.Pedidos(root) {
			if p.ID == id && (p.Estado == consola.EstadoHecho || p.Estado == consola.EstadoFallo) {
				return p
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("el pedido %s no terminó: %+v", id, consola.Pedidos(root))
	return consola.Pedido{}
}

// Pedido del usuario (2026-10-31): un pedido cuya tarea siguió cambiando sale del panel; la lista dice por qué y que
// hay que pedirlo de nuevo.
func TestConsolaPedidos_UnRetiradoDiceQuePidasDeNuevo(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	ruta := filepath.Join(root, ".qdd", "project", "estado.yaml")
	os.MkdirAll(filepath.Dir(ruta), 0o755)
	os.WriteFile(ruta, []byte("formato: 1\netapas: [Código]\nfrentes:\n  - {id: barra, nombre: Barra, estado: abierto, celdas: {Código: {estado: \"⏳\", bloqueo: b, de_quien: c}}}\n"), 0o644)
	var salida, errores bytes.Buffer
	if codigo := consolaPedir(root, "Publicar", "", consola.Orden{Tarea: "barra"}, []string{"git", "push"}, &salida, &errores); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, errores.String())
	}
	consola.MarcarCiclo(root, "auto", time.Now())
	os.WriteFile(ruta, []byte("formato: 1\netapas: [Código]\nfrentes:\n  - {id: barra, nombre: Barra, estado: abierto, celdas: {Código: {estado: \"✅\", evidencia: commit b2}}}\n"), 0o644)
	salida.Reset()
	listarPedidos(root, &salida)
	if !strings.Contains(salida.String(), "retirado") || !strings.Contains(salida.String(), "barra") || !strings.Contains(salida.String(), "pídelo de nuevo") {
		t.Fatalf("la lista dice que salió del panel y qué hacer: %q", salida.String())
	}
}

// Sincronía panel–chat (2026-11-01): la persona resolvió en el chat lo que el panel esperaba; la IA lo refleja.
func TestConsolaPedirTool_ResueltoEnElChat(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	t.Chdir(root)
	root, _ = os.Getwd()
	merge, _ := consola.Pedir(root, "exit 0 # merge", "Merge #7", "", ahoraPrueba)
	tag, _ := consola.Pedir(root, "exit 0 # tag", "Tag v1", "", ahoraPrueba)
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"resuelto": merge.Tecla, "hecho": true}
	if res, err := handleConsolaPedirTool(context.Background(), req); err != nil || res.IsError {
		t.Fatalf("hecho por la persona: %v %+v", err, res)
	}
	req.Params.Arguments = map[string]any{"resuelto": tag.Tecla}
	if res, err := handleConsolaPedirTool(context.Background(), req); err != nil || res.IsError {
		t.Fatalf("ya no va: %v %+v", err, res)
	}
	cola := consola.Pedidos(root)
	if len(cola) != 1 || cola[0].ID != merge.ID || cola[0].Estado != consola.EstadoHecho {
		t.Fatalf("el merge queda hecho y el tag sale: %+v", cola)
	}
	req.Params.Arguments = map[string]any{"motivo": "sin comando"}
	if res, _ := handleConsolaPedirTool(context.Background(), req); !res.IsError {
		t.Fatal("sin comando ni resuelto es error")
	}
}

// Aviso al chat (pedido del usuario, 2026-11-02): el panel dice su sesión al confirmar y reclama el aviso una vez.
// contrato: estado#0034d69c
func TestConsolaAvisado_LaSesionQueConfirmoLoReclamaUnaSolaVez(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	p, err := consola.Pedir(root, "echo publicado", "Publicar", "", ahoraPrueba)
	if err != nil {
		t.Fatal(err)
	}
	var salida, errores bytes.Buffer
	if codigo := consolaAccion(root, "pedido:"+p.ID, true, "sesion-1", &salida, &errores); codigo != 0 || esperarFin(t, root, p.ID).Estado != consola.EstadoHecho {
		t.Fatalf("confirmado corre: %d %q", codigo, errores.String())
	}
	var aviso bytes.Buffer
	if codigo := consolaAvisado(root, "pedido:"+p.ID, "sesion-2", &aviso, &errores); codigo != 1 {
		t.Fatal("otra sesión no lo reclama")
	}
	if codigo := consolaAvisado(root, "pedido:"+p.ID, "sesion-1", &aviso, &errores); codigo != 0 {
		t.Fatalf("la que lo confirmó, sí: %q", errores.String())
	}
	if !strings.Contains(aviso.String(), "terminó bien") || !strings.Contains(aviso.String(), "publicado") {
		t.Fatalf("y recibe el mensaje del estado que reclamó (FND-187): %q", aviso.String())
	}
	if codigo := consolaAvisado(root, "pedido:"+p.ID, "sesion-1", &aviso, &errores); codigo != 1 {
		t.Fatal("una sola vez")
	}
}

// MEJ-054: la salida de un pedido terminado solo se veía en el archivo de la cola. 'qdd consola pedidos --salida <id o
// tecla>' la muestra, también la de uno hecho o fallido cuya tecla ya quedó libre.
func TestConsolaPedidos_SalidaDeUnPedidoPorSuTecla_MEJ054(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	fallo, _ := consola.Pedir(root, "echo se cayó el push; exit 3", "Push", "", ahoraPrueba)
	var salida, errores bytes.Buffer
	consolaAccion(root, "pedido:"+fallo.ID, true, "", &salida, &errores)
	esperarFin(t, root, fallo.ID)
	salida.Reset()
	if codigo := salidaDePedido(root, fallo.Tecla, &salida, &errores); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, errores.String())
	}
	if !strings.Contains(salida.String(), "Push · falló (código 3)") || !strings.Contains(salida.String(), "se cayó el push") {
		t.Fatalf("dice cómo terminó y su salida: %q", salida.String())
	}
	if codigo := salidaDePedido(root, "z", &salida, &errores); codigo != 1 {
		t.Fatalf("una referencia que no está es un error: %d", codigo)
	}
}

// Aprobaciones entendibles por sí solas: la tool no deja en el panel un motivo hecho solo de códigos.
func TestConsolaPedirTool_UnMotivoSoloDeCodigosSeRechaza(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	t.Chdir(root)
	root, _ = os.Getwd()
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"comando": "gh pr merge 253", "motivo": "rc.69 (FND-202) #253 → tag → npm"}
	res, err := handleConsolaPedirTool(context.Background(), req)
	if err != nil || !res.IsError || !strings.Contains(res.Content[0].(mcp.TextContent).Text, "qué hace ni para qué") {
		t.Fatalf("%v %+v", err, res)
	}
	if cola := consola.Pedidos(root); len(cola) != 0 {
		t.Fatalf("quedó en la cola: %+v", cola)
	}
}
