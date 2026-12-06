package remoto

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/remoto/registro"
)

// Rule: Prohibido usar 'else'
// RFC 0028, fase 3 (la persona, 2026-12-05: «todo en tu panel no lo puedo aceptar» desde el teléfono): el relato y las
// preguntas de un merge viajan al teléfono con la acción del pedido, y la respuesta vuelve como la acción
// comprender:<pedido>:<leido|índice>, que cuenta como un clic de la persona. Lo que se muestra nunca trae la correcta.

func pedidoDeMergeConPreguntas(t *testing.T) (string, string, consola.Pedido) {
	t.Helper()
	homeTemporal(t)
	root := proyecto(t, "web", true)
	registro.Anotar(root, time.Now())
	clave, _ := registro.ClaveDe(root)
	home, err := blueprints.Home()
	if err != nil {
		t.Fatal(err)
	}
	pregunta := func(texto string) comprension.Pregunta {
		return comprension.Pregunta{Texto: texto, Alternativas: []string{"Bien", "Mal uno", "Mal dos", "Mal tres"}, Correcta: 0, PorQue: "Porque sí.", Evidencia: "mod-a#aaaaaaaa"}
	}
	r := comprension.Registro{Proyecto: comprension.ClaveDelRepositorio(root), Preparado: time.Now(), Banco: comprension.Banco{
		PR:     69,
		Relato: comprension.Relato{Que: "Algo nuevo.", Como: "Así.", DecidioSola: "Esto.", Descarto: "Aquello.", SinVerificar: "Nada.", C4: comprension.C4{Nivel: "componentes", Diagrama: "C4Component\nRel(a, b, \"x\")"}},
		Puntos: []comprension.Punto{{Tipo: comprension.TipoNegocio, Principal: pregunta("¿Qué pasa?"), Reserva: pregunta("¿Y ahora?")}},
	}}
	if err := comprension.Guardar(home, r); err != nil {
		t.Fatal(err)
	}
	p, err := consola.Pedir(root, consola.ComandoMergearPR(69), "Integrar #69", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return root, clave, p
}

// final espera la respuesta que cierra la acción (la primera dice «recibida»).
func final(t *testing.T, tr *transporteFalso) AccionEstado {
	t.Helper()
	got := estadoDe(t, tr, time.Second)
	for got.Estado == EstadoRecibida {
		got = estadoDe(t, tr, time.Second)
	}
	return got
}

// contrato: comprension#d5737e7f
func TestComprension_ElTelefonoRecibeElRelatoYResponde(t *testing.T) {
	root, clave, p := pedidoDeMergeConPreguntas(t)
	_, tr, _ := bucleConFirma(t)
	tr.eventos <- telefonoCon("d1", CapacidadComprension)
	e := tr.esperar(t, time.Second, "estado")
	if !strings.Contains(string(e.Payload), "Algo nuevo.") || !strings.Contains(string(e.Payload), `"comprension"`) {
		t.Fatalf("el pedido llega al teléfono con su relato: %s", e.Payload)
	}
	mandarAccion(tr, firmada("sol-l", clave, prefijoComprender+"pedido:"+p.ID+":leido", "d1", ahoraEn()))
	if got := final(t, tr); got.Estado != EstadoHecha {
		t.Fatalf("leer el relato desde el teléfono: %+v", got)
	}
	mandarAccion(tr, firmada("sol-p", clave, prefijoComprender+"pedido:"+p.ID+":0", "d1", ahoraEn()))
	if got := final(t, tr); got.Estado != EstadoHecha {
		t.Fatalf("responder desde el teléfono: %+v", got)
	}
	home, _ := blueprints.Home()
	r, err := comprension.Cargar(home, comprension.ClaveDelRepositorio(root), 69)
	if err != nil || !r.Entendido() {
		t.Fatalf("respondido bien desde el teléfono, el PR queda entendido: %+v %v", r.Respuestas, err)
	}
	if len(r.Respuestas) == 0 || r.Respuestas[0].Dispositivo != comprension.DispositivoTelefono {
		t.Fatalf("la respuesta dice que vino del teléfono: %+v", r.Respuestas)
	}
}

func TestComprension_UnaEleccionRaraSeRechazaSinTocarNada(t *testing.T) {
	root, clave, p := pedidoDeMergeConPreguntas(t)
	_, tr, _ := bucleConFirma(t)
	tr.eventos <- telefonoCon("d1", CapacidadComprension)
	tr.esperar(t, time.Second, "estado")
	mandarAccion(tr, firmada("sol-x", clave, prefijoComprender+"pedido:"+p.ID+":7", "d1", ahoraEn()))
	if got := final(t, tr); got.Estado != EstadoRechazada {
		t.Fatalf("sin leer el relato, una respuesta se rechaza: %+v", got)
	}
	home, _ := blueprints.Home()
	if r, _ := comprension.Cargar(home, comprension.ClaveDelRepositorio(root), 69); r.RelatoLeido != nil || len(r.Respuestas) != 0 {
		t.Fatalf("lo rechazado no anota nada: %+v", r)
	}
}

// La tarjeta (2026-12-06) trae antes, ahora y para qué, que escribe la IA: al teléfono viajan ocultados como el resto.
func TestComprension_LaTarjetaViajaOcultadaAlTelefono(t *testing.T) {
	v := &comprension.Vista{Pregunta: &comprension.VistaPregunta{
		Espero: comprension.EsperoDeTi, Antes: "antes " + tokenDePrueba, Ahora: "ahora " + tokenDePrueba, ParaQue: "para " + tokenDePrueba,
		Texto: "¿Qué cambia?", Alternativas: []string{"a", "b", "c", "d"},
	}}
	p := ocultarComprension(nil, v).Pregunta
	for nombre, texto := range map[string]string{"antes": p.Antes, "ahora": p.Ahora, "para qué": p.ParaQue} {
		if strings.Contains(texto, tokenDePrueba) || !strings.Contains(texto, Oculto) {
			t.Fatalf("«%s» viaja ocultado al teléfono: %q", nombre, texto)
		}
	}
	if p.Espero != comprension.EsperoDeTi {
		t.Fatalf("«Qué espero de ti» lo pone qdd y viaja igual: %q", p.Espero)
	}
}

// contrato: comprension#a487a0d6
// Acordado con qdd-movile (2026-12-06): la tarjeta viaja solo si algún teléfono declara comprension1 en su presence.
// Una app vieja no sabe responderla: ve el merge bloqueado, con el motivo, y la tarjeta queda para el panel del PC.
func TestComprension_SinLaCapacidadLaTarjetaNoViajaYElMergeVaBloqueado(t *testing.T) {
	pedidoDeMergeConPreguntas(t)
	_, tr, _ := bucleConFirma(t)
	tr.eventos <- telefono("d1", "")
	e := tr.esperar(t, time.Second, "estado")
	if strings.Contains(string(e.Payload), `"comprension"`) || strings.Contains(string(e.Payload), "Algo nuevo.") {
		t.Fatalf("sin comprension1 la tarjeta no viaja: %s", e.Payload)
	}
	if !strings.Contains(string(e.Payload), "responde su tarjeta") {
		t.Fatalf("el merge viaja bloqueado, con el motivo legible: %s", e.Payload)
	}
	if !slices.Contains(CapacidadesPC, CapacidadComprension) {
		t.Fatalf("el PC declara que sabe recibir comprender: %v", CapacidadesPC)
	}
}

// Una app vieja que aprieta «Sí» en un merge con la tarjeta sin responder recibe un rechazo con el motivo, y el pedido
// sigue esperando: no queda colgado ni cuenta como fallo.
func TestComprension_UnTelefonoViejoQueApruebaElMergeRecibeUnRechazoLegible(t *testing.T) {
	root, clave, p := pedidoDeMergeConPreguntas(t)
	_, tr, _ := bucleConFirma(t)
	tr.eventos <- telefono("d1", "")
	tr.esperar(t, time.Second, "estado")
	mandarAccion(tr, firmada("sol-si", clave, "pedido:"+p.ID, "d1", ahoraEn()))
	got := final(t, tr)
	if got.Estado != EstadoRechazada || !strings.Contains(got.Resultado, "responde su tarjeta") {
		t.Fatalf("el «Sí» de una app vieja se rechaza con el motivo: %+v", got)
	}
	if q, ok := pedidoDe(root, p.ID); !ok || !q.Ejecutable() {
		t.Fatalf("el pedido sigue esperando a la persona: %+v", q)
	}
}

// Solo un merge pendiente o armado lleva la tarjeta: el relato y la explicación pesan, y uno hecho ya no se responde.
func TestComprension_SoloUnMergePendienteLlevaLaTarjeta(t *testing.T) {
	v := &comprension.Vista{Relato: comprension.Relato{Que: "Algo."}}
	acciones := []consola.Accion{
		{ID: "pedido:1", Tipo: consola.TipoPedido, Estado: consola.EstadoPendiente, Comprension: v},
		{ID: "pedido:2", Tipo: consola.TipoPedido, Estado: consola.EstadoArmado, Comprension: v},
		{ID: "pedido:3", Tipo: consola.TipoPedido, Estado: consola.EstadoHecho, Comprension: v},
		{ID: "pedido:4", Tipo: consola.TipoPedido, Estado: consola.EstadoFallo, Comprension: v},
	}
	got := tarjetasParaTelefonos(acciones, true)
	for i, quiere := range []bool{true, true, false, false} {
		if (got[i].Comprension != nil) != quiere {
			t.Fatalf("%s (%s) lleva la tarjeta: %v", got[i].ID, got[i].Estado, quiere)
		}
	}
	for _, a := range tarjetasParaTelefonos(acciones, false) {
		if a.Comprension != nil {
			t.Fatalf("sin comprension1 ninguna lleva la tarjeta: %s", a.ID)
		}
	}
}
