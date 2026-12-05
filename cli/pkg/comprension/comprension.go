// Package comprension guarda las preguntas socráticas que la persona responde antes de integrar un PR que trae algo
// nuevo (RFC 0028): la IA las escribe, QDD revisa que estén bien hechas sin juicio propio y las guarda barajadas.
package comprension

import (
	"fmt"
	"math/rand"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Rule: Prohibido usar 'else'

const (
	TipoNegocio = "negocio"
	TipoTecnico = "tecnico"

	minPuntos       = 3
	maxPuntos       = 5
	numAlternativas = 4
)

// Pregunta es una de alternativas. Correcta es el índice de la que corresponde; Evidencia es «ficha#id» (una
// invariante o decisión) o «ruta:línea» del diff.
type Pregunta struct {
	Texto        string   `json:"texto" yaml:"texto"`
	Alternativas []string `json:"alternativas" yaml:"alternativas"`
	Correcta     int      `json:"correcta" yaml:"correcta"`
	PorQue       string   `json:"por_que" yaml:"por_que"`
	Evidencia    string   `json:"evidencia" yaml:"evidencia"`
	// Explicacion es el contexto en palabras simples que la persona abre con «Explícame» antes de responder: qué
	// cambió, qué significan los términos y por qué importa, sin nombrar la correcta.
	Explicacion string `json:"explicacion" yaml:"explicacion"`
}

// Punto es una idea que la persona tiene que entender: si falla la principal, recibe la reserva sin esperar a la IA.
type Punto struct {
	Tipo      string   `json:"tipo" yaml:"tipo"`
	Ficha     string   `json:"ficha,omitempty" yaml:"ficha,omitempty"`
	Principal Pregunta `json:"principal" yaml:"principal"`
	Reserva   Pregunta `json:"reserva" yaml:"reserva"`
}

// Relato es qué se construyó y cómo, en cinco partes, para quien no vio la conversación. Va en el PR y en el commit
// de merge: el contexto queda con el código, no solo en QDD.
type Relato struct {
	Que          string `json:"que" yaml:"que"`
	Como         string `json:"como" yaml:"como"`
	DecidioSola  string `json:"decidio_sola" yaml:"decidio_sola"`
	Descarto     string `json:"descarto" yaml:"descarto"`
	SinVerificar string `json:"sin_verificar" yaml:"sin_verificar"`
	C4           C4     `json:"c4" yaml:"c4"`
}

// Niveles del modelo C4 que dibuja un relato; el de código sale del propio código y no se dibuja.
const (
	NivelContexto     = "contexto"
	NivelContenedores = "contenedores"
	NivelComponentes  = "componentes"
)

// C4 es el diagrama Mermaid C4 del nivel que el PR tocó, parte del «cómo» (lo eligió la persona, 2026-11-29): dónde
// cae lo nuevo y con qué se relaciona. GitHub lo dibuja en el PR.
type C4 struct {
	Nivel    string `json:"nivel" yaml:"nivel"`
	Diagrama string `json:"diagrama" yaml:"diagrama"`
}

var tipoC4 = map[string]string{NivelContexto: "C4Context", NivelContenedores: "C4Container", NivelComponentes: "C4Component"}

// carpetasGenericas no distinguen nada del PR: nombrarlas en un diagrama no dice que hable de él.
var carpetasGenericas = map[string]bool{"cli": true, "cmd": true, "pkg": true, "src": true, "lib": true, "internal": true, "app": true, "test": true, "tests": true}

// Banco son el relato y las preguntas de un PR.
type Banco struct {
	PR     int     `json:"pr" yaml:"pr"`
	Relato Relato  `json:"relato" yaml:"relato"`
	Puntos []Punto `json:"puntos" yaml:"puntos"`
}

// Novedad es lo que el PR trae, según git: las fichas nuevas o cambiadas, si es un feat, lo que se puede citar de
// sus fichas («ficha#id»; Decisiones, solo las decisiones) y las líneas que agregó o cambió por archivo.
type Novedad struct {
	Fichas     []string
	Feat       bool
	Citables   map[string]bool
	Decisiones map[string]bool
	Lineas     map[string]map[int]bool
}

// Nueva dice si el PR trae algo nuevo y pide preguntas.
func (n Novedad) Nueva() bool {
	return n.Feat || len(n.Fichas) > 0
}

var (
	reCita  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}#[0-9a-f]{8}$`)
	reLinea = regexp.MustCompile(`^(\S+):([1-9][0-9]*)$`)
)

