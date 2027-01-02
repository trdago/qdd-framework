package estado

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Rule: Prohibido usar 'else'
// FND-409 (qdd-movile, 2026-12-25): un ⏳ que pide decidir entre opciones las traía solo en el texto («(1)… (2)…»,
// «… (recomendado) / …»), y el teléfono no tenía con qué botones contestarlo. Las opciones van aparte (Cambio.Opciones,
// una por botón) y el panel y el teléfono las muestran antes de «Todavía no» y «Ya no va». Una pregunta a la persona que
// las enumera en el texto sin darlas aparte no se escribe: la IA recibe cómo escribirla.

const (
	// MinOpciones y MaxOpciones: un ⏳ con opciones trae entre dos y seis, como para elegir de un vistazo.
	MinOpciones = 2
	MaxOpciones = 6
	// MaxOpcion es el largo de un botón.
	MaxOpcion = 60
)

var (
	numeradas    = regexp.MustCompile(`(?:^|\s)\(?([1-9]|[a-c])\)`)
	recomendada  = regexp.MustCompile(`(?i)\(recomendad[oa]\)`)
	separadorOps = "|"
)

// ListaDeOpciones lee «A | B | C» (el CLI y qdd_estado): sin espacios de más ni opciones vacías.
func ListaDeOpciones(texto string) []string {
	var out []string
	for _, o := range strings.Split(texto, separadorOps) {
		if o = strings.TrimSpace(o); o != "" {
			out = append(out, o)
		}
	}
	return out
}

// FaltaOpciones dice por qué las opciones de un cambio no se pueden escribir así ("" si se puede).
func FaltaOpciones(c Cambio) string {
	pregunta := DeLaPersona(c.DeQuien) && NormalizarEstado(c.Estado) == Espera && preguntaEscrita.MatchString(c.Bloqueo)
	if len(c.Opciones) == 0 && pregunta && enumeraOpciones(c.Bloqueo) {
		return "la pregunta enumera opciones en el texto: van aparte en opciones, una por botón («Con yt-dlp | A mano | Sin " +
			"ellos»), con pide decidir. Así la persona elige desde el teléfono; deja en el bloqueo solo la pregunta"
	}
	if len(c.Opciones) == 0 || NormalizarEstado(c.Estado) != Espera {
		return ""
	}
	if !pregunta || c.Pide != PideDecidir {
		return "opciones van solo en un ⏳ que le pregunta algo a la persona (¿…?) con pide decidir"
	}
	return faltaEnLasOpciones(c.Opciones)
}

func faltaEnLasOpciones(opciones []string) string {
	limpias := limpiarOpciones(opciones)
	if len(limpias) != len(opciones) {
		return "una opción vacía: cada una es el texto de un botón"
	}
	if len(limpias) < MinOpciones || len(limpias) > MaxOpciones {
		return "un ⏳ trae entre " + strconv.Itoa(MinOpciones) + " y " + strconv.Itoa(MaxOpciones) + " opciones (trae " + strconv.Itoa(len(limpias)) + ")"
	}
	vistas := map[string]bool{}
	for _, o := range limpias {
		if utf8.RuneCountInString(o) > MaxOpcion {
			return "la opción «" + o + "» pasa de " + strconv.Itoa(MaxOpcion) + " caracteres: el detalle va en la pregunta"
		}
		if vistas[strings.ToLower(o)] {
			return "la opción «" + o + "» está repetida"
		}
		vistas[strings.ToLower(o)] = true
	}
	return ""
}

// enumeraOpciones: desde la primera pregunta, dos opciones numeradas («(1)», «2)», «(a)»…) o una marcada recomendada.
func enumeraOpciones(bloqueo string) bool {
	inicio := preguntaEscrita.FindStringIndex(bloqueo)
	if inicio == nil {
		return false
	}
	resto := bloqueo[inicio[0]:]
	return recomendada.MatchString(resto) || len(numeradas.FindAllString(resto, -1)) >= MinOpciones
}

func limpiarOpciones(opciones []string) []string {
	var out []string
	for _, o := range opciones {
		if o = strings.TrimSpace(o); o != "" {
			out = append(out, o)
		}
	}
	return out
}

// opcionesDe es lo que se guarda: solo mientras la celda espera.
func opcionesDe(c Cambio, estado string) []string {
	if estado != Espera {
		return nil
	}
	return limpiarOpciones(c.Opciones)
}
