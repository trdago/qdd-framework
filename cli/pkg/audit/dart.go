package audit

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// Detectores de Dart (sigue de MEJ-140). Sin el SDK de Dart: un lector propio separa el código de los comentarios y
// los textos, y las reglas miran línea por línea lo que queda. Las mismas reglas que Go, con los mismos RuleID; la
// persona eligió (modo goal, opción recomendada, 2026-12-08) que bloqueen igual que en Go.

var (
	elseDeDart        = regexp.MustCompile(`\belse\b`)
	importDePruebas   = regexp.MustCompile(`^\s*(import|export)\s+['"]package:(test|flutter_test|mockito|mocktail|integration_test)/`)
	claseMock         = regexp.MustCompile(`\bclass\s+\w*Mock\w*`)
	sqlArmadoConTexto = regexp.MustCompile(`\b(rawQuery|rawInsert|rawUpdate|rawDelete|execute)\s*\(\s*(r?['"])[^'"]*(\$|['"]\s*\+)`)
)

// RunDartCheck revisa los .dart del proyecto: CLEAN-01 y CLEAN-02 con clean_code, OWASP-A02 y A03 con owasp.
func RunDartCheck(cwd string, limpio, owasp bool) []Violation {
	var out []Violation
	if !limpio && !owasp {
		return nil
	}
	walkProject(cwd, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !esDartPropio(d.Name()) {
			return nil
		}
		datos, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(cwd, path)
		out = append(out, revisarDart(filepath.ToSlash(rel), string(datos), limpio, owasp)...)
		return nil
	})
	return out
}

// esDartPropio: un .dart escrito a mano; lo que genera build_runner (.g, .freezed, .mocks) no lo escribe nadie.
func esDartPropio(nombre string) bool {
	if !strings.HasSuffix(nombre, ".dart") {
		return false
	}
	for _, generado := range []string{".g.dart", ".freezed.dart", ".mocks.dart", ".gr.dart"} {
		if strings.HasSuffix(nombre, generado) {
			return false
		}
	}
	return true
}

// esPruebaDeDart: además de *_test.dart, Flutter guarda pruebas y sus ayudas en test/, integration_test/ y test_driver/.
func esPruebaDeDart(rel string) bool {
	if modules.EsArchivoDePruebas(rel) {
		return true
	}
	ruta := "/" + rel
	return strings.Contains(ruta, "/test/") || strings.Contains(ruta, "/integration_test/") || strings.Contains(ruta, "/test_driver/")
}

func revisarDart(rel, texto string, limpio, owasp bool) []Violation {
	originales := strings.Split(texto, "\n")
	codigo := strings.Split(soloCodigoDart(texto), "\n")
	prueba := esPruebaDeDart(rel)
	var out []Violation
	for i, linea := range codigo {
		original := originales[i]
		agregar := func(regla, categoria, descripcion string) {
			out = append(out, Violation{Category: categoria, RuleID: regla, File: rel, Line: i + 1, Description: descripcion})
		}
		if limpio && elseDeDart.MatchString(linea) {
			agregar("CLEAN-01-NO-ELSE", "CLEAN-CODE", "Uso de 'else': resuélvelo con una cláusula de guarda (salida temprana). Por qué: "+modules.PorQueCeroElse+".")
		}
		if limpio && !prueba && importDePruebas.MatchString(original) {
			agregar("CLEAN-02-NO-TEST-IN-PROD", "CLEAN-CODE", "Zero-Mocks: importación de un paquete de pruebas en código de producción.")
		}
		if limpio && !prueba && claseMock.MatchString(linea) {
			agregar("CLEAN-02-NO-TEST-IN-PROD", "CLEAN-CODE", "Zero-Mocks: una clase con 'Mock' en el nombre está en código de producción.")
		}
		if owasp && !prueba && strings.TrimSpace(linea) != "" && pareceSecreto(original) {
			agregar("OWASP-A02-CRYPTOGRAPHY", "OWASP", "Un secreto escrito en el código: léelo del entorno o de un almacén de secretos.")
		}
		if owasp && sqlArmadoConTexto.MatchString(original) {
			agregar("OWASP-A03-INJECTION", "OWASP", "SQL armado con texto (interpolación o +): pasa los valores como parámetros (?, [valores]).")
		}
	}
	return out
}

