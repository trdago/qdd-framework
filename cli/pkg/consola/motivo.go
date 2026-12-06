package consola

import (
	"fmt"
	"strings"
	"unicode"
)

// Rule: Prohibido usar 'else'
// Aprobaciones entendibles por sí solas (elegida con la opción recomendada, 2026-11-26): la persona aprueba un pedido
// desde el panel o el teléfono sin el chat delante, así que su motivo dice en palabras qué hace y para qué. Uno hecho
// solo de códigos («rc.69 (FND-202) #253 → tag → npm») no entra a la cola. Se revisa donde la IA lo escribe (qdd consola
// pedir y qdd_consola_pedir); los motivos que arma qdd mismo no pasan por aquí.

// minPalabrasMotivo: cuántas palabras simples necesita un motivo para decir qué hace y para qué.
const minPalabrasMotivo = 3

// jerga son palabras que no dicen nada a quien no está en el chat.
var jerga = map[string]bool{"rc": true, "npm": true, "tag": true, "gh": true, "pr": true, "merge": true, "mergear": true,
	"push": true, "feat": true, "fix": true, "chore": true, "fnd": true, "mej": true, "preview": true, "latest": true}

// MotivoSinPalabras dice por qué un motivo no se entiende solo ("" si se entiende).
func MotivoSinPalabras(motivo string) string {
	if palabrasSimples(motivo) >= minPalabrasMotivo {
		return ""
	}
	return fmt.Sprintf("el motivo «%s» no dice qué hace ni para qué: la persona lo aprueba desde el panel o el teléfono sin el chat. Escribe el efecto en palabras simples y deja los códigos al final (p. ej. «Publicar arreglo: un token ya no se duplica (rc.69)»)", motivo)
}

// palabrasSimples cuenta las palabras de al menos tres letras, sin números y fuera de la jerga.
func palabrasSimples(texto string) int {
	n := 0
	for _, t := range strings.FieldsFunc(texto, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '.' && r != '_'
	}) {
		if palabraSimple(strings.Trim(t, "-._")) {
			n++
		}
	}
	return n
}

func palabraSimple(t string) bool {
	if len([]rune(t)) < 3 || jerga[strings.ToLower(t)] {
		return false
	}
	for _, r := range t {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}
