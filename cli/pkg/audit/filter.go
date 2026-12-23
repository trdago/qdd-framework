package audit

import (
	"bufio"
	"os"
	"regexp"
	"strings"
)

// FilterIgnoredViolations revisa la línea anterior de cada violación en el código fuente
// para ver si tiene un comentario de ignorado, ej: // qdd:ignore CERT-031
func FilterIgnoredViolations(violations []Violation) []Violation {
	var filtered []Violation

	for _, v := range violations {
		if shouldKeepViolation(v) {
			filtered = append(filtered, conIgnoreDeOtraRegla(v))
		}
	}

	return filtered
}

func shouldKeepViolation(v Violation) bool {
	if v.File == "" || v.Line < 1 {
		return true
	}

	file, err := os.Open(v.File)
	if err != nil {
		return true
	}
	defer file.Close()

	return !hasIgnoreComment(file, v)
}

func hasIgnoreComment(file *os.File, v Violation) bool {
	scanner := bufio.NewScanner(file)
	currentLine := 1
	for scanner.Scan() {
		if currentLine > v.Line {
			break
		}
		// en la misma línea o en las 5 anteriores, con el comentario de cualquier lenguaje (//, #, --) (FND-389)
		if currentLine >= v.Line-5 && strings.Contains(scanner.Text(), "qdd:ignore "+v.RuleID) {
			return true
		}
		currentLine++
	}
	return false
}

// conIgnoreDeOtraRegla: si junto a la línea hay un qdd:ignore de otra regla, el mensaje lo dice; sin eso parece que el
// ignore no funcionó (FND-394).
func conIgnoreDeOtraRegla(v Violation) Violation {
	if v.File == "" || v.Line < 1 {
		return v
	}
	content, err := os.ReadFile(v.File)
	if err != nil {
		return v
	}
	lineas := strings.Split(string(content), "\n")
	for i := max(v.Line-6, 0); i < min(v.Line, len(lineas)); i++ {
		m := ignoreRegex.FindString(lineas[i])
		if m == "" {
			continue
		}
		v.Description += " (el «" + m + "» de al lado es de otra regla y no cubre esta)"
		return v
	}
	return v
}

var ignoreRegex = regexp.MustCompile(`qdd:ignore [A-Za-z0-9_-]+`)
