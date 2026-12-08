// Package mutantes mete errores pequeños en las líneas que cambiaron y mira si las pruebas los atrapan (RFC 0031,
// fase 1). Las operaciones son de texto, iguales para cualquier lenguaje: no hace falta instalar nada por proyecto.
package mutantes

import (
	"path/filepath"
	"strconv"
	"strings"
)

// Rule: Prohibido usar 'else'

// Mutante es un error pequeño en una línea: Antes es la línea como está y Despues, con el error puesto.
type Mutante struct {
	Archivo  string `json:"archivo"`
	Linea    int    `json:"linea"`
	Antes    string `json:"antes"`
	Despues  string `json:"despues"`
	Operador string `json:"operador"`
}

type cambio struct{ de, a string }

type operador struct {
	nombre   string
	cambios  []cambio
	palabras bool
}

// operadores en el orden en que se prueban: el primero que calce en la línea es su mutante.
var operadores = []operador{
	{nombre: "comparacion", cambios: []cambio{{"===", "!=="}, {"!==", "==="}, {"<=", "<"}, {">=", ">"}, {"==", "!="}, {"!=", "=="}, {" < ", " <= "}, {" > ", " >= "}}},
	{nombre: "logico", cambios: []cambio{{"&&", "||"}, {"||", "&&"}, {" and ", " or "}, {" or ", " and "}}},
	{nombre: "aritmetica", cambios: []cambio{{" + ", " - "}, {" - ", " + "}}},
	{nombre: "booleano", palabras: true, cambios: []cambio{{"true", "false"}, {"false", "true"}, {"True", "False"}, {"False", "True"}}},
}

// noSeMutan son los comienzos de línea que no tienen lógica que romper: importaciones, paquetes y comentarios.
var noSeMutan = []string{"import ", "from ", "package ", "using ", "#", "//", "/*", "*", "--", "@"}

// DeLinea da el mutante de una línea, o false si no hay nada que mutar fuera de las comillas y los comentarios.
func DeLinea(archivo string, n int, linea string) (Mutante, bool) {
	limpia := strings.TrimSpace(linea)
	if limpia == "" || empiezaCon(limpia, noSeMutan) {
		return Mutante{}, false
	}
	fuera := codigoFuera(archivo, linea)
	for _, op := range operadores {
		if despues, ok := aplicar(linea, fuera, op); ok {
			return Mutante{Archivo: archivo, Linea: n, Antes: linea, Despues: despues, Operador: op.nombre}, true
		}
	}
	if despues, ok := otroNumero(linea, fuera); ok {
		return Mutante{Archivo: archivo, Linea: n, Antes: linea, Despues: despues, Operador: "numero"}, true
	}
	return Mutante{}, false
}

