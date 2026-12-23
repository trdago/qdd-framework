// Package arquitectura lee las dependencias entre capas (RFC 0033): las importaciones de cada archivo, en cualquier
// lenguaje, y si una importación es infraestructura (base de datos, HTTP, ORM, colas, disco o entorno).
package arquitectura

import (
	_ "embed"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Rule: Prohibido usar 'else'

// Importacion es lo que un archivo importa y en qué línea.
type Importacion struct {
	Linea   int
	Destino string
}

var lenguajes = map[string]string{
	".go": "go", ".py": "python", ".js": "js", ".jsx": "js", ".mjs": "js", ".cjs": "js", ".ts": "js", ".tsx": "js",
	".java": "java", ".kt": "java", ".dart": "dart", ".rs": "rust", ".php": "php",
}

// LenguajeDe es el lenguaje que el detector sabe leer, o "" si no lo lee.
func LenguajeDe(ruta string) string { return lenguajes[strings.ToLower(filepath.Ext(ruta))] }

var (
	comentarioDe = regexp.MustCompile(`^\s*(#|//|/\*|\*)`)
	goSola       = regexp.MustCompile(`^\s*import\s+(?:[\w.]+\s+)?"([^"]+)"`)
	goBloque     = regexp.MustCompile(`^\s*import\s*\(\s*$`)
	goEnBloque   = regexp.MustCompile(`^\s*(?:[\w.]+\s+)?"([^"]+)"`)
	pyImport     = regexp.MustCompile(`^\s*import\s+(.+)$`)
	pyFrom       = regexp.MustCompile(`^\s*from\s+([\w.]+)\s+import\s+([\w*]+)`)
	jsImport     = regexp.MustCompile(`^\s*(?:import|export)\b[^'"]*?\bfrom\s*['"]([^'"]+)['"]|^\s*import\s*['"]([^'"]+)['"]|\brequire\(\s*['"]([^'"]+)['"]\s*\)`)
	javaImport   = regexp.MustCompile(`^\s*import\s+(?:static\s+)?([\w.*]+)`)
	dartImport   = regexp.MustCompile(`^\s*(?:import|export)\s+['"]([^'"]+)['"]`)
	rustUse      = regexp.MustCompile(`^\s*(?:pub\s+)?use\s+([\w:]+)`)
	phpUse       = regexp.MustCompile(`^\s*use\s+([\w\\]+)`)
)

// Importaciones son las importaciones del archivo, en orden, sin las que están en un comentario.
func Importaciones(ruta, fuente string) []Importacion {
	lenguaje := LenguajeDe(ruta)
	if lenguaje == "" {
		return nil
	}
	var out []Importacion
	enBloque := false
	for i, linea := range strings.Split(fuente, "\n") {
		if comentarioDe.MatchString(linea) {
			continue
		}
		destinos, bloque := destinosDe(lenguaje, linea, enBloque)
		enBloque = bloque
		for _, d := range destinos {
			out = append(out, Importacion{Linea: i + 1, Destino: d})
		}
	}
	return out
}

// destinosDe lee una línea; enBloque es el import ( … ) de Go.
func destinosDe(lenguaje, linea string, enBloque bool) ([]string, bool) {
	if lenguaje == "go" {
		return destinosGo(linea, enBloque)
	}
	if lenguaje == "python" {
		return destinosPython(linea), false
	}
	re := map[string]*regexp.Regexp{"js": jsImport, "java": javaImport, "dart": dartImport, "rust": rustUse, "php": phpUse}[lenguaje]
	return primerGrupo(re.FindStringSubmatch(linea)), false
}

func destinosGo(linea string, enBloque bool) ([]string, bool) {
	if enBloque && strings.TrimSpace(linea) == ")" {
		return nil, false
	}
	if enBloque {
		return primerGrupo(goEnBloque.FindStringSubmatch(linea)), true
	}
	if goBloque.MatchString(linea) {
		return nil, true
	}
	return primerGrupo(goSola.FindStringSubmatch(linea)), false
}

func destinosPython(linea string) []string {
	if m := pyFrom.FindStringSubmatch(linea); m != nil {
		if strings.Trim(m[1], ".") == "" {
			return []string{m[1] + m[2]}
		}
		return []string{m[1]}
	}
	m := pyImport.FindStringSubmatch(linea)
	if m == nil {
		return nil
	}
	var out []string
	for _, parte := range strings.Split(m[1], ",") {
		if campos := strings.Fields(parte); len(campos) > 0 {
			out = append(out, campos[0])
		}
	}
	return out
}

func primerGrupo(m []string) []string {
	for _, g := range m[min(1, len(m)):] {
		if g != "" {
			return []string{g}
		}
	}
	return nil
}

//go:embed infraestructura.yaml
var infraestructuraYAML []byte

type listaDeInfraestructura struct {
	Sep      string   `yaml:"sep"`
	Entradas []string `yaml:"entradas"`
}

// infraestructura es la lista embebida; si no se pudiera leer queda vacía, y TestInfraestructura_LaListaSeLee lo atrapa.
var infraestructura = func() map[string]listaDeInfraestructura {
	var out map[string]listaDeInfraestructura
	yaml.Unmarshal(infraestructuraYAML, &out)
	return out
}()

// EsInfraestructura dice si la importación es base de datos, HTTP, ORM, colas, disco o entorno en ese lenguaje.
func EsInfraestructura(ruta, destino string) bool {
	lista, ok := infraestructura[LenguajeDe(ruta)]
	if !ok {
		return false
	}
	destino = strings.TrimPrefix(destino, "node:")
	for _, e := range lista.Entradas {
		if calza(destino, e, lista.Sep) {
			return true
		}
	}
	return false
}

func calza(destino, entrada, sep string) bool {
	if destino == entrada || strings.HasPrefix(destino, entrada+sep) {
		return true
	}
	abierta := strings.HasSuffix(entrada, "_") || strings.HasSuffix(entrada, "/") || strings.HasSuffix(entrada, sep)
	return abierta && strings.HasPrefix(destino, entrada)
}

// Resolver lleva una importación a una ruta del proyecto (relativa a root), si apunta adentro del proyecto: rutas
// relativas, el módulo de go.mod, el paquete de pubspec.yaml, crate:: y los módulos de Python con puntos. Lo de afuera
// (una librería) no se resuelve.
func Resolver(root, archivo, destino string) (string, bool) {
	dir := filepath.Dir(archivo)
	lenguaje := LenguajeDe(archivo)
	if strings.HasPrefix(destino, "./") || strings.HasPrefix(destino, "../") {
		return limpia(filepath.Join(dir, destino))
	}
	if lenguaje == "python" {
		return resolverPython(dir, destino)
	}
	if lenguaje == "go" {
		modulo := primeraLinea(root, "go.mod", "module ")
		return quitarPrefijo(destino, modulo+"/", "")
	}
	if lenguaje == "dart" {
		paquete := primeraLinea(root, "pubspec.yaml", "name:")
		return quitarPrefijo(destino, "package:"+paquete+"/", "lib/")
	}
	if lenguaje == "rust" {
		return quitarPrefijo(strings.ReplaceAll(destino, "::", "/"), "crate/", "src/")
	}
	return "", false
}

func resolverPython(dir, destino string) (string, bool) {
	resto := strings.TrimLeft(destino, ".")
	puntos := len(destino) - len(resto)
	ruta := strings.ReplaceAll(resto, ".", "/")
	if puntos == 0 {
		return limpia(ruta)
	}
	for range puntos - 1 {
		dir = filepath.Dir(dir)
	}
	return limpia(filepath.Join(dir, ruta))
}

func quitarPrefijo(destino, prefijo, base string) (string, bool) {
	if prefijo == "/" || prefijo == "package:/" || !strings.HasPrefix(destino, prefijo) {
		return "", false
	}
	return limpia(base + strings.TrimPrefix(destino, prefijo))
}

func limpia(ruta string) (string, bool) {
	ruta = filepath.ToSlash(filepath.Clean(ruta))
	return ruta, ruta != "." && !strings.HasPrefix(ruta, "../")
}

func primeraLinea(root, archivo, prefijo string) string {
	datos, err := os.ReadFile(filepath.Join(root, archivo))
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(datos), "\n") {
		if strings.HasPrefix(l, prefijo) {
			return strings.Trim(strings.TrimSpace(strings.TrimPrefix(l, prefijo)), `"'`)
		}
	}
	return ""
}
