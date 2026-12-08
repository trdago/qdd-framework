package remoto

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'
// RFC 0013 §«Preguntas desde el teléfono»: el teléfono responde una pregunta de la consola con qdd_remoto_responder;
// el relay sella el dispositivo y reenvía el evento responder con firma = hex(hmac_sha256(firma de la máquina,
// solicitud|proyecto|pregunta|respuesta|dispositivo|en)), donde respuesta es el texto JSON tal como lo firmó el relay.
// El PC lo trata como una acción: descarta lo que no trae firma válida o es viejo, aplica cada solicitud una sola vez
// (solicitudes.json), valida la respuesta contra la pregunta guardada (consola.ResponderPregunta) y la deja para el
// mod, que se la entrega a Claude Code. Responde accion_estado: recibida → hecha | ya_aprobado (con el lugar) |
// vencida | rechazada.

// EstadoVencida: la pregunta ya no espera respuesta (su sesión se cerró, o pasó su tiempo).
const EstadoVencida = "vencida"

// RespuestaFirmada es el evento responder que reenvía el relay.
type RespuestaFirmada struct {
	Version     int    `json:"version"`
	Solicitud   string `json:"solicitud"`
	Proyecto    string `json:"proyecto"`
	Pregunta    string `json:"pregunta"`
	Respuesta   string `json:"respuesta"`
	Dispositivo string `json:"dispositivo"`
	Nombre      string `json:"nombre"`
	En          string `json:"en"`
	Firma       string `json:"firma"`
}

// FirmaRespuesta es la firma que pone el relay a una respuesta (la misma clave que FirmaAccion).
func FirmaRespuesta(firmaMaquina, solicitud, proyecto, pregunta, respuesta, dispositivo, en string) string {
	return firmar(firmaMaquina, solicitud, proyecto, pregunta, respuesta, dispositivo, en)
}

// Verificar exige la firma de la máquina y que la respuesta sea de los últimos VigenciaAccion.
func (r RespuestaFirmada) Verificar(firmaMaquina string, now time.Time) error {
	if r.Solicitud == "" || r.Proyecto == "" || r.Pregunta == "" || r.Respuesta == "" || r.Dispositivo == "" || r.En == "" {
		return errors.New("respuesta incompleta")
	}
	esperada := FirmaRespuesta(firmaMaquina, r.Solicitud, r.Proyecto, r.Pregunta, r.Respuesta, r.Dispositivo, r.En)
	return verificarFirmada(esperada, r.Firma, r.En, now)
}

// alResponder recibe una respuesta del relay: la verifica, la recuerda antes de aplicarla y la aplica.
func (b *Bucle) alResponder(ctx context.Context, payload json.RawMessage) {
	var r RespuestaFirmada
	if err := json.Unmarshal(payload, &r); err != nil {
		b.logf("respuesta descartada: ilegible")
		return
	}
	id := consola.IDPregunta(r.Pregunta)
	accionID := "pregunta:" + id
	if err := r.Verificar(b.Cred.Firma, b.ahora()); err != nil {
		b.logf("respuesta %s descartada: %v", r.Solicitud, err)
		b.anotar(AccionFirmada{Solicitud: r.Solicitud, Proyecto: r.Proyecto, AccionID: accionID, Dispositivo: r.Dispositivo, DispositivoNombre: r.Nombre}, EstadoDescartada, err.Error())
		return
	}
	if s, ok := b.extras.solicitudes[r.Solicitud]; ok {
		b.responder(ctx, s)
		return
	}
	respuesta, err := b.abrirRespuesta(r)
	if err != nil {
		b.rechazarClave(ctx, Solicitud{Solicitud: r.Solicitud, Proyecto: r.Proyecto, AccionID: accionID, Pregunta: id, Dispositivo: r.Dispositivo, Nombre: r.Nombre})
		return
	}
	r.Respuesta = respuesta
	s := Solicitud{Solicitud: r.Solicitud, Proyecto: r.Proyecto, AccionID: accionID, Pregunta: id, Dispositivo: r.Dispositivo, Nombre: r.Nombre, Estado: EstadoRecibida, Recibida: b.ahora().UTC()}
	b.recordar(s)
	b.responder(ctx, s)
	b.contestar(ctx, s, r.Respuesta)
}