// soloCodigoDart devuelve el texto con comentarios y textos en blanco (los saltos de línea se quedan, para que los
// números de línea calcen). Lo de ${…} dentro de un texto es código. Los comentarios /* */ se anidan, como en Dart.
func soloCodigoDart(texto string) string {
	l := lectorDart{fuente: []rune(texto)}
	l.salida = make([]rune, len(l.fuente))
	copy(l.salida, l.fuente)
	l.codigo(false)
	return string(l.salida)
}

type lectorDart struct {
	fuente, salida []rune
	i              int
}

func (l *lectorDart) borrar(desde, hasta int) {
	for k := desde; k < hasta && k < len(l.salida); k++ {
		if l.salida[k] != '\n' {
			l.salida[k] = ' '
		}
	}
}

func (l *lectorDart) sigue(s string) bool {
	return strings.HasPrefix(string(l.fuente[l.i:min(l.i+len(s), len(l.fuente))]), s)
}

// codigo lee código hasta el final o, dentro de ${…}, hasta su } de cierre.
func (l *lectorDart) codigo(interpolacion bool) {
	llaves := 0
	for l.i < len(l.fuente) {
		c := l.fuente[l.i]
		switch {
		case l.sigue("//"):
			l.comentarioDeLinea()
		case l.sigue("/*"):
			l.comentarioDeBloque()
		case c == '\'' || c == '"':
			l.texto(false)
		case c == 'r' && l.i+1 < len(l.fuente) && (l.fuente[l.i+1] == '\'' || l.fuente[l.i+1] == '"') && !l.letraAntes():
			l.i++
			l.texto(true)
		case c == '{':
			llaves++
			l.i++
		case c == '}' && interpolacion && llaves == 0:
			l.i++
			return
		case c == '}':
			llaves--
			l.i++
		default:
			l.i++
		}
	}
}

func (l *lectorDart) letraAntes() bool {
	if l.i == 0 {
		return false
	}
	p := l.fuente[l.i-1]
	return p == '_' || p == '$' || (p >= 'a' && p <= 'z') || (p >= 'A' && p <= 'Z') || (p >= '0' && p <= '9')
}

func (l *lectorDart) comentarioDeLinea() {
	desde := l.i
	for l.i < len(l.fuente) && l.fuente[l.i] != '\n' {
		l.i++
	}
	l.borrar(desde, l.i)
}

func (l *lectorDart) comentarioDeBloque() {
	desde, nivel := l.i, 0
	for l.i < len(l.fuente) {
		if l.sigue("/*") {
			nivel++
			l.i += 2
			continue
		}
		if l.sigue("*/") {
			nivel--
			l.i += 2
			if nivel == 0 {
				break
			}
			continue
		}
		l.i++
	}
	l.borrar(desde, l.i)
}

// texto lee un literal desde su comilla de apertura: simple o triple, crudo o con escapes e interpolación.
func (l *lectorDart) texto(crudo bool) {
	comilla := string(l.fuente[l.i])
	if l.sigue(strings.Repeat(comilla, 3)) {
		comilla = strings.Repeat(comilla, 3)
	}
	l.i += len(comilla)
	desde := l.i
	for l.i < len(l.fuente) {
		if l.sigue(comilla) {
			l.borrar(desde, l.i)
			l.i += len(comilla)
			return
		}
		if len(comilla) == 1 && l.fuente[l.i] == '\n' {
			l.borrar(desde, l.i)
			return
		}
		if !crudo && l.fuente[l.i] == '\\' {
			l.i += 2
			continue
		}
		if !crudo && l.sigue("${") {
			l.borrar(desde, l.i)
			l.i += 2
			l.codigo(true)
			desde = l.i
			continue
		}
		l.i++
	}
	l.borrar(desde, l.i)
}
