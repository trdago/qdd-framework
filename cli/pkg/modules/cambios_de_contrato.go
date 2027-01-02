package modules

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Rule: Prohibido usar 'else'
// DATA-02 (RFC 0032): cambiar un contrato de datos ya entregado lo aprueba la persona. Medido 2026-12-07: en las 14
// veces que el pedido 10 rompió el CSV, la IA reescribió la aserción de la prueba que fijaba las columnas.

// CambioDeContrato es un cambio exacto a un contrato: su forma o su clave en la ficha, o un trozo de una prueba que lo
// cita. Huella identifica ese cambio: la persona aprueba esa huella y cualquier otro cambio vuelve a preguntar.
// Tipo vacío es un contrato de datos; TipoPromesa, un invariante de una ficha aprobada (Superficie es su texto).
type CambioDeContrato struct {
	Tipo       string   `json:"tipo,omitempty"`
	Ficha      string   `json:"ficha"`
	Superficie string   `json:"superficie"`
	Archivo    string   `json:"archivo"`
	Antes      []string `json:"antes"`
	Ahora      []string `json:"ahora"`
	Huella     string   `json:"huella"`
}

func huellaDeCambio(c CambioDeContrato) string {
	suma := sha256.Sum256([]byte(c.Archivo + "\n--\n" + strings.Join(c.Antes, "\n") + "\n++\n" + strings.Join(c.Ahora, "\n")))
	return hex.EncodeToString(suma[:6])
}

// TipoPromesa marca el cambio a una prueba que cita un invariante de una ficha aprobada (RFC 0030, parte 2 con fichas).
const TipoPromesa = "promesa"

// citaDe es lo que una cita «contrato: ficha#id» nombra: un contrato de datos o una promesa.
type citaDe struct {
	ficha, superficie, tipo string
}

// CambiosDeContrato son los cambios sin commitear (contra HEAD) a contratos de datos de las fichas de mods y a las
// pruebas que citan una promesa de una ficha que en HEAD estaba aprobada.
func CambiosDeContrato(root string, mods []Module) []CambioDeContrato {
	superficies := promesasAprobadas(root, mods) // ficha#id → lo citaDe
	for _, m := range mods {
		for _, c := range m.ObjetivoTecnologico.Contratos {
			superficies[m.ID+"#"+c.IDForma()] = citaDe{m.ID, c.Superficie, ""}
			superficies[m.ID+"#"+c.IDClave()] = citaDe{m.ID, c.Superficie, ""}
		}
	}
	out := cambiosEnFichas(root, mods)
	for _, t := range trozosDelCambio(root) {
		if !esArchivoDePruebas(t.archivo) && !isTestFile(t.archivo) {
			continue
		}
		if len(quitadasDeVerdad(t)) == 0 {
			continue
		}
		cita, ok := citaDelTrozo(root, t, superficies)
		if !ok {
			continue
		}
		c := CambioDeContrato{Tipo: cita.tipo, Ficha: cita.ficha, Superficie: cita.superficie, Archivo: t.archivo, Antes: t.quitadas, Ahora: t.agregadas}
		c.Huella = huellaDeCambio(c)
		out = append(out, c)
	}
	return out
}

// promesasAprobadas son los invariantes de cada ficha tal como estaba en HEAD, si allí estaba aprobada: la promesa que
// la persona aprobó. Leerla de HEAD hace que reescribir el invariante en el mismo cambio no la esquive.
func promesasAprobadas(root string, mods []Module) map[string]citaDe {
	out := map[string]citaDe{}
	for _, m := range mods {
		antes, err := gitEn(root, "show", "HEAD:"+relDe(root, m.File))
		if err != nil {
			continue
		}
		viejo, err := Parse([]byte(antes))
		if err != nil || viejo.Estado != EstadoAprobado {
			continue
		}
		for _, texto := range viejo.ObjetivoTecnologico.Invariantes {
			out[m.ID+"#"+IDInvariante(texto)] = citaDe{m.ID, texto, TipoPromesa}
		}
	}
	return out
}

// cambiosEnFichas: un contrato que estaba en HEAD y cambió su forma o su clave, o se quitó. Uno nuevo no pregunta.
func cambiosEnFichas(root string, mods []Module) []CambioDeContrato {
	var out []CambioDeContrato
	for _, m := range mods {
		rel := relDe(root, m.File)
		antes, err := gitEn(root, "show", "HEAD:"+rel)
		if err != nil {
			continue
		}
		viejo, err := Parse([]byte(antes))
		if err != nil {
			continue
		}
		ahora := map[string]ContratoDeDatos{}
		for _, c := range m.ObjetivoTecnologico.Contratos {
			ahora[c.Superficie] = c
		}
		for _, v := range viejo.ObjetivoTecnologico.Contratos {
			n, sigue := ahora[v.Superficie]
			if sigue && n.Forma == v.Forma && n.Clave == v.Clave {
				continue
			}
			c := CambioDeContrato{Ficha: m.ID, Superficie: v.Superficie, Archivo: rel,
				Antes: []string{"forma: " + v.Forma, "clave: " + v.Clave}, Ahora: []string{"(quitado)"}}
			if sigue {
				c.Ahora = []string{"forma: " + n.Forma, "clave: " + n.Clave}
			}
			c.Huella = huellaDeCambio(c)
			out = append(out, c)
		}
	}
	return out
}

