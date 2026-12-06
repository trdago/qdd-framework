package comprension

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Rule: Prohibido usar 'else'
// La tarjeta (la persona, 2026-12-06: «deberían ser autoexplicativas con un formato definido… que pueda entender
// cualquier persona, si lo ve hoy o en 3 meses más»). Viendo la misma tarjeta escrita de tres formas, eligió «antes y
// ahora»: qué cambia (antes y ahora, con un ejemplo), para qué y la pregunta; nada que dependa de la conversación o del
// día en que se escribió. QDD no juzga si se entiende: rechaza lo que con
// seguridad no se entiende solo (el día, el chat, un código) y lo que no cabe de un vistazo.

const (
	maxAntes    = 160
	maxAhora    = 200
	maxParaQue  = 160
	maxPregunta = 200
)

var (
	// reCitado: lo que va entre «» o `` es un texto citado tal cual (el motivo de un pedido, un comando), no una
	// referencia que haya que conocer.
	reCitado = regexp.MustCompile("«[^»]*»|`[^`]*`")
	// reCodigos: un número de PR, un código (FND-352, RFC-28), una ruta de archivo o un hash de commit.
	reCodigos = []*regexp.Regexp{
		regexp.MustCompile(`#\d+`),
		regexp.MustCompile(`\b[A-Z]{2,6}-\d+\b`),
		regexp.MustCompile(`[\w./-]*\.(?:go|js|ts|tsx|yaml|yml|json|md|sh|py|rs|dart|sql|toml)\b`),
		regexp.MustCompile(`\b[0-9a-f]{7,40}\b`),
	}
	reSoloHex = regexp.MustCompile(`^[0-9a-f]+$`)
	// sinContexto: lo que solo se entiende el día en que se escribió o con el chat delante.
	sinContexto = []string{"hoy", "ayer", "anoche", "anteayer", "recién", "esta mañana", "esta tarde", "esta noche",
		"esta semana", "la semana pasada", "el otro día", "hace un rato", "ahora mismo", "tu comentario", "en el chat",
		"como dijiste", "como te dije", "lo que pediste", "más arriba"}
)

// revisarTarjeta: las tres secciones existen, caben de un vistazo y se entienden solas.
func revisarTarjeta(i int, p Punto) []string {
	donde := fmt.Sprintf("punto %d", i)
	var motivos []string
	for _, s := range []struct{ nombre, texto string }{{"«Antes»", p.Antes}, {"«Ahora»", p.Ahora}, {"«Para qué»", p.ParaQue}} {
		if strings.TrimSpace(s.texto) == "" {
			motivos = append(motivos, fmt.Sprintf("%s: falta %s, una de las tres secciones de la tarjeta", donde, s.nombre))
		}
	}
	motivos = append(motivos, revisarLargo(donde, "«Antes»", p.Antes, maxAntes)...)
	motivos = append(motivos, revisarLargo(donde, "«Ahora»", p.Ahora, maxAhora)...)
	motivos = append(motivos, revisarLargo(donde, "«Para qué»", p.ParaQue, maxParaQue)...)
	motivos = append(motivos, revisarLargo(donde, "la pregunta", p.Principal.Texto, maxPregunta)...)
	motivos = append(motivos, revisarLargo(donde, "la pregunta de la reserva", p.Reserva.Texto, maxPregunta)...)
	for _, s := range partesDeLaTarjeta(p) {
		if m := sinContextoEn(s.texto); m != "" {
			motivos = append(motivos, fmt.Sprintf("%s: %s dice «%s» y la tarjeta tiene que entenderse igual en 3 meses, sin el chat: di qué cambia sin nombrar el día, la conversación ni códigos (esos van en la evidencia)", donde, s.nombre, m))
		}
	}
	return motivos
}

func revisarLargo(donde, nombre, texto string, max int) []string {
	n := utf8.RuneCountInString(strings.TrimSpace(texto))
	if n <= max {
		return nil
	}
	return []string{fmt.Sprintf("%s: %s tiene %d caracteres (hasta %d): la tarjeta se lee de un vistazo; el detalle va en el relato", donde, nombre, n, max)}
}

type parteDeTarjeta struct{ nombre, texto string }

func partesDeLaTarjeta(p Punto) []parteDeTarjeta {
	partes := []parteDeTarjeta{{"«Antes»", p.Antes}, {"«Ahora»", p.Ahora}, {"«Para qué»", p.ParaQue},
		{"la pregunta", p.Principal.Texto}, {"la pregunta de la reserva", p.Reserva.Texto},
		{"la explicación", p.Principal.Explicacion}, {"la explicación de la reserva", p.Reserva.Explicacion}}
	for _, q := range []Pregunta{p.Principal, p.Reserva} {
		for _, a := range q.Alternativas {
			partes = append(partes, parteDeTarjeta{"una alternativa", a})
		}
	}
	return partes
}

// sinContextoEn devuelve lo primero que no se entiende sin el chat o fuera de su día; "" si no hay nada.
// SinContexto es lo que no se entendería en 3 meses sin el chat (un código, «hoy», «en el chat»…), o "" (también lo
// usan las preguntas de «Para ti»).
func SinContexto(texto string) string {
	return sinContextoEn(texto)
}

func sinContextoEn(texto string) string {
	libre := reCitado.ReplaceAllString(texto, " ")
	for _, re := range reCodigos {
		for _, m := range re.FindAllString(libre, -1) {
			if esCodigo(m) {
				return m
			}
		}
	}
	palabras := " " + strings.Join(strings.FieldsFunc(strings.ToLower(libre), func(r rune) bool { return !unicode.IsLetter(r) }), " ") + " "
	for _, frase := range sinContexto {
		if strings.Contains(palabras, " "+frase+" ") {
			return frase
		}
	}
	return ""
}

// esCodigo descarta los falsos de reCodigos: una palabra de puras letras hexadecimales («decade») no es un hash.
func esCodigo(m string) bool {
	if !reSoloHex.MatchString(m) {
		return true
	}
	return strings.ContainsAny(m, "0123456789") && strings.ContainsAny(m, "abcdef")
}
