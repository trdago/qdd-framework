package baul

import (
	"bufio"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Rule: Prohibido usar 'else'
// Auto-baúl: qdd baul importar pasa los .env del proyecto al baúl, cada variable con su dirección estándar
// ambiente/servidor/servicio/clase/cuenta. El plan lleva solo nombres y direcciones: Importar vuelve a leer cada valor
// del archivo justo antes de guardarlo, así que ningún valor pasa por el plan, la salida ni el chat. El .env queda
// intacto (opción recomendada que eligió el modo goal, 2026-11-26).

// Estados de un importe.
const (
	ImporteNuevo   = "nuevo"
	ImporteYaEsta  = "ya está"
	ImporteSeSalta = "se salta"
)

// Importe es una variable de un .env y lo que el baúl haría con ella. Nunca su valor.
type Importe struct {
	Archivo   string
	Variable  string
	Nombre    string
	Tipo      string
	Direccion string
	Ambiente  string
	Estado    string
	Motivo    string
}

// ambienteDeSufijo: el sufijo del .env (sin .local) dice el ambiente; sin sufijo es dev.
var ambienteDeSufijo = map[string]string{
	"": "dev", "local": "dev", "dev": "dev", "development": "dev", "desarrollo": "dev",
	"qa": "qa", "staging": "qa", "stage": "qa",
	"prod": "prod", "production": "prod", "produccion": "prod",
}

// servidorDePrefijo: el proveedor conocido por la primera palabra de la variable (GITHUB_TOKEN → github.com).
var servidorDePrefijo = map[string]string{
	"github": "github.com", "gh": "github.com", "cloudflare": "cloudflare.com", "cf": "cloudflare.com",
	"supabase": "supabase.com", "resend": "resend.com", "aws": "aws.amazon.com", "stripe": "stripe.com",
	"openai": "openai.com", "anthropic": "anthropic.com", "google": "google.com", "sendgrid": "sendgrid.com",
	"twilio": "twilio.com", "vercel": "vercel.com", "npm": "npmjs.com",
}

// claseDeEsquema: una URL con clave dice qué es por su esquema.
var claseDeEsquema = map[string]string{"postgres": "postgres", "postgresql": "postgres", "mysql": "mysql", "mariadb": "mysql",
	"redis": "redis", "rediss": "redis", "mongodb": "mongodb", "mongodb+srv": "mongodb", "amqp": "amqp", "amqps": "amqp"}

var noValeEnDireccion = regexp.MustCompile(`[^a-z0-9._@:+-]+`)

// PlanDeImportar dice qué haría el baúl con cada secreto de los .env del proyecto (o de los archivos nombrados).
func PlanDeImportar(root string, archivos []string) ([]Importe, error) {
	rutas, err := rutasDeImportar(root, archivos)
	if err != nil {
		return nil, err
	}
	indice, err := Indice()
	if err != nil {
		return nil, err
	}
	servicio := parteDeDireccion(filepath.Base(root))
	var plan []Importe
	vistas := map[string]bool{}
	for _, ruta := range rutas {
		for _, v := range secretosDe(ruta) {
			i := armarImporte(filepath.Base(ruta), v.variable, v.valor, servicio)
			i = conEstado(i, indice, vistas)
			vistas[i.Direccion] = vistas[i.Direccion] || i.Estado == ImporteNuevo
			plan = append(plan, i)
		}
	}
	return plan, nil
}

// Importar guarda los importes nuevos: lee cada valor del archivo justo antes de guardarlo. Devuelve cuántos guardó.
func Importar(root string, plan []Importe, donde string, ahora time.Time) (int, error) {
	n := 0
	var errs []error
	for _, i := range plan {
		if i.Estado != ImporteNuevo {
			continue
		}
		valor := valorDe(filepath.Join(root, i.Archivo), i.Variable)
		e := Entrada{Nombre: i.Nombre, Tipo: i.Tipo, Donde: donde, Variable: i.Variable, Direccion: i.Direccion, Ambiente: i.Ambiente,
			Descripcion: "de " + i.Archivo + " de " + filepath.Base(root)}
		if err := Guardar(e, valor, ahora); err != nil {
			errs = append(errs, fmt.Errorf("%s de %s: %w", i.Variable, i.Archivo, err))
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}

// rutasDeImportar: los .env de la raíz sin los de ejemplo, el más específico primero (.env.local gana a .env), o los
// nombrados, siempre dentro del proyecto.
func rutasDeImportar(root string, archivos []string) ([]string, error) {
	if len(archivos) == 0 {
		var rutas []string
		for _, e := range EnvsConValores(root) {
			rutas = append(rutas, filepath.Join(root, e.Archivo))
		}
		slices.SortStableFunc(rutas, func(a, b string) int { return len(b) - len(a) })
		return rutas, nil
	}
	var rutas []string
	for _, a := range archivos {
		ruta := filepath.Join(root, a)
		if rel, err := filepath.Rel(root, ruta); err != nil || strings.HasPrefix(rel, "..") || strings.Contains(rel, string(filepath.Separator)) {
			return nil, fmt.Errorf("%s: importa solo los .env de la raíz del proyecto", a)
		}
		if _, err := os.Stat(ruta); err != nil {
			return nil, fmt.Errorf("%s: %w", a, err)
		}
		rutas = append(rutas, ruta)
	}
	return rutas, nil
}

type secretoEnv struct {
	variable string
	valor    string
}

// secretosDe lee las variables con valor que son secretos: por su nombre, o una URL con clave.
func secretosDe(ruta string) []secretoEnv {
	f, err := os.Open(ruta)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []secretoEnv
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := lineaEnv.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		valor := valorDeLinea(m[2])
		if valor == "" || !claveSecreto.MatchString(m[1]) && !urlConClave(valor) {
			continue
		}
		out = append(out, secretoEnv{variable: m[1], valor: valor})
	}
	return out
}

// valorDe vuelve a leer el valor de una variable del archivo.
func valorDe(ruta, variable string) string {
	for _, s := range secretosDe(ruta) {
		if s.variable == variable {
			return s.valor
		}
	}
	return ""
}

// valorDeLinea quita las comillas y, sin ellas, el comentario « #…» del final.
func valorDeLinea(crudo string) string {
	crudo = strings.TrimSpace(crudo)
	for _, q := range []string{`"`, `'`} {
		if !strings.HasPrefix(crudo, q) {
			continue
		}
		fin := strings.Index(crudo[1:], q)
		if fin < 0 {
			return ""
		}
		return crudo[1 : fin+1]
	}
	if i := strings.Index(crudo, " #"); i >= 0 {
		crudo = crudo[:i]
	}
	return strings.TrimSpace(crudo)
}

func urlConClave(valor string) bool {
	u, err := url.Parse(valor)
	if err != nil || u.User == nil {
		return false
	}
	_, tiene := u.User.Password()
	return tiene && u.Hostname() != ""
}

// armarImporte arma la dirección: ambiente del sufijo, servidor y cuenta de la URL o del proveedor, clase del esquema o
// del nombre.
func armarImporte(archivo, variable, valor, servicio string) Importe {
	i := Importe{Archivo: archivo, Variable: variable, Tipo: "otro"}
	sufijo := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(archivo, ".env"), "."), ".local")
	sufijo = strings.TrimSuffix(sufijo, ".")
	ambiente, ok := ambienteDeSufijo[strings.ToLower(sufijo)]
	if !ok {
		return Importe{Archivo: archivo, Variable: variable, Estado: ImporteSeSalta, Motivo: "no sé de qué ambiente es «" + sufijo + "» (dev, qa o prod)"}
	}
	if variableValida.FindString(variable) == "" {
		return Importe{Archivo: archivo, Variable: variable, Estado: ImporteSeSalta, Motivo: "la variable va en mayúsculas para entregarla igual"}
	}
	i.Ambiente = ambiente
	for tipo, v := range Tipos {
		if v != "" && v == variable && tipo != "aws-sso" {
			i.Tipo = tipo
		}
	}
	servidor, clase, cuenta := partesDe(variable, valor)
	i.Direccion = strings.Join([]string{ambiente, servidor, servicio, clase, cuenta}, "/")
	i.Nombre = nombreDeImporte(variable, ambiente, servicio)
	return i
}