// quitadasDeVerdad: las líneas que el trozo quita y no vuelven iguales (sin blancos ni comentarios). La que vuelve solo
// con una coma al final sigue (FND-416): es el último dato de una lista que ganó otro debajo.
func quitadasDeVerdad(t trozo) []string {
	siguen := map[string]bool{}
	for _, l := range t.agregadas {
		l = strings.TrimSpace(l)
		siguen[l] = true
		siguen[strings.TrimSuffix(l, ",")] = true
	}
	var out []string
	for _, l := range t.quitadas {
		l = strings.TrimSpace(l)
		if l == "" || comentario.MatchString(l) || siguen[l] {
			continue
		}
		out = append(out, l)
	}
	return out
}

var inicioDePrueba = regexp.MustCompile(`^\s*(?:test|it)\s*\(`)

func esInicio(l string) bool { return definicion.MatchString(l) || inicioDePrueba.MatchString(l) }

// citaDelTrozo: el contrato que cita la prueba que contiene el trozo (en HEAD), o el archivo entero si la cita está antes
// de la primera definición.
func citaDelTrozo(root string, t trozo, superficies map[string]citaDe) (citaDe, bool) {
	texto, err := gitEn(root, "show", "HEAD:"+t.archivo)
	if err != nil {
		return citaDe{}, false
	}
	lineas := strings.Split(texto, "\n")
	primera := len(lineas)
	for i, l := range lineas {
		if esInicio(l) {
			primera = i
			break
		}
	}
	inicio := min(max(t.desde-1, 0), len(lineas)-1)
	for inicio > 0 && !esInicio(lineas[inicio]) {
		inicio--
	}
	fin := inicio + 1
	for fin < len(lineas) && !esInicio(lineas[fin]) {
		fin++
	}
	// Los comentarios pegados a la definición siguiente son de ella, no de esta.
	for fin > inicio+1 && (strings.TrimSpace(lineas[fin-1]) == "" || esComentarioODecorador(lineas[fin-1])) {
		fin--
	}
	arriba := inicio
	for arriba > 0 && esComentarioODecorador(lineas[arriba-1]) {
		arriba--
	}
	zona := append(append([]string{}, lineas[:primera]...), lineas[arriba:fin]...)
	for _, l := range zona {
		for _, m := range reCita.FindAllStringSubmatch(l, -1) {
			if s, ok := superficies[m[1]+"#"+m[2]]; ok {
				return s, true
			}
		}
	}
	return citaDe{}, false
}

func esComentarioODecorador(l string) bool {
	l = strings.TrimSpace(l)
	return comentario.MatchString(l) || strings.HasPrefix(l, "@")
}

type trozo struct {
	archivo   string
	desde     int // primera línea quitada o, si no quita, donde agrega, en el archivo de HEAD
	quitadas  []string
	agregadas []string
}

var cabeceraVieja = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+\d+(?:,\d+)? @@`)

// trozosDelCambio son los trozos de git diff HEAD de los archivos que ya existían, con su línea en HEAD.
func trozosDelCambio(root string) []trozo {
	salida, err := gitEn(root, "-c", "core.quotepath=false", "diff", "HEAD", "--unified=0", "--no-color", "--no-ext-diff",
		"--diff-filter=M", "--src-prefix=a/", "--dst-prefix=b/")
	if err != nil {
		return nil
	}
	var out []trozo
	archivo := ""
	s := bufio.NewScanner(strings.NewReader(salida))
	s.Buffer(make([]byte, 1024*1024), 1024*1024)
	for s.Scan() {
		l := s.Text()
		if strings.HasPrefix(l, "+++ ") {
			archivo = strings.TrimPrefix(strings.TrimPrefix(l, "+++ "), "b/")
			continue
		}
		if strings.HasPrefix(l, "--- ") {
			continue
		}
		if m := cabeceraVieja.FindStringSubmatch(l); m != nil {
			desde, _ := strconv.Atoi(m[1])
			out = append(out, trozo{archivo: archivo, desde: desde})
			continue
		}
		if len(out) == 0 {
			continue
		}
		t := &out[len(out)-1]
		if strings.HasPrefix(l, "-") {
			t.quitadas = append(t.quitadas, l[1:])
			continue
		}
		if strings.HasPrefix(l, "+") {
			t.agregadas = append(t.agregadas, l[1:])
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].archivo < out[j].archivo })
	return out
}