// contestar aplica la respuesta a la pregunta del proyecto, si este PC la publica y el teléfono no está revocado.
func (b *Bucle) contestar(ctx context.Context, s Solicitud, respuesta string) {
	if LeerRevocados()[strings.ToLower(s.Dispositivo)] {
		b.cerrar(ctx, s, EstadoRechazada, "este teléfono está revocado en el PC")
		return
	}
	p, ok := b.proyectoPublicado(s.Proyecto)
	if !ok {
		b.cerrar(ctx, s, EstadoRechazada, "el PC no publica ese proyecto")
		return
	}
	s.Ruta = p.Ruta
	if _, err := os.Stat(p.Ruta); err != nil {
		b.cerrar(ctx, s, EstadoRechazada, ErrCarpetaNoExiste)
		return
	}
	lugar := s.Nombre
	if lugar == "" {
		lugar = "un teléfono"
	}
	respondida, err := consola.ResponderPregunta(s.Ruta, s.Pregunta, respuesta, lugar, b.ahora())
	var cerrada *consola.PreguntaCerrada
	if errors.As(err, &cerrada) && cerrada.Pregunta.Estado == consola.PreguntaVencida {
		b.cerrar(ctx, s, EstadoVencida, "la pregunta venció: "+cerrada.Pregunta.Motivo)
		return
	}
	if errors.As(err, &cerrada) {
		s.Lugar = consola.LugarDe(cerrada.Pregunta)
		b.cerrar(ctx, s, EstadoYaAprobado, "ya respondida en "+s.Lugar)
		return
	}
	if errors.Is(err, consola.ErrPreguntaDesconocida) {
		b.cerrar(ctx, s, EstadoVencida, err.Error())
		return
	}
	if errors.Is(err, consola.ErrRespuestaInvalida) {
		b.cerrar(ctx, s, EstadoRechazada, err.Error())
		return
	}
	if err != nil {
		b.cerrar(ctx, s, EstadoFallo, err.Error())
		return
	}
	b.marcar()
	if respondida.Instruccion != "" {
		s.Instruccion = respondida.Instruccion
		b.cerrar(ctx, s, EstadoEjecutando, "entregándola a la sesión de Claude Code abierta en el proyecto")
		return
	}
	if respondida.Aplicado != "" {
		b.cerrar(ctx, s, EstadoHecha, respondida.Aplicado)
		return
	}
	b.cerrar(ctx, s, EstadoHecha, "respuesta entregada a la consola del PC")
}

// seguirPreguntas corrige una respuesta del teléfono que el terminal le ganó: el mod la cerró en el PC después de que
// el teléfono la respondiera (vale lo que vio Claude Code), así que la solicitud pasa a ya_aprobado con lugar PC.
func (b *Bucle) seguirPreguntas(ctx context.Context) {
	for _, s := range b.extras.solicitudes {
		if s.Pregunta == "" || s.Estado != EstadoHecha || s.Ruta == "" || b.ahora().Sub(s.Recibida) > consola.VidaCerrada {
			continue
		}
		p, ok := consola.PreguntaDe(s.Ruta, s.Pregunta, b.ahora())
		if !ok || p.RespondidaEn != consola.EnPC {
			continue
		}
		s.Lugar = LugarPC
		b.cerrar(ctx, s, EstadoYaAprobado, "ya respondida en el PC: la consola respondió antes de recibir la del teléfono")
	}
}

