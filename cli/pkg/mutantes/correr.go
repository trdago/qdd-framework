package mutantes

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'

// Estados de un mutante después de correr sus pruebas.
const (
	Atrapado   = "atrapado"    // las pruebas fallaron: la línea está protegida
	Sobrevivio = "sobrevivio"  // las pruebas pasaron con el error puesto
	Tiempo     = "tiempo"      // las pruebas se colgaron con el error puesto: cuenta como atrapado
	NoCompila  = "no_compila"  // el mutante rompió la sintaxis: no dice nada de las pruebas
	SinPruebas = "sin_pruebas" // el archivo no tiene comando de pruebas
	Cambiada   = "cambiada"    // la línea ya no está como cuando se generó el mutante
)

// Resultado es un mutante con lo que hicieron sus pruebas.
type Resultado struct {
	Mutante
	Estado  string `json:"estado"`
	Comando string `json:"comando,omitempty"`
	Ms      int64  `json:"ms"`
}

// Informe junta los resultados de una corrida.
type Informe struct {
	Resultados    []Resultado `json:"resultados"`
	Atrapados     int         `json:"atrapados"`
	Sobrevivieron int         `json:"sobrevivieron"`
	NoCompilan    int         `json:"no_compilan"`
	SinPruebas    int         `json:"sin_pruebas"`
	Puntaje       int         `json:"puntaje"` // % de los que dicen algo (atrapados más sobrevivientes) que se atraparon; -1 sin datos
}

var extensionesDeCodigo = map[string]bool{
	".go": true, ".py": true, ".js": true, ".jsx": true, ".ts": true, ".tsx": true, ".mjs": true, ".cjs": true,
	".java": true, ".kt": true, ".rb": true, ".rs": true, ".cs": true, ".php": true, ".dart": true, ".swift": true,
	".c": true, ".h": true, ".cc": true, ".cpp": true, ".hpp": true, ".scala": true, ".ex": true, ".exs": true,
}

// DelCambio da los mutantes de las líneas de código que cambiaron desde base (HEAD si está vacía) hasta el árbol de
// trabajo, más los archivos nuevos sin seguir; sin pruebas ni documentos, por archivo en orden.
func DelCambio(root, base string, rutas []string) ([]Mutante, error) {
	if base == "" {
		base = "HEAD"
	}
	lineas, err := lineasCambiadas(root, base, rutas)
	if err != nil {
		return nil, err
	}
	var out []Mutante
	for _, archivo := range ordenadas(lineas) {
		contenido, err := os.ReadFile(filepath.Join(root, archivo))
		if err != nil {
			continue
		}
		texto := strings.Split(string(contenido), "\n")
		bloque := EnBloque(archivo, string(contenido))
		for _, n := range lineas[archivo] {
			if n < 1 || n > len(texto) || bloque[n] {
				continue
			}
			if m, ok := DeLinea(archivo, n, strings.TrimSuffix(texto[n-1], "\r")); ok {
				out = append(out, m)
			}
		}
	}
	return out, nil
}

var cabeceraDeTrozo = regexp.MustCompile(`^@@ -\S+ \+(\d+)(?:,(\d+))? @@`)