func empiezaCon(s string, prefijos []string) bool {
	for _, p := range prefijos {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// codigoFuera marca cada byte que es código: ni entre comillas ni después de un comentario al final de la línea.
func codigoFuera(archivo, linea string) []bool {
	fuera := make([]bool, len(linea))
	comentario := "//"
	if strings.EqualFold(filepath.Ext(archivo), ".py") {
		comentario = "#"
	}
	var comilla byte
	for i := 0; i < len(linea); i++ {
		c := linea[i]
		if comilla != 0 {
			i += escapado(linea, i, comilla)
			comilla = cerrar(c, comilla)
			continue
		}
		if strings.HasPrefix(linea[i:], comentario) {
			return fuera
		}
		if c == '"' || c == '\'' || c == '`' {
			comilla = c
			continue
		}
		fuera[i] = true
	}
	return fuera
}

func escapado(linea string, i int, comilla byte) int {
	if linea[i] == '\\' && comilla != '`' && i+1 < len(linea) {
		return 1
	}
	return 0
}

func cerrar(c, comilla byte) byte {
	if c == comilla {
		return 0
	}
	return comilla
}

func aplicar(linea string, fuera []bool, op operador) (string, bool) {
	for _, c := range op.cambios {
		if i := buscar(linea, fuera, c.de, op.palabras); i >= 0 {
			return linea[:i] + c.a + linea[i+len(c.de):], true
		}
	}
	return "", false
}

// buscar da la primera aparición de s que es código entero; con palabras, además con bordes de palabra.
func buscar(linea string, fuera []bool, s string, palabras bool) int {
	for desde := 0; desde < len(linea); {
		i := strings.Index(linea[desde:], s)
		if i < 0 {
			return -1
		}
		i += desde
		if todoFuera(fuera, i, len(s)) && (!palabras || conBordes(linea, i, len(s))) {
			return i
		}
		desde = i + 1
	}
	return -1
}

func todoFuera(fuera []bool, i, n int) bool {
	for k := i; k < i+n; k++ {
		if !fuera[k] {
			return false
		}
	}
	return true
}

func conBordes(linea string, i, n int) bool {
	return (i == 0 || !esDeNombre(linea[i-1])) && (i+n >= len(linea) || !esDeNombre(linea[i+n]))
}

func esDeNombre(c byte) bool {
	return c == '_' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// otroNumero suma 1 al primer entero suelto de la línea (no parte de un nombre, ni de 3_000 ni de 1.5).
func otroNumero(linea string, fuera []bool) (string, bool) {
	for i := 0; i < len(linea); i++ {
		if !fuera[i] || linea[i] < '0' || linea[i] > '9' || i > 0 && esDeNombre(linea[i-1]) {
			continue
		}
		fin := i
		for fin < len(linea) && linea[fin] >= '0' && linea[fin] <= '9' {
			fin++
		}
		if fin < len(linea) && esDeNombre(linea[fin]) {
			i = fin
			continue
		}
		n, err := strconv.Atoi(linea[i:fin])
		if err != nil {
			return "", false
		}
		return linea[:i] + strconv.Itoa(n+1) + linea[fin:], true
	}
	return "", false
}

// Elegir toma hasta max mutantes repartidos parejo del primero al último, siempre los mismos; max 0 es sin tope.
func Elegir(todos []Mutante, max int) []Mutante {
	if max <= 0 || len(todos) <= max {
		return todos
	}
	if max == 1 {
		return todos[:1]
	}
	out := make([]Mutante, 0, max)
	for k := 0; k < max; k++ {
		out = append(out, todos[k*(len(todos)-1)/(max-1)])
	}
	return out
}

// EnBloque marca las líneas (desde 1) que están dentro de un texto o comentario de varias líneas, o que lo abren o lo
// cierran: """ y ”' en Python; /* */ y la comilla invertida (plantillas de JS, textos crudos de Go) en lo demás. Una
// línea suelta no sabe que está dentro de uno; el archivo entero sí.
func EnBloque(archivo, contenido string) map[int]bool {
	py := strings.EqualFold(filepath.Ext(archivo), ".py")
	out := map[int]bool{}
	linea, fin := 1, ""
	var comilla byte
	for i := 0; i < len(contenido); i++ {
		c := contenido[i]
		if c == '\n' {
			linea, comilla = linea+1, 0
			continue
		}
		if fin != "" {
			out[linea] = true
			i, fin = cerrarBloque(contenido, i, fin)
			continue
		}
		if comilla != 0 {
			i, comilla = enTexto(contenido, i, comilla)
			continue
		}
		if abre := abridor(contenido[i:], py); abre != "" {
			out[linea], fin = true, cierreDe(abre)
			i += len(abre) - 1
			continue
		}
		if comentarioDeLinea(contenido[i:], py) {
			i = finDeLinea(contenido, i)
			continue
		}
		if c == '"' || c == '\'' {
			comilla = c
		}
	}
	return out
}

func cerrarBloque(contenido string, i int, fin string) (int, string) {
	if strings.HasPrefix(contenido[i:], fin) {
		return i + len(fin) - 1, ""
	}
	return i, fin
}

func enTexto(contenido string, i int, comilla byte) (int, byte) {
	if contenido[i] == '\\' {
		return i + 1, comilla
	}
	return i, cerrar(contenido[i], comilla)
}

func abridor(resto string, py bool) string {
	abridores := []string{"/*", "`"}
	if py {
		abridores = []string{`"""`, "'''"}
	}
	for _, a := range abridores {
		if strings.HasPrefix(resto, a) {
			return a
		}
	}
	return ""
}

func cierreDe(abre string) string {
	if abre == "/*" {
		return "*/"
	}
	return abre
}

func comentarioDeLinea(resto string, py bool) bool {
	if py {
		return strings.HasPrefix(resto, "#")
	}
	return strings.HasPrefix(resto, "//")
}

// finDeLinea da el índice anterior al próximo salto de línea, para que el ciclo lo cuente.
func finDeLinea(contenido string, i int) int {
	j := strings.IndexByte(contenido[i:], '\n')
	if j < 0 {
		return len(contenido)
	}
	return i + j - 1
}