// ocultarDelPanel pasa por el ocultador todo el texto que se publica (inv. 16): el tablero (FND-157), los pedidos (el
// comando puede traer un token), las preguntas con sus opciones y el detalle de un permiso, lo mandado desde el teléfono
// las elecciones del modo goal y lo logrado. El teléfono actúa por id, así que tapar un comando no cambia lo que se ejecuta.
func ocultarDelPanel(root string, panel *consola.DatosConsola) {
	o := OcultadorDe(root)
	ocultarTablero(o, panel.Estado)
	// El motivo puede ser el error de un estado.yaml ilegible, que cita su contenido (FND-250).
	panel.Motivo, panel.AvisoVersion = o.Ocultar(panel.Motivo), o.Ocultar(panel.AvisoVersion)
	panel.EsperasPersona = ocultarEsperas(o, panel.EsperasPersona)
	ocultarOtros(o, panel.Otros)
	if panel.Goal != nil {
		panel.Goal.Motivo = o.Ocultar(panel.Goal.Motivo)
	}
	if panel.Goal != nil && len(panel.Goal.Elegidas) > 0 {
		elegidas := make([]consola.Elegida, len(panel.Goal.Elegidas))
		for i, e := range panel.Goal.Elegidas {
			e.Etiqueta, e.Eleccion = o.Ocultar(e.Etiqueta), o.Ocultar(e.Eleccion)
			elegidas[i] = e
		}
		panel.Goal.Elegidas = elegidas
	}
	for i, a := range panel.Acciones {
		panel.Acciones[i] = ocultarAccion(o, a)
	}
	if panel.Logrado != nil {
		logrado := ocultarLogrado(o, *panel.Logrado, salidaParaTelefono)
		panel.Logrado = &logrado
	}
}

// ocultarEsperas tapa el texto de cada ⏳ de la persona y sus secciones («Para qué», «Qué espero de ti»), en una copia.
func ocultarEsperas(o *Ocultador, lista []consola.EsperaDelPanel) []consola.EsperaDelPanel {
	if len(lista) == 0 {
		return lista
	}
	esperas := make([]consola.EsperaDelPanel, len(lista))
	for i, e := range lista {
		e.Texto, e.ParaQue, e.Espero = o.Ocultar(e.Texto), o.Ocultar(e.ParaQue), o.Ocultar(e.Espero)
		esperas[i] = e
	}
	return esperas
}

// ocultarOtros tapa lo que espera a la persona en los demás proyectos, como en el panel propio.
func ocultarOtros(o *Ocultador, otros *[]consola.ProyectoEsperando) {
	if otros == nil {
		return
	}
	lista := make([]consola.ProyectoEsperando, len(*otros))
	for i, p := range *otros {
		acciones := make([]consola.Accion, len(p.Acciones))
		for j, a := range p.Acciones {
			acciones[j] = ocultarAccion(o, a)
		}
		p.Acciones, p.Esperas = acciones, ocultarEsperas(o, p.Esperas)
		lista[i] = p
	}
	*otros = lista
}

// ocultarLogrado pasa cada texto de lo logrado por el ocultador (inv. 16), en una copia: la lista de quien la armó no
// cambia. salida recorta la salida: en el estado, a TopeSalidaTelefono; a pedido, queda la del contrato.
func ocultarLogrado(o *Ocultador, lista []consola.Logro, salida func(string) string) []consola.Logro {
	logrado := make([]consola.Logro, len(lista))
	for i, l := range lista {
		l.Titulo, l.Detalle, l.Salida = o.Ocultar(l.Titulo), o.Ocultar(l.Detalle), salida(o.Ocultar(l.Salida))
		l.Motivo, l.Criterio, l.Evidencia = o.Ocultar(l.Motivo), o.Ocultar(l.Criterio), o.Ocultar(l.Evidencia)
		logrado[i] = l
	}
	return logrado
}

// ocultarFilas tapa el nombre y las notas de cada fila del tablero, en una copia. La pregunta no viaja: es lo que el
// panel del PC le envía a la IA y el teléfono no la muestra (FND-209, acordado con qdd-movile).
func ocultarFilas(o *Ocultador, filas []estado.FrentePanel) []estado.FrentePanel {
	if filas == nil {
		return nil
	}
	out := make([]estado.FrentePanel, len(filas))
	for i, f := range filas {
		f.Nombre, f.Pregunta = o.Ocultar(f.Nombre), ""
		notas := make([]string, len(f.Notas))
		for j, n := range f.Notas {
			notas[j] = o.Ocultar(n)
		}
		f.Notas = notas
		out[i] = f
	}
	return out
}

