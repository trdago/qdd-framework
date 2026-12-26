package estado

import (
	"strings"

	"github.com/qdd-framework/qdd/pkg/comprension"
)

// Rule: Prohibido usar 'else'
// Formato de las preguntas de «Para ti» (pedido de la persona, 2026-12-06: «deberían ser auto explicativas con un
// formato definido … el objetivo, cuál es la pregunta y qué esperas de mí … que entienda cualquier persona si lo ve hoy
// o en 3 meses más»). Es el de la tarjeta antes de integrar: un ⏳ que le pregunta algo a la persona trae «Para qué»
// (el objetivo), la pregunta (su bloqueo) y «Qué espero de ti», y ninguna de las tres nombra el día, el chat ni códigos.

// FaltaFormato dice por qué una pregunta a la persona no se puede escribir así ("" si se puede). Lo revisan qdd estado
// set y qdd_estado, donde escribe la IA; una pregunta anterior sin secciones se sigue viendo como antes.
func FaltaFormato(c Cambio) string {
	if NormalizarEstado(c.Estado) != Espera || !DeLaPersona(c.DeQuien) || !preguntaEscrita.MatchString(c.Bloqueo) {
		return ""
	}
	var faltan []string
	if strings.TrimSpace(c.ParaQue) == "" {
		faltan = append(faltan, "«Para qué» (para_que: el objetivo, qué se logra con su respuesta)")
	}
	if strings.TrimSpace(c.Espero) == "" {
		faltan = append(faltan, "«Qué espero de ti» (espero: qué tiene que hacer o responder, en una frase)")
	}
	if len(faltan) > 0 {
		return "una pregunta a la persona se entiende sola en «Para ti»: le falta " + strings.Join(faltan, " y ") +
			". La pregunta es el bloqueo; las tres se leen sin el chat"
	}
	for _, s := range []struct{ nombre, texto string }{{"«Para qué»", c.ParaQue}, {"«Qué espero de ti»", c.Espero}, {"la pregunta", preguntaEscrita.FindString(c.Bloqueo)}} {
		if m := comprension.SinContexto(s.texto); m != "" {
			return s.nombre + " dice «" + m + "» y la pregunta tiene que entenderse igual en 3 meses, sin el chat: di de qué se " +
				"trata en palabras, sin nombrar el día, la conversación ni códigos (esos van en la evidencia)"
		}
	}
	return ""
}

// FaltaAlEscribir junta lo que se revisa donde escribe la IA: qué le pide a la persona, sus opciones y el formato de la pregunta.
func FaltaAlEscribir(c Cambio) string {
	if falta := FaltaPide(c); falta != "" {
		return falta
	}
	if falta := FaltaOpciones(c); falta != "" {
		return falta
	}
	return FaltaFormato(c)
}

// mientrasEspera: una sección se guarda solo mientras la celda espera.
func mientrasEspera(texto, estado string) string {
	if estado != Espera {
		return ""
	}
	return strings.TrimSpace(texto)
}
