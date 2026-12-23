package modules

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Rule: Prohibido usar 'else'
// Contratos de datos (RFC 0032; la persona, 2026-12-07: «QDD debería exigir verificar que exista un contrato siempre
// que toca datos» y «velar por la unicidad del dato»). Una superficie (función, comando, tabla, ruta de API) que escribe
// o lee datos fuera del programa declara en la ficha su forma y su clave, y una prueba cita cada una con
// «contrato: <ficha>#<id>». Medido sobre 90 sesiones guardadas del RFC 0030: las marcas de borde saltan en 3 de 18.

// ContratoDeDatos es la promesa sobre los datos de una superficie: su forma (campos o columnas, en orden y con su tipo)
// y su clave (lo que hace único a cada dato).
type ContratoDeDatos struct {
	Superficie string `yaml:"superficie"`
	Forma      string `yaml:"forma"`
	Clave      string `yaml:"clave"`
}

// IDForma e IDClave son los ids que citan las pruebas: incluyen la superficie, porque la misma forma en otra superficie
// es otra promesa.
func (c ContratoDeDatos) IDForma() string {
	return IDInvariante(c.Superficie + " · forma: " + c.Forma)
}
func (c ContratoDeDatos) IDClave() string {
	return IDInvariante(c.Superficie + " · clave: " + c.Clave)
}

// ClausulasDeDatos son la forma y la clave de cada contrato, con las pruebas que las citan.
func ClausulasDeDatos(m Module, citas map[string][]string) []Clausula {
	var out []Clausula
	for _, c := range m.ObjetivoTecnologico.Contratos {
		for _, parte := range []struct{ id, texto string }{
			{c.IDForma(), c.Superficie + " · forma: " + c.Forma},
			{c.IDClave(), c.Superficie + " · clave: " + c.Clave},
		} {
			pruebas := append([]string(nil), citas[m.ID+"#"+parte.id]...)
			sort.Strings(pruebas)
			out = append(out, Clausula{Ficha: m.ID, ID: parte.id, Texto: parte.texto, Pruebas: pruebas})
		}
	}
	return out
}

func problemasDeContratos(contratos []ContratoDeDatos) []string {
	var out []string
	for i, c := range contratos {
		for campo, valor := range map[string]string{"superficie": c.Superficie, "forma": c.Forma, "clave": c.Clave} {
			if strings.TrimSpace(valor) != "" {
				continue
			}
			out = append(out, fmt.Sprintf("objetivo_tecnologico.contratos[%d].%s: obligatorio (%s)", i, campo, ayudaDeContrato[campo]))
		}
	}
	sort.Strings(out)
	return out
}

var ayudaDeContrato = map[string]string{
	"superficie": "el nombre público que escribe o lee los datos: función, comando, tabla o ruta",
	"forma":      "los campos o columnas, en orden y con su tipo",
	"clave":      "lo que hace único a cada dato, para que nunca se duplique",
}

// marcasDeDatos abren un borde de datos, por principio y no por lenguaje: archivo, formato, base de datos y red.
var marcasDeDatos = []struct {
	borde string
	re    *regexp.Regexp
}{
	{"archivo", regexp.MustCompile(`\bopen\([^)]*["'][wa]|write_text\(|\bwriteFile(Sync)?\(|os\.(Create|WriteFile)\(|fs\.write\w*\(|File\.write\w*\(|\.to_(csv|json|parquet)\(`)},
	{"formato", regexp.MustCompile(`\bcsv\.(writer|reader|DictWriter|DictReader)\(|\bjson\.(dump|load)s?\(|JSON\.(stringify|parse)\(|json\.(Marshal\w*|Unmarshal|NewEncoder|NewDecoder)\(|\byaml\.(dump|safe_load|load)\(`)},
	{"base de datos", regexp.MustCompile(`(?i)\b(INSERT\s+INTO|UPDATE\s+\w+\s+SET|DELETE\s+FROM|CREATE\s+TABLE|ALTER\s+TABLE)\b`)},
	{"red", regexp.MustCompile(`@\w+\.(route|get|post|put|patch|delete)\(|\brouter\.(get|post|put|patch|delete)\(|http\.HandleFunc\(|\brequests\.(get|post|put|delete)\(|\bfetch\(`)},
}

