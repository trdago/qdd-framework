package consola

import "sort"

// Rule: Prohibido usar 'else'
// Consolas que no guardan su conversación (FND-349): Claude Code no guarda la transcripción de una subsesión, la que
// lleva CLAUDE_CODE_CHILD_SESSION=1. Una consola abierta desde otra sesión de Claude Code (p. ej. al reabrir todas tras
// un apagón) hereda la marca sin serlo: lo que hace desde entonces no se puede retomar con --resume.

// Proceso es una fila de la tabla de procesos: lo justo para saber quién corre bajo quién.
type Proceso struct {
	PID, Padre int
	Nombre     string
	Carpeta    string
	// Hija: el proceso lleva la marca de subsesión de Claude Code.
	Hija bool
}

// nombreClaude es el nombre del proceso de Claude Code.
const nombreClaude = "claude"

// ConsolasSinTranscripcion son los claude con la marca de subsesión y sin otro claude arriba, ordenados por carpeta.
func ConsolasSinTranscripcion(tabla map[int]Proceso) []Proceso {
	var out []Proceso
	for _, p := range tabla {
		if p.Nombre != nombreClaude || !p.Hija || claudeArriba(tabla, p) {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Carpeta < out[j].Carpeta || (out[i].Carpeta == out[j].Carpeta && out[i].PID < out[j].PID)
	})
	return out
}

// claudeArriba: algún proceso de su cadena de padres (sin él mismo) es un claude. Una cadena que se repite se corta.
func claudeArriba(tabla map[int]Proceso, p Proceso) bool {
	vistos := map[int]bool{p.PID: true}
	for pid := p.Padre; !vistos[pid]; {
		padre, ok := tabla[pid]
		if !ok {
			return false
		}
		if padre.Nombre == nombreClaude {
			return true
		}
		vistos[pid] = true
		pid = padre.Padre
	}
	return false
}