// ocultarTablero tapa los textos que escribe la IA en el tablero: nombres, criterios, lo que espera y lo que falla.
func ocultarTablero(o *Ocultador, d *estado.DatosPanel) {
	if d == nil {
		return
	}
	d.Resumen = o.Ocultar(d.Resumen)
	d.Frentes = ocultarFilas(o, d.Frentes)
	d.OcultasTuyas = ocultarFilas(o, d.OcultasTuyas)
	for i, p := range d.Esperas {
		p.Frente, p.Texto, p.DeQuien = o.Ocultar(p.Frente), o.Ocultar(p.Texto), o.Ocultar(p.DeQuien)
		d.Esperas[i] = p
	}
	for i, p := range d.Fallas {
		p.Frente, p.Texto, p.DeQuien = o.Ocultar(p.Frente), o.Ocultar(p.Texto), o.Ocultar(p.DeQuien)
		d.Fallas[i] = p
	}
	for i, ob := range d.Objetivos {
		ob.Nombre, ob.Criterio, ob.Resumen, ob.Pregunta = o.Ocultar(ob.Nombre), o.Ocultar(ob.Criterio), o.Ocultar(ob.Resumen), o.Ocultar(ob.Pregunta)
		d.Objetivos[i] = ob
	}
}

func ocultarAccion(o *Ocultador, a consola.Accion) consola.Accion {
	a.Mensaje = o.Ocultar(a.Mensaje)
	if len(a.Espera) > 0 {
		espera := make([]string, len(a.Espera))
		for i, l := range a.Espera {
			espera[i] = o.Ocultar(l)
		}
		a.Espera = espera
	}
	a.Etiqueta, a.Detalle, a.Resultado, a.Aviso = o.Ocultar(a.Etiqueta), o.Ocultar(a.Detalle), o.Ocultar(a.Resultado), o.Ocultar(a.Aviso)
	a.Bloqueo = o.Ocultar(a.Bloqueo)
	// El relato y las preguntas antes de integrar viajan con el pedido (RFC 0028, fase 3), con sus textos ocultados;
	// la vista nunca trae la correcta de una pregunta pendiente.
	a.Comprension = ocultarComprension(o, a.Comprension)
	// El cambio de un contrato de datos (RFC 0032) trae líneas de una prueba: pueden llevar un valor sensible.
	a.Contrato = ocultarContrato(o, a.Contrato)
	if a.Permiso != nil {
		permiso := *a.Permiso
		permiso.Detalle = o.Ocultar(permiso.Detalle)
		a.Permiso = &permiso
	}
	if len(a.Preguntas) == 0 {
		return a
	}
	items := make([]consola.ItemPregunta, len(a.Preguntas))
	for i, q := range a.Preguntas {
		q.Encabezado, q.Texto = o.Ocultar(q.Encabezado), o.Ocultar(q.Texto)
		opciones := make([]consola.OpcionPregunta, len(q.Opciones))
		for j, op := range q.Opciones {
			opciones[j] = consola.OpcionPregunta{Valor: op.Valor, Etiqueta: o.Ocultar(op.Etiqueta), Descripcion: o.Ocultar(op.Descripcion)}
		}
		q.Opciones = opciones
		items[i] = q
	}
	a.Preguntas = items
	return a
}

// verificarFirmada compara la firma con hmac.Equal y exige que en sea de los últimos VigenciaAccion.
func verificarFirmada(esperada, firma, en string, now time.Time) error {
	if !firmaIgual(esperada, firma) {
		return errors.New("firma inválida")
	}
	t, err := time.Parse(formatoEn, en)
	if err != nil {
		return fmt.Errorf("hora inválida: %q", en)
	}
	if d := now.Sub(t); d > VigenciaAccion || d < -VigenciaAccion {
		return fmt.Errorf("vieja (%s)", en)
	}
	return nil
}

func ocultarContrato(o *Ocultador, c *consola.VistaContrato) *consola.VistaContrato {
	if c == nil {
		return nil
	}
	v := *c
	v.Ficha, v.Superficie, v.Archivo = o.Ocultar(v.Ficha), o.Ocultar(v.Superficie), o.Ocultar(v.Archivo)
	v.Antes, v.Ahora = ocultarLineas(o, v.Antes), ocultarLineas(o, v.Ahora)
	return &v
}

func ocultarLineas(o *Ocultador, lineas []string) []string {
	out := make([]string, len(lineas))
	for i, l := range lineas {
		out[i] = o.Ocultar(l)
	}
	return out
}