// Revisar devuelve por qué el banco no sirve; vacío si sirve. Todo es determinista: QDD no juzga si una pregunta es
// buena, solo que tenga la forma y la evidencia que la hacen verificable.
func Revisar(b Banco, n Novedad) []string {
	var motivos []string
	if len(b.Puntos) < minPuntos || len(b.Puntos) > maxPuntos {
		motivos = append(motivos, fmt.Sprintf("trae %d puntos: tienen que ser de %d a %d", len(b.Puntos), minPuntos, maxPuntos))
	}
	motivos = append(motivos, revisarRelato(b.Relato)...)
	motivos = append(motivos, revisarC4(b.Relato.C4, n)...)
	motivos = append(motivos, revisarTipos(b)...)
	motivos = append(motivos, revisarDecision(b, n)...)
	motivos = append(motivos, revisarFichas(b, n)...)
	for i, p := range b.Puntos {
		motivos = append(motivos, revisarPunto(i+1, p, n)...)
	}
	return append(motivos, revisarLargos(b)...)
}

func revisarRelato(r Relato) []string {
	partes := []struct{ nombre, texto string }{
		{"qué se construyó", r.Que}, {"cómo", r.Como}, {"lo que la IA decidió sola", r.DecidioSola},
		{"lo que descartó", r.Descarto}, {"lo que no pudo verificar", r.SinVerificar},
	}
	var motivos []string
	for _, p := range partes {
		if strings.TrimSpace(p.texto) == "" {
			motivos = append(motivos, "el relato no dice "+p.nombre+" («nada» vale si se dice)")
		}
	}
	return motivos
}

func revisarC4(c C4, n Novedad) []string {
	tipo, ok := tipoC4[c.Nivel]
	if !ok {
		return []string{fmt.Sprintf("el nivel del C4 es %q: tiene que ser contexto, contenedores o componentes (el que el PR tocó)", c.Nivel)}
	}
	var motivos []string
	if primeraLineaMermaid(c.Diagrama) != tipo {
		motivos = append(motivos, fmt.Sprintf("el diagrama C4 de %s tiene que empezar con %s", c.Nivel, tipo))
	}
	if !strings.Contains(c.Diagrama, "Rel(") && !strings.Contains(c.Diagrama, "Rel_") {
		motivos = append(motivos, "el diagrama C4 no tiene ninguna relación Rel: sin flechas no se ve con qué se conecta lo nuevo")
	}
	if !nombraAlgoDelPR(c.Diagrama, n) {
		motivos = append(motivos, "el diagrama C4 no nombra nada del PR (una ficha nueva o cambiada, o la carpeta o el archivo de una línea cambiada)")
	}
	return motivos
}

// primeraLineaMermaid salta las líneas vacías y los comentarios (%%).
func primeraLineaMermaid(diagrama string) string {
	for _, l := range strings.Split(diagrama, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "%%") {
			continue
		}
		return l
	}
	return ""
}

func nombraAlgoDelPR(diagrama string, n Novedad) bool {
	texto := strings.ToLower(diagrama)
	for _, nombre := range nombresDelPR(n) {
		if strings.Contains(texto, strings.ToLower(nombre)) {
			return true
		}
	}
	return false
}

func nombresDelPR(n Novedad) []string {
	nombres := append([]string{}, n.Fichas...)
	for ruta := range n.Lineas {
		archivo := path.Base(ruta)
		carpeta := path.Base(path.Dir(ruta))
		nombres = append(nombres, archivo)
		if sinExt := strings.TrimSuffix(archivo, path.Ext(archivo)); len(sinExt) >= 3 {
			nombres = append(nombres, sinExt)
		}
		if len(carpeta) >= 3 && !carpetasGenericas[carpeta] {
			nombres = append(nombres, carpeta)
		}
	}
	return nombres
}

// revisarDecision pide que al menos una pregunta cite una decisión de una ficha: lo que la IA decidió sola es lo que
// más cuesta descubrir después.
func revisarDecision(b Banco, n Novedad) []string {
	for _, p := range b.Puntos {
		if n.Decisiones[strings.TrimSpace(p.Principal.Evidencia)] || n.Decisiones[strings.TrimSpace(p.Reserva.Evidencia)] {
			return nil
		}
	}
	return []string{"ningún punto cita una decisión de una ficha (ficha#id de una decisión): al menos uno pregunta por algo que la IA decidió sola"}
}