func partesDe(variable, valor string) (servidor, clase, cuenta string) {
	cuenta = parteDeDireccion(strings.ReplaceAll(variable, "_", "-"))
	clase = claseDeNombre(variable)
	primera := strings.ToLower(strings.SplitN(variable, "_", 2)[0])
	servidor = parteDeDireccion(primera)
	if host, ok := servidorDePrefijo[primera]; ok {
		servidor = host
	}
	u, err := url.Parse(valor)
	if err != nil || !urlConClave(valor) {
		return servidor, clase, cuenta
	}
	if c, ok := claseDeEsquema[strings.ToLower(u.Scheme)]; ok {
		clase = c
	}
	if usuario := parteDeDireccion(u.User.Username()); usuario != "" {
		cuenta = usuario
	}
	return parteDeDireccion(u.Host), clase, cuenta
}

func claseDeNombre(variable string) string {
	v := strings.ToUpper(variable)
	if strings.Contains(v, "PASSWORD") || strings.Contains(v, "PASSWD") {
		return "password"
	}
	if strings.Contains(v, "SECRET") || strings.Contains(v, "PRIVATE") {
		return "secret"
	}
	return "token"
}

// parteDeDireccion deja un texto como parte válida de una dirección: minúsculas y sin lo que no vale.
func parteDeDireccion(s string) string {
	return strings.Trim(noValeEnDireccion.ReplaceAllString(strings.ToLower(s), "-"), "-._@:+")
}

// nombreDeImporte: variable-ambiente-servicio, en minúsculas y hasta 40.
func nombreDeImporte(variable, ambiente, servicio string) string {
	nombre := strings.ToLower(variable) + "-" + ambiente + "-" + strings.NewReplacer(".", "-", "@", "-", ":", "-", "+", "-").Replace(servicio)
	if len(nombre) > 40 {
		nombre = nombre[:40]
	}
	return strings.TrimRight(nombre, "-_")
}

// conEstado: nuevo, o ya está si su dirección la tiene el baúl o un archivo más específico; se salta si su nombre lo
// usa otro acceso.
func conEstado(i Importe, indice []Entrada, vistas map[string]bool) Importe {
	if i.Estado == ImporteSeSalta {
		return i
	}
	if vistas[i.Direccion] {
		i.Estado, i.Motivo = ImporteYaEsta, "la toma de un archivo más específico"
		return i
	}
	for _, e := range indice {
		if e.Direccion == i.Direccion {
			i.Estado, i.Motivo, i.Nombre = ImporteYaEsta, "como «"+e.Nombre+"»", e.Nombre
			return i
		}
		if e.Nombre == i.Nombre {
			i.Estado, i.Motivo = ImporteSeSalta, "el nombre «"+e.Nombre+"» ya es de otro acceso ("+guionSiVacio(e.Direccion)+")"
			return i
		}
	}
	i.Estado = ImporteNuevo
	return i
}

func guionSiVacio(s string) string {
	if s == "" {
		return "sin dirección"
	}
	return s
}
