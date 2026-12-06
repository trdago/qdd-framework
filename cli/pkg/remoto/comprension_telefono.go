package remoto

import (
	"context"
	"slices"
	"strings"

	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/consola"
)

// Rule: Prohibido usar 'else'
// RFC 0028, fase 3: el teléfono lee el relato y responde las preguntas de un merge con la acción
// comprender:<pedido:N>:<leido|índice>. Cuenta como un clic de la persona (comprension.DispositivoTelefono); la firma
// de la acción ya prueba que vino de un teléfono emparejado.

// prefijoComprender marca la acción con que el teléfono responde las preguntas de un merge.
const prefijoComprender = "comprender:"

// CapacidadComprension la declara en su presence un teléfono que sabe mostrar la tarjeta y responderla con
// comprender: (acordado con qdd-movile, 2026-12-06). Sin ningún teléfono que la declare, la tarjeta no viaja: el merge
// llega bloqueado, con su motivo, y se responde en el panel del PC.
const CapacidadComprension = "comprension1"

// algunoComprende: algún teléfono conectado declara comprension1. Una app vieja ignora el campo, así que basta uno.
func (b *Bucle) algunoComprende() bool {
	for _, t := range b.telefonos {
		if slices.Contains(t.Capacidades, CapacidadComprension) {
			return true
		}
	}
	return false
}

// conTarjetas deja la tarjeta solo donde sirve, en el panel de cada proyecto y en lo que espera en los demás.
func (b *Bucle) conTarjetas(e *Estado) {
	comprende := b.algunoComprende()
	for _, p := range e.Proyectos {
		if p.Panel == nil {
			continue
		}
		p.Panel.Acciones = tarjetasParaTelefonos(p.Panel.Acciones, comprende)
		if p.Panel.Otros == nil {
			continue
		}
		for i := range *p.Panel.Otros {
			o := &(*p.Panel.Otros)[i]
			o.Acciones = tarjetasParaTelefonos(o.Acciones, comprende)
		}
	}
}

// tarjetasParaTelefonos quita la tarjeta si ningún teléfono sabe responderla, y siempre de un merge que ya no espera
// (hecho, fallido o retirado): el relato y la explicación pesan, y ese ya no se responde.
func tarjetasParaTelefonos(acciones []consola.Accion, comprende bool) []consola.Accion {
	out := slices.Clone(acciones)
	for i, a := range out {
		if a.Comprension == nil {
			continue
		}
		if comprende && (a.Estado == consola.EstadoPendiente || a.Estado == consola.EstadoArmado) {
			continue
		}
		out[i].Comprension = nil
	}
	return out
}

func (b *Bucle) comprender(ctx context.Context, s Solicitud, resto string) {
	corte := strings.LastIndex(resto, ":")
	if corte <= 0 {
		b.cerrar(ctx, s, EstadoRechazada, "falta el pedido o la respuesta")
		return
	}
	vista, err := consola.ResponderComprension(s.Ruta, resto[:corte], resto[corte+1:], comprension.DispositivoTelefono, b.ahora())
	if err != nil {
		b.cerrar(ctx, s, EstadoRechazada, err.Error())
		return
	}
	b.cerrar(ctx, s, EstadoHecha, vista.Paso)
	b.recalcular(ctx)
}

// ocultarComprension pasa por el ocultador cada texto que la IA escribió: el relato, el diagrama y las preguntas.
func ocultarComprension(o *Ocultador, v *comprension.Vista) *comprension.Vista {
	if v == nil {
		return nil
	}
	c := *v
	r := &c.Relato
	r.Que, r.Como, r.DecidioSola, r.Descarto, r.SinVerificar = o.Ocultar(r.Que), o.Ocultar(r.Como), o.Ocultar(r.DecidioSola), o.Ocultar(r.Descarto), o.Ocultar(r.SinVerificar)
	r.C4.Diagrama = o.Ocultar(r.C4.Diagrama)
	if c.Pregunta != nil {
		p := *c.Pregunta
		p.Texto, p.Explicacion = o.Ocultar(p.Texto), o.Ocultar(p.Explicacion)
		p.Antes, p.Ahora, p.ParaQue = o.Ocultar(p.Antes), o.Ocultar(p.Ahora), o.Ocultar(p.ParaQue)
		p.Alternativas = make([]string, len(c.Pregunta.Alternativas))
		for i, a := range c.Pregunta.Alternativas {
			p.Alternativas[i] = o.Ocultar(a)
		}
		c.Pregunta = &p
	}
	if c.Anterior != nil {
		a := *c.Anterior
		a.LaCorrecta, a.PorQue, a.Evidencia = o.Ocultar(a.LaCorrecta), o.Ocultar(a.PorQue), o.Ocultar(a.Evidencia)
		c.Anterior = &a
	}
	return &c
}
