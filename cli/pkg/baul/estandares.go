package baul

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Rule: Prohibido usar 'else'
// Propuestas del contraste con estándares (FIDO CXF, 1Password, Bitwarden, KeePass; el modo goal eligió la opción
// recomendada el 2026-11-26): el tipo de credencial (lista cerrada, como los tipos de CXF), varias URLs por acceso y
// etiquetas. El ambiente iría como etiqueta «env:prod» si algún día se exporta a CXF.

// Credenciales son los tipos de credencial: token (api-key de CXF), password (basic-auth), ssh-key, oauth-client
// (id y secreto de un cliente) y certificate.
var Credenciales = []string{"token", "password", "ssh-key", "oauth-client", "certificate"}

const (
	topeEnlaces   = 5
	topeEtiquetas = 10
)

var etiquetaValida = regexp.MustCompile(`^[a-z0-9][a-z0-9:._-]{0,29}$`)

// normalizarEstandares limpia y valida credencial, enlaces y etiquetas.
func normalizarEstandares(e Entrada) (Entrada, error) {
	e.Credencial = strings.ToLower(strings.TrimSpace(e.Credencial))
	if e.Credencial != "" && !slices.Contains(Credenciales, e.Credencial) {
		return e, fmt.Errorf("credencial %q: %s", e.Credencial, strings.Join(Credenciales, ", "))
	}
	enlaces, err := normalizarEnlaces(e.Enlaces)
	if err != nil {
		return e, err
	}
	e.Enlaces = enlaces
	etiquetas, err := normalizarEtiquetas(e.Etiquetas)
	e.Etiquetas = etiquetas
	return e, err
}

func normalizarEnlaces(crudos []string) ([]string, error) {
	var out []string
	for _, c := range crudos {
		if strings.TrimSpace(c) == "" {
			continue
		}
		u, err := normalizarURL(c)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, u) {
			out = append(out, u)
		}
	}
	if len(out) > topeEnlaces {
		return nil, fmt.Errorf("enlaces: hasta %d por acceso", topeEnlaces)
	}
	return out, nil
}

func normalizarEtiquetas(crudas []string) ([]string, error) {
	var out []string
	for _, c := range crudas {
		c = strings.ToLower(strings.TrimSpace(c))
		if c == "" || slices.Contains(out, c) {
			continue
		}
		if !etiquetaValida.MatchString(c) {
			return nil, fmt.Errorf("etiqueta %q: una palabra en minúsculas, con números y : . _ - (hasta 30)", c)
		}
		out = append(out, c)
	}
	if len(out) > topeEtiquetas {
		return nil, fmt.Errorf("etiquetas: hasta %d por acceso", topeEtiquetas)
	}
	return out, nil
}