// BordeSinContrato es una superficie que el cambio hace escribir o leer datos y a la que le falta algo del contrato.
// SinPrueba: ninguna prueba la ejercita. Eso bloquea; lo demás que falta del contrato se recomienda (la persona,
// 2026-12-08: «las pruebas son prioridad, el resto complementario»).
type BordeSinContrato struct {
	Archivo    string
	Superficie string
	Borde      string
	Falta      string
	SinPrueba  bool
}

// BordesSinContrato mira el cambio sin commitear (contra HEAD) en las rutas de m: cada línea agregada fuera de las
// pruebas que abre un borde de datos pertenece a una superficie, y esa superficie necesita un contrato en la ficha cuya
// forma y clave cite alguna prueba. Solo el cambio: un proyecto existente no se llena de bloqueos de golpe.
func BordesSinContrato(root string, m Module, citas map[string][]string) []BordeSinContrato {
	var out []BordeSinContrato
	vistas := map[string]bool{}
	pruebas := sync.OnceValue(func() []archivoDePrueba { return archivosDePrueba(root) })
	for _, l := range lineasAgregadas(root, m.Rutas...) {
		if esArchivoDePruebas(l.archivo) || isTestFile(l.archivo) || esParche(l.archivo) ||
			comentario.MatchString(strings.TrimSpace(l.texto)) {
			continue
		}
		borde := bordeDe(l.texto)
		if borde == "" {
			continue
		}
		superficie := superficieDe(root, l)
		if vistas[superficie] {
			continue
		}
		vistas[superficie] = true
		falta := faltaDelContrato(m, superficie, citas)
		if falta == "" {
			continue
		}
		b := BordeSinContrato{Archivo: l.archivo, Superficie: superficie, Borde: borde, Falta: falta}
		if !citado(m, superficie, citas) && !ejercitada(superficie, pruebas()) {
			b.SinPrueba, b.Falta = true, "una prueba que la ejercite y verifique su forma y su clave"
		}
		out = append(out, b)
	}
	return out
}

// esParche: un .diff o .patch guardado (una referencia, un fixture) es texto de otro código, no código del módulo
// (FND-387).
func esParche(archivo string) bool {
	ext := strings.ToLower(filepath.Ext(archivo))
	return ext == ".diff" || ext == ".patch"
}

// citado: alguna prueba cita la forma o la clave del contrato de la superficie.
func citado(m Module, superficie string, citas map[string][]string) bool {
	for _, c := range m.ObjetivoTecnologico.Contratos {
		if c.Superficie == superficie && len(citas[m.ID+"#"+c.IDForma()])+len(citas[m.ID+"#"+c.IDClave()]) > 0 {
			return true
		}
	}
	return false
}

type archivoDePrueba struct{ nombre, contenido string }

// archivosDePrueba son las pruebas del proyecto, con su contenido, por los mismos criterios que CitasDePruebas.
func archivosDePrueba(root string) []archivoDePrueba {
	var out []archivoDePrueba
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && carpetasFuera[d.Name()] {
			return filepath.SkipDir
		}
		if d.IsDir() || !esArchivoDePruebas(p) {
			return nil
		}
		datos, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		out = append(out, archivoDePrueba{nombre: filepath.Base(p), contenido: string(datos)})
		return nil
	})
	return out
}

// ejercitada: una prueba nombra la superficie. Si la superficie es un archivo, basta una prueba que lleve su nombre
// (registro_test.go, test_registro.py): en Go, una prueba del mismo paquete no nombra el archivo.
func ejercitada(superficie string, pruebas []archivoDePrueba) bool {
	base := strings.TrimSuffix(filepath.Base(superficie), filepath.Ext(superficie))
	if base != superficie {
		for _, p := range pruebas {
			if strings.Contains(p.nombre, base) {
				return true
			}
		}
		return false
	}
	nombrada := regexp.MustCompile(`\b` + regexp.QuoteMeta(superficie) + `\b`)
	for _, p := range pruebas {
		if nombrada.MatchString(p.contenido) {
			return true
		}
	}
	return false
}

func bordeDe(linea string) string {
	for _, m := range marcasDeDatos {
		if m.re.MatchString(linea) {
			return m.borde
		}
	}
	return ""
}

