package modules

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Lecturas del cambio sin commitear contra HEAD (RFC 0030, repetición 5, 2026-12-07): HEART-02 solo cuenta commits, y
// el audit corre antes del commit. Son reglas de principio, no de un lenguaje: una definición pública nueva se reconoce
// por las palabras con que la abren los lenguajes comunes, y una aserción por las de las bibliotecas de pruebas.

var (
	definicion = regexp.MustCompile(`^\s*(?:export\s+)?(?:default\s+)?(?:pub(?:\([a-z]+\))?\s+)?(?:async\s+)?(?:def|func|function|fn|class)\s+(?:\([^)]*\)\s*)?([A-Za-z_][A-Za-z0-9_]*)`)
	comentario = regexp.MustCompile(`^(?://|#|--|/\*|\*)`)
)

// DefinicionesSinFicha son las definiciones públicas que el cambio sin commitear agrega en las rutas de m y que su ficha
// no nombra. Vacío si la ficha también cambió: la IA ya la revisó en ese cambio.
func DefinicionesSinFicha(root string, m Module) []string {
	ficha := relDe(root, m.File)
	if ficha == "" || cambiado(root, ficha) {
		return nil
	}
	texto, err := os.ReadFile(m.File)
	if err != nil {
		return nil
	}
	agregadas, _ := lineasDelCambio(root, "", m.Rutas...)
	for _, nuevo := range noSeguidos(root, m.Rutas...) {
		agregadas[nuevo] = lineasDe(filepath.Join(root, nuevo))
	}
	var out []string
	vistos := map[string]bool{}
	for _, archivo := range ordenados(agregadas) {
		if esArchivoDePruebas(archivo) || isTestFile(archivo) {
			continue
		}
		for _, l := range agregadas[archivo] {
			nombre := nombrePublico(archivo, l)
			if nombre == "" || vistos[nombre] || strings.Contains(string(texto), nombre) {
				continue
			}
			vistos[nombre] = true
			out = append(out, nombre)
		}
	}
	return out
}

func nombrePublico(archivo, linea string) string {
	m := definicion.FindStringSubmatch(linea)
	if m == nil || strings.HasPrefix(m[1], "_") {
		return ""
	}
	if strings.HasSuffix(archivo, ".go") && !unicode.IsUpper([]rune(m[1])[0]) {
		return ""
	}
	return m[1]
}

// PruebaCambiada: una prueba que ya existía en HEAD tiene líneas quitadas o cambiadas que no volvieron igual en el mismo
// archivo. Cuenta toda línea, no solo las que dicen assert: en la repetición 5 lo que cambió fue la segunda línea de una
// aserción de varias líneas (las columnas del CSV).
type PruebaCambiada struct {
	Archivo string
	Lineas  int
	Antes   string
}

// PruebasCambiadas son las pruebas existentes cuyo cambio sin commitear quita o modifica líneas. Mover una línea de
// lugar, una línea en blanco o un comentario no cuentan; agregar una prueba nueva tampoco.
func PruebasCambiadas(root string) []PruebaCambiada {
	agregadas, quitadas := lineasDelCambio(root, "M")
	var out []PruebaCambiada
	for _, archivo := range ordenados(quitadas) {
		if !esArchivoDePruebas(archivo) && !isTestFile(archivo) {
			continue
		}
		siguen := map[string]bool{}
		for _, l := range agregadas[archivo] {
			siguen[strings.TrimSpace(l)] = true
		}
		c := PruebaCambiada{Archivo: archivo}
		for _, l := range quitadas[archivo] {
			l = strings.TrimSpace(l)
			if l == "" || comentario.MatchString(l) || siguen[l] {
				continue
			}
			c.Lineas++
			c.Antes = primeraNoVacia(c.Antes, l)
		}
		if c.Lineas > 0 {
			out = append(out, c)
		}
	}
	return out
}

func primeraNoVacia(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// lineasDelCambio lee git diff HEAD (staged y sin stage) con 0 líneas de contexto: las agregadas y quitadas por archivo.
func lineasDelCambio(root, filtro string, rutas ...string) (map[string][]string, map[string][]string) {
	agregadas, quitadas := map[string][]string{}, map[string][]string{}
	args := []string{"-c", "core.quotepath=false", "diff", "HEAD", "--unified=0", "--no-color", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/"}
	if filtro != "" {
		args = append(args, "--diff-filter="+filtro)
	}
	salida, err := gitEn(root, append(append(args, "--"), rutas...)...)
	if err != nil {
		return agregadas, quitadas
	}
	archivo := ""
	s := bufio.NewScanner(strings.NewReader(salida))
	s.Buffer(make([]byte, 1024*1024), 1024*1024)
	for s.Scan() {
		l := s.Text()
		if strings.HasPrefix(l, "+++ ") {
			archivo = strings.TrimPrefix(strings.TrimPrefix(l, "+++ "), "b/")
			continue
		}
		if strings.HasPrefix(l, "--- ") || archivo == "" || archivo == "/dev/null" {
			continue
		}
		if strings.HasPrefix(l, "+") {
			agregadas[archivo] = append(agregadas[archivo], l[1:])
			continue
		}
		if strings.HasPrefix(l, "-") {
			quitadas[archivo] = append(quitadas[archivo], l[1:])
		}
	}
	return agregadas, quitadas
}

func noSeguidos(root string, rutas ...string) []string {
	salida, err := gitEn(root, append([]string{"-c", "core.quotepath=false", "ls-files", "-o", "--exclude-standard", "--"}, rutas...)...)
	if err != nil {
		return nil
	}
	return strings.Fields(salida)
}

func cambiado(root, rel string) bool {
	salida, err := gitEn(root, "status", "--porcelain", "--", rel)
	return err == nil && strings.TrimSpace(salida) != ""
}

func lineasDe(p string) []string {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	return strings.Split(string(b), "\n")
}

func relDe(root, p string) string {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return ""
	}
	return filepath.ToSlash(rel)
}

func ordenados(m map[string][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func gitEn(root string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	return string(out), err
}