func revisarTipos(b Banco) []string {
	var motivos []string
	cuenta := map[string]int{}
	for i, p := range b.Puntos {
		cuenta[p.Tipo]++
		if p.Tipo != TipoNegocio && p.Tipo != TipoTecnico {
			motivos = append(motivos, fmt.Sprintf("punto %d: el tipo %q no existe (negocio o tecnico)", i+1, p.Tipo))
		}
	}
	if cuenta[TipoNegocio] == 0 {
		motivos = append(motivos, "no hay ninguno de negocio: al menos uno sale del objetivo operativo")
	}
	if cuenta[TipoTecnico] == 0 {
		motivos = append(motivos, "no hay ninguno técnico: al menos uno sale del objetivo tecnológico o del diff")
	}
	return motivos
}

// revisarFichas pide un punto por ficha nueva o cambiada; con más de maxPuntos, maxPuntos fichas distintas.
func revisarFichas(b Banco, n Novedad) []string {
	nombradas := map[string]bool{}
	for _, p := range b.Puntos {
		nombradas[p.Ficha] = true
	}
	if len(n.Fichas) > maxPuntos {
		return revisarMuchasFichas(nombradas, n.Fichas)
	}
	var faltan []string
	for _, f := range n.Fichas {
		if !nombradas[f] {
			faltan = append(faltan, f)
		}
	}
	if len(faltan) == 0 {
		return nil
	}
	return []string{"falta un punto para cada ficha nueva o cambiada: " + strings.Join(faltan, ", ")}
}

func revisarMuchasFichas(nombradas map[string]bool, fichas []string) []string {
	distintas := 0
	for _, f := range fichas {
		if nombradas[f] {
			distintas++
		}
	}
	if distintas >= maxPuntos {
		return nil
	}
	return []string{fmt.Sprintf("el PR cambia %d fichas: los puntos tienen que nombrar %d fichas distintas (nombran %d)", len(fichas), maxPuntos, distintas)}
}

func revisarPunto(i int, p Punto, n Novedad) []string {
	motivos := revisarPregunta(fmt.Sprintf("punto %d, principal", i), p.Principal, n)
	motivos = append(motivos, revisarPregunta(fmt.Sprintf("punto %d, reserva", i), p.Reserva, n)...)
	if normalizar(p.Principal.Texto) != "" && normalizar(p.Principal.Texto) == normalizar(p.Reserva.Texto) {
		motivos = append(motivos, fmt.Sprintf("punto %d: la reserva repite el texto de la principal", i))
	}
	return motivos
}

func revisarPregunta(donde string, q Pregunta, n Novedad) []string {
	var motivos []string
	if strings.TrimSpace(q.Texto) == "" {
		motivos = append(motivos, donde+": falta el texto")
	}
	if strings.TrimSpace(q.PorQue) == "" {
		motivos = append(motivos, donde+": falta el porqué que se muestra después de responder")
	}
	motivos = append(motivos, revisarExplicacion(donde, q)...)
	motivos = append(motivos, revisarAlternativas(donde, q)...)
	if m := revisarEvidencia(q.Evidencia, n); m != "" {
		motivos = append(motivos, donde+": "+m)
	}
	return motivos
}

// revisarExplicacion: «Explícame» da contexto antes de responder, así que existe y no nombra la correcta.
func revisarExplicacion(donde string, q Pregunta) []string {
	if strings.TrimSpace(q.Explicacion) == "" {
		return []string{donde + ": falta la explicación que la persona abre con «Explícame» (contexto en palabras simples, sin la correcta)"}
	}
	if q.Correcta < 0 || q.Correcta >= len(q.Alternativas) {
		return nil
	}
	if regalaLaRespuesta(q.Alternativas[q.Correcta], q.Explicacion) {
		return []string{donde + ": la explicación nombra la correcta: da contexto, no la respuesta"}
	}
	return nil
}

