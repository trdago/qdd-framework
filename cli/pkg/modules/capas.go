package modules

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Rule: Prohibido usar 'else'
// Capas de un módulo (RFC 0033; la persona, 2026-12-08: «lo mismo para clean architecture y estructura hexagonal»).

// Capa es una capa del módulo y sus rutas. El orden de la lista va de adentro hacia afuera.
type Capa struct {
	Nombre string   `yaml:"nombre"`
	Rutas  []string `yaml:"rutas"`
}

func problemasDeCapas(capas []Capa) []string {
	var out []string
	for i, c := range capas {
		if strings.TrimSpace(c.Nombre) == "" {
			out = append(out, fmt.Sprintf("objetivo_tecnologico.capas[%d].nombre: obligatorio (dominio, aplicacion, puertos o adaptadores, de adentro hacia afuera)", i))
		}
		if len(c.Rutas) == 0 {
			out = append(out, fmt.Sprintf("objetivo_tecnologico.capas[%d].rutas: obligatorio (las carpetas o archivos de esa capa)", i))
		}
	}
	return out
}

// CapaDe es el índice de la capa a la que pertenece la ruta (0 es la más interna), o -1 si no está en ninguna. Si
// calza con varias, gana la ruta más larga: un archivo suelto puede ir en otra capa que su carpeta.
func (m Module) CapaDe(ruta string) int {
	ruta = filepath.ToSlash(filepath.Clean(ruta))
	capa, largo := -1, -1
	for i, c := range m.ObjetivoTecnologico.Capas {
		for _, r := range c.Rutas {
			r = filepath.ToSlash(filepath.Clean(r))
			if (ruta == r || strings.HasPrefix(ruta, r+"/")) && len(r) > largo {
				capa, largo = i, len(r)
			}
		}
	}
	return capa
}

func capasDe(m Module) []string {
	var out []string
	for i, c := range m.ObjetivoTecnologico.Capas {
		out = append(out, fmt.Sprintf("%d. %s: %s", i+1, c.Nombre, strings.Join(c.Rutas, ", ")))
	}
	return out
}
