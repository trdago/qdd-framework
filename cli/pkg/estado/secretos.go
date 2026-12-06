package estado

import (
	"regexp"
	"strings"
	"unicode"
)

// Rule: Prohibido usar 'else'
// Sin secretos ni datos personales (EPF-C07): la lista mínima de la decisión del blueprint. Tokens con prefijo conocido
// (sk-, ghp_, github_pat_, AKIA, xox, npm_), claves privadas, «Bearer …», «clave=», «token=», «password=», correos,
// teléfonos con código de país y RUT (con o sin puntos). Cada forma dice qué es, para que el rechazo lo nombre sin
// repetir el dato, y algunas se confirman: con la forma sola, el nombre de una variable, una palabra o un número de
// build con forma de RUT se rechazaban (FND-347).

// detector es una forma de credencial o de dato personal: qué es, cómo se ve y, si hace falta, qué la confirma (recibe
// las partes de la coincidencia).
type detector struct {
	que      string
	forma    *regexp.Regexp
	confirma func(partes []string) bool
}

var detectores = []detector{
	{"un token", regexp.MustCompile(`(?i)(sk-[a-z0-9_-]{16,}|ghp_[a-z0-9]{16,}|github_pat_[a-z0-9_]{16,}|AKIA[0-9A-Z]{16}|xox[baprs]-[a-z0-9-]{10,}|\bnpm_[a-z0-9]{20,})`), nil},
	{"una clave privada", regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`), nil},
	{"un token Bearer", regexp.MustCompile(`(?i)\bbearer\s+[a-z0-9._~+/=-]{8,}`), nil},
	// Antes del nombre no va una letra (TestToken=ok no es un token), pero sí un «_» (DB_PASSWORD=…).
	{"una clave (nombre=valor)", regexp.MustCompile(`(?i)(?:^|[^a-zA-Z])(?:password|passwd|secret|token|api[_-]?key|clave)\s*[:=]\s*(\S+)`), valorDeClave},
	{"un correo", regexp.MustCompile(`(?i)([a-z0-9._%+-]+)@[a-z0-9.-]+\.[a-z]{2,}`), correoDePersona},
	{"un teléfono", regexp.MustCompile(`\+\d{1,3}(?:[\s.-]?\d){8,12}\b`), nil},
	{"un RUT", regexp.MustCompile(`(?i)\b(\d{1,2}\.\d{3}\.\d{3}|\d{7,8})-([\dk])\b`), rutValido},
}

// pareceSecreto dice qué credencial o dato personal trae el texto («un correo», «un RUT»…), o "" si no trae ninguno.
func pareceSecreto(texto string) string {
	for _, d := range detectores {
		for _, partes := range d.forma.FindAllStringSubmatch(texto, -1) {
			if d.confirma == nil || d.confirma(partes) {
				return d.que
			}
		}
	}
	return ""
}

// valorDeClave: el valor de «nombre=valor» parece una clave. No lo es una referencia ($VAR, <…>, {{…}}), algo de
// menos de 4 caracteres (/d de un sed) ni una palabra («secret: hecho», «password= en .env»).
func valorDeClave(partes []string) bool {
	valor := strings.Trim(partes[1], `"'.,;:()`)
	if valor == "" || strings.ContainsAny(valor[:1], "$<{") {
		return false
	}
	if len([]rune(valor)) < 4 {
		return false
	}
	return !esPalabra(valor)
}

// esPalabra: solo letras y de largo de palabra; una clave de solo letras larga sigue contando.
func esPalabra(s string) bool {
	if len([]rune(s)) > 12 {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

// buzonesDeMaquina no son de una persona: el usuario de git en un remoto y los remitentes sin respuesta.
var buzonesDeMaquina = map[string]bool{"git": true, "noreply": true, "no-reply": true}

func correoDePersona(partes []string) bool {
	return !buzonesDeMaquina[strings.ToLower(partes[1])]
}

// rutValido: el dígito verificador calza (módulo 11). Un número de build o una fecha con guion casi nunca calza.
func rutValido(partes []string) bool {
	cuerpo := strings.ReplaceAll(partes[1], ".", "")
	suma, factor := 0, 2
	for i := len(cuerpo) - 1; i >= 0; i-- {
		suma += int(cuerpo[i]-'0') * factor
		factor++
		if factor > 7 {
			factor = 2
		}
	}
	return digitoVerificador(11-suma%11) == strings.ToLower(partes[2])
}

func digitoVerificador(n int) string {
	if n == 11 {
		return "0"
	}
	if n == 10 {
		return "k"
	}
	return string(rune('0' + n))
}
