package estado

import (
	"regexp"
	"strings"
)

// Rule: Prohibido usar 'else'
// «Para ti» por verbo (elegido con la opción recomendada, 2026-11-26): «pregunta» mezclaba cosas distintas y la IA no
// sabía dónde dejar cada una. Un ⏳ que le pregunta algo a la persona dice qué le pide, y el panel lo pone en su sección
// con sus botones: decidir (elegir o dar un dato, se responde con texto), verificar (probar algo: Funciona o No
// funciona) o hacer (algo que solo ella puede hacer fuera de qdd: Listo o No puedo). Lo que espera a otros no pregunta.

const (
	PideDecidir   = "decidir"
	PideVerificar = "verificar"
	PideHacer     = "hacer"
)

var preguntaEscrita = regexp.MustCompile(`¿[^¿?]*\?`)

// PideValido: uno de los tres, o vacío.
func PideValido(pide string) bool {
	return pide == "" || pide == PideDecidir || pide == PideVerificar || pide == PideHacer
}

// FaltaPide dice por qué un cambio no se puede escribir así ("" si se puede): un pide desconocido, o un ⏳ que le
// pregunta algo a la persona sin decir qué le pide. Lo revisan qdd estado set y qdd_estado, donde escribe la IA.
func FaltaPide(c Cambio) string {
	if !PideValido(c.Pide) {
		return "pide «" + c.Pide + "» no existe: es decidir, verificar o hacer"
	}
	if c.Pide != "" || NormalizarEstado(c.Estado) != Espera || !DeLaPersona(c.DeQuien) || !preguntaEscrita.MatchString(c.Bloqueo) {
		return ""
	}
	return "un ⏳ que le pregunta algo a la persona dice qué le pide (pide: decidir, verificar o hacer): decidir es elegir " +
		"o dar un dato, verificar es probar algo (Funciona o No funciona) y hacer es algo que solo ella hace fuera de qdd " +
		"(Listo o No puedo). Lo que espera a otros o al CI va con su de_quien, no a la persona"
}

// pideDe es lo que se guarda: solo mientras la celda espera.
func pideDe(c Cambio, estado string) string {
	if estado != Espera {
		return ""
	}
	return strings.TrimSpace(c.Pide)
}
