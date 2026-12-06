package consola

import (
	"io"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/comprension"
)

// Rule: Prohibido usar 'else'

func preguntaDeMerge(texto string) comprension.Pregunta {
	return comprension.Pregunta{Texto: texto, Alternativas: []string{"Bien", "Mal uno", "Mal dos", "Mal tres"}, Correcta: 0, PorQue: "Porque sí.", Evidencia: "mod-a#aaaaaaaa"}
}

// prepararMergeConPreguntas deja preparadas las preguntas del PR n del proyecto (un punto, la correcta es la 0).
func prepararMergeConPreguntas(t *testing.T, root string, n int) {
	t.Helper()
	home, err := blueprints.Home()
	if err != nil {
		t.Fatal(err)
	}
	r := comprension.Registro{Proyecto: comprension.ClaveDelRepositorio(root), Preparado: enCola, Banco: comprension.Banco{
		PR:     n,
		Relato: comprension.Relato{Que: "Algo nuevo.", Como: "Así.", DecidioSola: "Esto.", Descarto: "Aquello.", SinVerificar: "Nada.", C4: comprension.C4{Nivel: "componentes", Diagrama: "C4Component\nRel(a, b, \"x\")"}},
		Puntos: []comprension.Punto{{Tipo: comprension.TipoNegocio, Principal: preguntaDeMerge("¿Qué?"), Reserva: preguntaDeMerge("¿Y?")}},
	}}
	if err := comprension.Guardar(home, r); err != nil {
		t.Fatal(err)
	}
}

func accionDelPedido(t *testing.T, root string) Accion {
	t.Helper()
	acciones := accionesDePedidos(root)
	if len(acciones) != 1 {
		t.Fatalf("acciones = %+v", acciones)
	}
	return acciones[0]
}

func TestPRDeMerge_ReconoceElPRQueIntegraUnComando(t *testing.T) {
	casos := map[string]int{
		"qdd consola mergear-pr 69":                   69,
		"gh pr merge 70 --merge && git push":          70,
		"qdd consola mergear-pr #71":                  71,
		"gh pr view 72 --json state":                  0,
		"bash publicar.sh":                            0,
		"qdd consola mergear-pr 12 && gh pr merge 13": 12,
	}
	for comando, n := range casos {
		if got := PRDeMerge(comando); got != n {
			t.Errorf("%q: %d, se esperaba %d", comando, got, n)
		}
	}
}

// contrato: comprension#45b60480
func TestComprension_UnMergeConPreguntasSinResponderNoSeConfirma(t *testing.T) {
	root := proyectoConCola(t)
	prepararMergeConPreguntas(t, root, 69)
	colaCon(t, root, Pedido{Comando: ComandoMergearPR(69), Motivo: "Integrar #69", Estado: EstadoPendiente})

	a := accionDelPedido(t, root)
	if a.Tecla != "" || !strings.Contains(a.Bloqueo, "Antes de integrar") || a.Comprension == nil || a.Comprension.Paso != comprension.PasoRelato {
		t.Fatalf("acción = tecla %q, bloqueo %q, comprensión %+v", a.Tecla, a.Bloqueo, a.Comprension)
	}
	if _, err := aceptar(root, a.pedido, "", enCola); err == nil || !strings.Contains(err.Error(), "Antes de integrar") {
		t.Fatalf("aceptó un merge con las preguntas sin responder: %v", err)
	}
}

// contrato: comprension#45b60480
func TestComprension_RespondidasBienElMergeSeConfirma(t *testing.T) {
	root := proyectoConCola(t)
	prepararMergeConPreguntas(t, root, 69)
	colaCon(t, root, Pedido{Comando: ComandoMergearPR(69), Motivo: "Integrar #69", Estado: EstadoPendiente})
	id := prefijoPedido + accionDelPedido(t, root).pedido

	if _, err := ResponderComprension(root, id, "0", comprension.DispositivoPanel, enCola); err == nil {
		t.Fatal("respondió antes de leer el relato")
	}
	if _, err := ResponderComprension(root, id, ResponderLeido, comprension.DispositivoPanel, enCola); err != nil {
		t.Fatal(err)
	}
	v, err := ResponderComprension(root, id, "0", comprension.DispositivoPanel, enCola)
	if err != nil || v.Anterior == nil || !v.Anterior.Correcta || v.Paso != comprension.PasoEntendido {
		t.Fatalf("vista = %+v, err = %v", v, err)
	}

	a := accionDelPedido(t, root)
	if a.Tecla == "" || a.Bloqueo != "" || a.Comprension.Constancia != "Entendido: 1 de 1" {
		t.Fatalf("acción = tecla %q, bloqueo %q, comprensión %+v", a.Tecla, a.Bloqueo, a.Comprension)
	}
	if _, err := aceptar(root, a.pedido, "", enCola); err != nil {
		t.Fatal(err)
	}
}