func lineasCambiadas(root, base string, rutas []string) (map[string][]int, error) {
	args := append([]string{"-c", "core.quotepath=false", "diff", "-U0", "--no-color", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/", base, "--"}, rutas...)
	salida, err := git(root, args...)
	if err != nil {
		return nil, fmt.Errorf("git diff desde %s: %w", base, err)
	}
	out := map[string][]int{}
	archivo := ""
	for _, l := range strings.Split(salida, "\n") {
		if strings.HasPrefix(l, "+++ ") {
			archivo = strings.TrimPrefix(strings.TrimPrefix(l, "+++ "), "b/")
			continue
		}
		m := cabeceraDeTrozo.FindStringSubmatch(l)
		if m == nil || !esCodigo(archivo) {
			continue
		}
		desde, _ := strconv.Atoi(m[1])
		cuantas := 1
		if m[2] != "" {
			cuantas, _ = strconv.Atoi(m[2])
		}
		for n := desde; n < desde+cuantas; n++ {
			out[archivo] = append(out[archivo], n)
		}
	}
	nuevos, _ := git(root, append([]string{"-c", "core.quotepath=false", "ls-files", "-o", "--exclude-standard", "--"}, rutas...)...)
	for _, archivo := range strings.Fields(nuevos) {
		if !esCodigo(archivo) {
			continue
		}
		contenido, _ := os.ReadFile(filepath.Join(root, archivo))
		for n := 1; n <= strings.Count(string(contenido), "\n")+1; n++ {
			out[archivo] = append(out[archivo], n)
		}
	}
	return out, nil
}

func esCodigo(archivo string) bool {
	return archivo != "" && archivo != "/dev/null" && extensionesDeCodigo[strings.ToLower(filepath.Ext(archivo))] &&
		!modules.EsArchivoDePruebas(archivo) && !strings.HasPrefix(archivo, ".qdd/")
}

func ordenadas(m map[string][]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func git(root string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	return string(out), err
}

// noCompila reconoce, en la salida de las pruebas, que el mutante rompió la sintaxis y no la lógica.
var noCompila = regexp.MustCompile(`(?i)build failed|syntaxerror|syntax error|indentationerror|error TS\d+|compilation failed|cannot compile`)

// Correr corre las pruebas de cada mutante con el error puesto y devuelve el archivo a como estaba, pase lo que pase.
// comandoDe da el comando de pruebas de un archivo («» si no tiene). Antes, cada comando corre sin mutantes: si ya
// falla, no hay nada que medir. tope es el tiempo de cada corrida; 0 es tres veces lo que tardó sin mutantes (mínimo 10 s).
func Correr(ctx context.Context, root string, ms []Mutante, comandoDe func(string) string, tope time.Duration) (Informe, error) {
	topes, err := sinMutantes(ctx, root, ms, comandoDe, tope)
	if err != nil {
		return Informe{}, err
	}
	var inf Informe
	for _, m := range ms {
		if ctx.Err() != nil {
			break
		}
		r := correrUno(ctx, root, m, comandoDe(m.Archivo), topes)
		inf.Resultados = append(inf.Resultados, r)
	}
	inf.contar()
	return inf, nil
}

func sinMutantes(ctx context.Context, root string, ms []Mutante, comandoDe func(string) string, tope time.Duration) (map[string]time.Duration, error) {
	topes := map[string]time.Duration{}
	for _, m := range ms {
		cmd := comandoDe(m.Archivo)
		if _, visto := topes[cmd]; visto || cmd == "" {
			continue
		}
		inicio := time.Now()
		salida, err := ejecutar(ctx, root, cmd, 0)
		if err != nil {
			return nil, fmt.Errorf("las pruebas ya fallan sin mutantes (%s): arréglalas antes de medir\n%s", cmd, cola(salida))
		}
		topes[cmd] = topeDe(tope, time.Since(inicio))
	}
	return topes, nil
}

func topeDe(tope, base time.Duration) time.Duration {
	if tope > 0 {
		return tope
	}
	return max(10*time.Second, 3*base)
}

func correrUno(ctx context.Context, root string, m Mutante, cmd string, topes map[string]time.Duration) Resultado {
	r := Resultado{Mutante: m, Comando: cmd}
	if cmd == "" {
		r.Estado = SinPruebas
		return r
	}
	devolver, ok := poner(root, m)
	if !ok {
		r.Estado = Cambiada
		return r
	}
	inicio := time.Now()
	salida, err := ejecutar(ctx, root, cmd, topes[cmd])
	devolver()
	r.Ms = time.Since(inicio).Milliseconds()
	r.Estado = estadoDe(salida, err)
	return r
}

var errTiempo = errors.New("se acabó el tiempo")

func estadoDe(salida string, err error) string {
	if err == nil {
		return Sobrevivio
	}
	if errors.Is(err, errTiempo) {
		return Tiempo
	}
	if noCompila.MatchString(salida) {
		return NoCompila
	}
	return Atrapado
}

// poner escribe el mutante en su archivo y devuelve cómo dejarlo como estaba; false si la línea ya no es la misma.
func poner(root string, m Mutante) (func(), bool) {
	p := filepath.Join(root, m.Archivo)
	original, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	info, err := os.Stat(p)
	if err != nil {
		return nil, false
	}
	lineas := bytes.Split(original, []byte("\n"))
	if m.Linea < 1 || m.Linea > len(lineas) || strings.TrimSuffix(string(lineas[m.Linea-1]), "\r") != m.Antes {
		return nil, false
	}
	fin := ""
	if bytes.HasSuffix(lineas[m.Linea-1], []byte("\r")) {
		fin = "\r"
	}
	lineas[m.Linea-1] = []byte(m.Despues + fin)
	if err := os.WriteFile(p, bytes.Join(lineas, []byte("\n")), info.Mode().Perm()); err != nil {
		return nil, false
	}
	return func() { os.WriteFile(p, original, info.Mode().Perm()) }, true
}

func ejecutar(ctx context.Context, root, comando string, tope time.Duration) (string, error) {
	if tope > 0 {
		var cancelar context.CancelFunc
		ctx, cancelar = context.WithTimeout(ctx, tope)
		defer cancelar()
	}
	args := shell(comando)
	c := exec.CommandContext(ctx, args[0], args[1:]...)
	c.Dir = root
	c.WaitDelay = 2 * time.Second
	enGrupo(c)
	salida, err := c.CombinedOutput()
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return string(salida), errTiempo
	}
	return string(salida), err
}

func cola(s string) string {
	lineas := strings.Split(strings.TrimSpace(s), "\n")
	return strings.Join(lineas[max(0, len(lineas)-15):], "\n")
}

func (inf *Informe) contar() {
	for _, r := range inf.Resultados {
		switch r.Estado {
		case Atrapado, Tiempo:
			inf.Atrapados++
		case Sobrevivio:
			inf.Sobrevivieron++
		case NoCompila:
			inf.NoCompilan++
		case SinPruebas:
			inf.SinPruebas++
		}
	}
	inf.Puntaje = -1
	if dicen := inf.Atrapados + inf.Sobrevivieron; dicen > 0 {
		inf.Puntaje = 100 * inf.Atrapados / dicen
	}
}
