package audit

import (
	"fmt"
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

// Llamadas de red de Dart que esperan sin plazo si el servidor no responde (CERT-021, P-BOUNDED-CALLS).
var (
	llamadaHTTP = regexp.MustCompile(`\bhttp\s*\.\s*(get|post|put|patch|delete|head|read|readBytes)\s*\(`)
	clienteDio  = regexp.MustCompile(`\bDio\s*\(`)
	clienteIO   = regexp.MustCompile(`\bHttpClient\s*\(\s*\)`)
)

// RunDartChaosCheck revisa con beyond_limits las llamadas de red de los .dart de producción: package:http sin
// .timeout( en la misma sentencia, Dio sin connectTimeout ni receiveTimeout y HttpClient sin connectionTimeout.
func RunDartChaosCheck(cwd string) []Violation {
	var out []Violation
	walkProject(cwd, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !esDartPropio(d.Name()) {
			return nil
		}
		rel, _ := filepath.Rel(cwd, path)
		rel = filepath.ToSlash(rel)
		if esPruebaDeDart(rel) {
			return nil
		}
		datos, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		out = append(out, llamadasSinPlazo(rel, soloCodigoDart(string(datos)))...)
		return nil
	})
	return out
}

func llamadasSinPlazo(rel, codigo string) []Violation {
	var out []Violation
	agregar := func(inicio int, descripcion string) {
		linea := strings.Count(codigo[:inicio], "\n") + 1
		out = append(out, Violation{Category: "SECURITY", RuleID: "CERT-021-CHAOS-TOLERANCE", File: rel, Line: linea, Description: descripcion})
	}
	for _, m := range llamadaHTTP.FindAllStringIndex(codigo, -1) {
		if !strings.Contains(sentenciaDesde(codigo, m[0]), ".timeout(") {
			agregar(m[0], "Llamada de red sin plazo: si el servidor no responde, espera para siempre. Agrega .timeout(Duration) a la llamada.")
		}
	}
	// Un Dio lleva su plazo en su BaseOptions, o el archivo se lo pone después en dio.options.
	dioConfigurado := strings.Contains(codigo, ".options.connectTimeout") || strings.Contains(codigo, ".options.receiveTimeout")
	for _, m := range clienteDio.FindAllStringIndex(codigo, -1) {
		if !dioConfigurado && !strings.Contains(sentenciaDesde(codigo, m[0]), "Timeout") {
			agregar(m[0], "Dio sin plazo: por omisión espera para siempre. Dale connectTimeout y receiveTimeout en BaseOptions.")
		}
	}
	for _, m := range clienteIO.FindAllStringIndex(codigo, -1) {
		if !strings.Contains(codigo, "connectionTimeout") {
			agregar(m[0], "HttpClient sin plazo: por omisión espera para siempre. Dale connectionTimeout.")
		}
	}
	return out
}

// sentenciaDesde devuelve el código desde inicio hasta el ; que cierra la sentencia (fuera de paréntesis, corchetes y
// llaves), o hasta que se cierra lo que la contenía.
func sentenciaDesde(codigo string, inicio int) string {
	profundidad := 0
	for i := inicio; i < len(codigo); i++ {
		switch codigo[i] {
		case '(', '[', '{':
			profundidad++
		case ')', ']', '}':
			profundidad--
		}
		if profundidad < 0 || (profundidad == 0 && codigo[i] == ';') {
			return codigo[inicio:i]
		}
	}
	return codigo[inicio:]
}

// Complejidad de las funciones de Dart (CERT-031, P-SMALL-FUNCTIONS): el mismo límite y la misma cuenta que Go.
var (
	decisionDart       = regexp.MustCompile(`\b(if|for|while|case)\b|&&|\|\|`)
	noSonFuncionesDart = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "catch": true, "on": true}
)

// RunDartComplexityCheck revisa con enterprise cada función o método de los .dart de producción: 1 más cada if, for,
// while, case, && y ||, clausuras incluidas, con el límite de Go (limiteComplejidad).
func RunDartComplexityCheck(cwd string) []Violation {
	var out []Violation
	walkProject(cwd, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !esDartPropio(d.Name()) {
			return nil
		}
		rel, _ := filepath.Rel(cwd, path)
		rel = filepath.ToSlash(rel)
		if esPruebaDeDart(rel) {
			return nil
		}
		datos, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		out = append(out, funcionesComplejas(rel, soloCodigoDart(string(datos)))...)
		return nil
	})
	return out
}

func funcionesComplejas(rel, codigo string) []Violation {
	var out []Violation
	for i := 0; i < len(codigo); i++ {
		if codigo[i] != '{' {
			continue
		}
		nombre, inicio := funcionQueAbre(codigo, i)
		if nombre == "" {
			continue
		}
		fin := cierreDe(codigo, i)
		complejidad := 1 + len(decisionDart.FindAllStringIndex(codigo[i:fin], -1))
		if complejidad <= limiteComplejidad {
			continue
		}
		out = append(out, Violation{Category: "CLEAN-CODE", RuleID: "CERT-031-CYCLOMATIC-LIMIT", File: rel,
			Line:        strings.Count(codigo[:inicio], "\n") + 1,
			Description: fmt.Sprintf("Complejidad ciclomática %d > %d en %s: divide la lógica en funciones más chicas.", complejidad, limiteComplejidad, nombre)})
		i = fin
	}
	return out
}

// funcionQueAbre: si la llave en pos abre el cuerpo de una función con nombre («nombre(…) {», con async, async* o sync*
// en medio), devuelve el nombre y dónde empieza; si es de un if, un for, una clase o una clausura, devuelve "".
func funcionQueAbre(codigo string, pos int) (string, int) {
	antes := strings.TrimRight(codigo[:pos], " \t\r\n")
	for _, modificador := range []string{"async*", "sync*", "async"} {
		antes = strings.TrimRight(strings.TrimSuffix(antes, modificador), " \t\r\n")
	}
	if !strings.HasSuffix(antes, ")") {
		return "", 0
	}
	abre := aperturaDe(antes, len(antes)-1)
	if abre < 0 {
		return "", 0
	}
	cabecera := strings.TrimRight(antes[:abre], " \t\r\n")
	if strings.HasSuffix(cabecera, ">") {
		cabecera = strings.TrimRight(cabecera[:strings.LastIndex(cabecera, "<")], " \t\r\n")
	}
	inicio := len(cabecera)
	for inicio > 0 && esLetraDeNombre(cabecera[inicio-1]) {
		inicio--
	}
	nombre := cabecera[inicio:]
	if nombre == "" || noSonFuncionesDart[nombre] || (nombre[0] >= '0' && nombre[0] <= '9') {
		return "", 0
	}
	return nombre, inicio
}

func esLetraDeNombre(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// aperturaDe busca hacia atrás el paréntesis que abre el que cierra en pos; -1 si no está.
func aperturaDe(codigo string, pos int) int {
	profundidad := 0
	for i := pos; i >= 0; i-- {
		switch codigo[i] {
		case ')':
			profundidad++
		case '(':
			profundidad--
		}
		if profundidad == 0 {
			return i
		}
	}
	return -1
}

// cierreDe devuelve dónde se cierra la llave que abre en pos (o el final del código).
func cierreDe(codigo string, pos int) int {
	profundidad := 0
	for i := pos; i < len(codigo); i++ {
		switch codigo[i] {
		case '{':
			profundidad++
		case '}':
			profundidad--
		}
		if profundidad == 0 {
			return i
		}
	}
	return len(codigo)
}