// contrato: comprension#d5737e7f
func TestComprension_ElModoGoalNoRespondeNiLanzaElMerge(t *testing.T) {
	root := proyectoConCola(t)
	prepararMergeConPreguntas(t, root, 69)
	colaCon(t, root, Pedido{Comando: ComandoMergearPR(69), Motivo: "Integrar #69", Estado: EstadoPendiente})
	id := prefijoPedido + accionDelPedido(t, root).pedido

	if _, err := ResponderComprension(root, id, ResponderLeido, LugarGoal, enCola); err == nil {
		t.Fatal("el modo goal leyó el relato")
	}
	if elegidas, _ := correrPedidos(root, "qdd-que-no-existe", "", enCola); len(elegidas) != 0 {
		t.Fatalf("goal eligió el merge: %+v", elegidas)
	}
	if p := Pedidos(root)[0]; p.Estado != EstadoPendiente {
		t.Fatalf("el merge quedó %s", p.Estado)
	}
}

func TestComprension_UnPedidoQueNoEsMergeNoSeResponde(t *testing.T) {
	root := proyectoConCola(t)
	colaCon(t, root, Pedido{Comando: "bash publicar.sh", Motivo: "Publicar", Estado: EstadoPendiente})
	id := prefijoPedido + accionDelPedido(t, root).pedido
	if _, err := ResponderComprension(root, id, ResponderLeido, comprension.DispositivoPanel, enCola); err == nil {
		t.Fatal("respondió preguntas de un pedido que no integra un PR")
	}
	if a := accionDelPedido(t, root); a.Comprension != nil || a.Tecla == "" {
		t.Fatalf("un pedido sin preguntas cambió: %+v", a)
	}
}

func ghDeMerge(llamadas *[]string) gh {
	return func(dir string, args ...string) ([]byte, error) {
		*llamadas = append(*llamadas, strings.Join(args, " "))
		if args[1] == "view" {
			return []byte(`{"state":"OPEN","isDraft":false,"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`), nil
		}
		return nil, nil
	}
}

// contrato: comprension#45b60480
func TestMergearPR_ConPreguntasSinResponderEsTodaviaNo(t *testing.T) {
	root := proyectoConCola(t)
	prepararMergeConPreguntas(t, root, 69)
	var llamadas []string
	var salida strings.Builder
	if codigo := mergearPRCon(ghDeMerge(&llamadas), root, 69, &salida); codigo != CodigoTodaviaNo || len(llamadas) > 1 {
		t.Fatalf("código %d, llamadas %v: %s", codigo, llamadas, salida.String())
	}
}

func TestMergearPR_EntendidoLlevaElRelatoAlCommitDeMerge(t *testing.T) {
	root := proyectoConCola(t)
	prepararMergeConPreguntas(t, root, 69)
	colaCon(t, root, Pedido{Comando: ComandoMergearPR(69), Motivo: "Integrar #69", Estado: EstadoPendiente})
	id := prefijoPedido + accionDelPedido(t, root).pedido
	ResponderComprension(root, id, ResponderLeido, comprension.DispositivoPanel, enCola)
	ResponderComprension(root, id, "0", comprension.DispositivoPanel, enCola)

	var llamadas []string
	if codigo := mergearPRCon(ghDeMerge(&llamadas), root, 69, io.Discard); codigo != 0 {
		t.Fatalf("código %d: %v", codigo, llamadas)
	}
	merge := llamadas[len(llamadas)-1]
	for _, parte := range []string{"pr merge 69 --merge --body", "Entendido: 1 de 1", "Algo nuevo.", "```mermaid", "Lo que no se pudo verificar"} {
		if !strings.Contains(merge, parte) {
			t.Fatalf("el merge no lleva %q: %s", parte, merge)
		}
	}
}