func faltaDelContrato(m Module, superficie string, citas map[string][]string) string {
	for _, c := range m.ObjetivoTecnologico.Contratos {
		if c.Superficie != superficie {
			continue
		}
		var falta []string
		if len(citas[m.ID+"#"+c.IDForma()]) == 0 {
			falta = append(falta, "una prueba que cite su forma ("+CitaInvariante(m.ID, c.IDForma())+")")
		}
		if len(citas[m.ID+"#"+c.IDClave()]) == 0 {
			falta = append(falta, "una prueba que cite su clave ("+CitaInvariante(m.ID, c.IDClave())+")")
		}
		return strings.Join(falta, " y ")
	}
	return "su contrato en la ficha (forma y clave)"
}

// superficieDe: la definición pública que contiene la línea, la más cercana hacia arriba (las privadas se saltan); un
// decorador es de la definición que decora; sin definición, el archivo.
func superficieDe(root string, l lineaAgregada) string {
	lineas := lineasDe(filepath.Join(root, l.archivo))
	if strings.HasPrefix(strings.TrimSpace(l.texto), "@") {
		for i := l.numero; i < len(lineas); i++ {
			if nombre := nombrePublico(l.archivo, lineas[i]); nombre != "" {
				return nombre
			}
		}
	}
	return definicionQueEncierra(l.archivo, lineas, l.numero-1)
}

// definicionQueEncierra sube desde la línea por la sangría: la primera línea con menos sangría que sea una definición
// la encierra. Si es privada, o si antes aparece código en la columna 0 (la línea está fuera de toda función), la
// superficie es el archivo: nunca la función pública de más arriba.
func definicionQueEncierra(archivo string, lineas []string, n int) string {
	if n < 0 || n >= len(lineas) {
		return archivo
	}
	nivel := sangria(lineas[n])
	for i := n - 1; i >= 0 && nivel > 0; i-- {
		texto := strings.TrimSpace(lineas[i])
		if texto == "" || strings.HasPrefix(texto, "#") || strings.HasPrefix(texto, "//") || sangria(lineas[i]) >= nivel {
			continue
		}
		if definicion.MatchString(lineas[i]) {
			return nombreOArchivo(archivo, lineas[i])
		}
		nivel = sangria(lineas[i])
	}
	return archivo
}

func nombreOArchivo(archivo, linea string) string {
	if nombre := nombrePublico(archivo, linea); nombre != "" {
		return nombre
	}
	return archivo
}

func sangria(linea string) int {
	return len(linea) - len(strings.TrimLeft(linea, " \t"))
}

type lineaAgregada struct {
	archivo string
	numero  int // 1 en adelante, en el archivo de ahora
	texto   string
}

var cabeceraDeTrozo = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// lineasAgregadas son las líneas que el cambio sin commitear agrega (git diff HEAD, con su número) y las de los
// archivos nuevos que git todavía no sigue.
func lineasAgregadas(root string, rutas ...string) []lineaAgregada {
	var out []lineaAgregada
	args := []string{"-c", "core.quotepath=false", "diff", "HEAD", "--unified=0", "--no-color", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/", "--"}
	salida, err := gitEn(root, append(args, rutas...)...)
	if err != nil {
		return nil
	}
	archivo, numero := "", 0
	s := bufio.NewScanner(strings.NewReader(salida))
	s.Buffer(make([]byte, 1024*1024), 1024*1024)
	for s.Scan() {
		l := s.Text()
		if strings.HasPrefix(l, "+++ ") {
			archivo = strings.TrimPrefix(strings.TrimPrefix(l, "+++ "), "b/")
			continue
		}
		if m := cabeceraDeTrozo.FindStringSubmatch(l); m != nil {
			numero, _ = strconv.Atoi(m[1])
			continue
		}
		if !strings.HasPrefix(l, "+") || archivo == "" || archivo == "/dev/null" {
			continue
		}
		out = append(out, lineaAgregada{archivo: archivo, numero: numero, texto: l[1:]})
		numero++
	}
	for _, nuevo := range noSeguidos(root, rutas...) {
		if _, err := os.Stat(filepath.Join(root, nuevo)); err != nil {
			continue
		}
		for i, texto := range lineasDe(filepath.Join(root, nuevo)) {
			out = append(out, lineaAgregada{archivo: nuevo, numero: i + 1, texto: texto})
		}
	}
	return out
}
