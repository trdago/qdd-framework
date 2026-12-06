package remoto

import (
	"context"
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