func revisarAlternativas(donde string, q Pregunta) []string {
	if len(q.Alternativas) != numAlternativas {
		return []string{fmt.Sprintf("%s: trae %d alternativas: tienen que ser %d", donde, len(q.Alternativas), numAlternativas)}
	}
	var motivos []string
	if q.Correcta < 0 || q.Correcta >= numAlternativas {
		motivos = append(motivos, fmt.Sprintf("%s: la correcta es la %d y las alternativas van de 0 a %d", donde, q.Correcta, numAlternativas-1))
	}
	vistas := map[string]bool{}
	for _, a := range q.Alternativas {
		clave := normalizar(a)
		if clave == "" {
			motivos = append(motivos, donde+": una alternativa está vacía")
			continue
		}
		if vistas[clave] {
			motivos = append(motivos, fmt.Sprintf("%s: dos alternativas iguales («%s»)", donde, strings.TrimSpace(a)))
		}
		vistas[clave] = true
		if regalaLaRespuesta(a, q.Texto) {
			motivos = append(motivos, fmt.Sprintf("%s: la alternativa «%s» aparece tal cual en el texto", donde, strings.TrimSpace(a)))
		}
	}
	return motivos
}

// regalaLaRespuesta: una alternativa de dos o más palabras que aparece entera en el texto. Una de una palabra («Sí»,
// «No») aparece por azar y no regala nada.
func regalaLaRespuesta(alternativa, texto string) bool {
	a := normalizar(alternativa)
	if len(strings.Fields(a)) < 2 {
		return false
	}
	return strings.Contains(" "+normalizar(texto)+" ", " "+a+" ")
}

func revisarEvidencia(evidencia string, n Novedad) string {
	e := strings.TrimSpace(evidencia)
	if reCita.MatchString(e) && n.Citables[e] {
		return ""
	}
	if reCita.MatchString(e) {
		return fmt.Sprintf("la evidencia %s no está en las fichas del PR (una invariante o decisión: ficha#id)", e)
	}
	m := reLinea.FindStringSubmatch(e)
	if m == nil {
		return fmt.Sprintf("la evidencia %q no es ficha#id ni ruta:línea", evidencia)
	}
	linea, _ := strconv.Atoi(m[2])
	if n.Lineas[m[1]][linea] {
		return ""
	}
	return fmt.Sprintf("la evidencia %s no es una línea que el PR agregó o cambió", e)
}

// revisarLargos: si la correcta es la más larga en más de la mitad de las preguntas, se adivina sin leer.
func revisarLargos(b Banco) []string {
	total, larga := 0, 0
	for _, p := range b.Puntos {
		for _, q := range []Pregunta{p.Principal, p.Reserva} {
			total++
			if laCorrectaEsLaMasLarga(q) {
				larga++
			}
		}
	}
	if total == 0 || larga*2 <= total {
		return nil
	}
	return []string{fmt.Sprintf("la correcta es la más larga en %d de %d preguntas: se adivina sin leer; iguala los largos", larga, total)}
}

func laCorrectaEsLaMasLarga(q Pregunta) bool {
	if q.Correcta < 0 || q.Correcta >= len(q.Alternativas) {
		return false
	}
	largo := utf8.RuneCountInString(strings.TrimSpace(q.Alternativas[q.Correcta]))
	for i, a := range q.Alternativas {
		if i != q.Correcta && utf8.RuneCountInString(strings.TrimSpace(a)) >= largo {
			return false
		}
	}
	return true
}

func normalizar(s string) string {
	s = strings.ToLower(s)
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune("¿?¡!.,;:«»\"'()", r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// Barajar devuelve una copia con las alternativas de cada pregunta en otro orden: la posición de la correcta no la
// decide la IA.
func Barajar(b Banco, r *rand.Rand) Banco {
	out := Banco{PR: b.PR, Relato: b.Relato, Puntos: make([]Punto, len(b.Puntos))}
	for i, p := range b.Puntos {
		p.Principal = barajarPregunta(p.Principal, r)
		p.Reserva = barajarPregunta(p.Reserva, r)
		out.Puntos[i] = p
	}
	return out
}

func barajarPregunta(q Pregunta, r *rand.Rand) Pregunta {
	orden := r.Perm(len(q.Alternativas))
	alternativas := make([]string, len(q.Alternativas))
	correcta := q.Correcta
	for nuevo, viejo := range orden {
		alternativas[nuevo] = q.Alternativas[viejo]
		if viejo == q.Correcta {
			correcta = nuevo
		}
	}
	q.Alternativas = alternativas
	q.Correcta = correcta
	return q
}
