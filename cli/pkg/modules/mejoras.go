package modules

import (
	"fmt"
	"path"
	"strconv"
	"strings"
)

// Rule: Prohibido usar 'else'
// RFC 0034 (la persona, 2026-12-12: «si es mejora se tiene que medir la mejora y dejar registro de lo que significó»;
// eligió «Por ficha, frena sin medir»). El código que cambia dentro de una ficha aprobada, si no es un arreglo, lo
// declara la ficha: una promesa nueva es funcionalidad nueva; un registro en mejoras, una mejora medida. Medido en 300
// PRs de QDD: deducirlo del diff no basta, porque una mejora también agrega funciones.

// Mejora es lo que una mejora logró, medido antes y después con el mismo comando.
type Mejora struct {
	Fecha     string `yaml:"fecha"`
	Que       string `yaml:"que"`
	Metrica   string `yaml:"metrica"`
	Antes     string `yaml:"antes"`
	Despues   string `yaml:"despues"`
	Como      string `yaml:"como"`
	Calidad   string `yaml:"calidad"`
	Significa string `yaml:"significa"`
}

// Declaracion es lo que la ficha dice del cambio sin commitear en sus rutas.
type Declaracion struct {
	Codigo         []string // archivos de código cambiados en sus rutas, sin pruebas
	Arreglo        bool     // el cambio trae un finding
	PromesasNuevas []string
	MejorasNuevas  []Mejora
}

// Declarado: no hay código cambiado, o es un arreglo, o la ficha dice qué fue.
func (d Declaracion) Declarado() bool {
	return len(d.Codigo) == 0 || d.Arreglo || len(d.PromesasNuevas) > 0 || len(d.MejorasNuevas) > 0
}

// DeclaracionDelCambio compara la ficha con la que estaba aprobada en HEAD. Una ficha nueva o en borrador en HEAD no
// tiene nada aprobado que declarar: nace como funcionalidad nueva.
func DeclaracionDelCambio(root string, m Module) Declaracion {
	antes, err := gitEn(root, "show", "HEAD:"+relDe(root, m.File))
	if err != nil {
		return Declaracion{}
	}
	viejo, err := Parse([]byte(antes))
	if err != nil || viejo.Estado != EstadoAprobado {
		return Declaracion{}
	}
	return Declaracion{
		Codigo:         codigoCambiado(root, m.Rutas),
		Arreglo:        cambiado(root, ".qdd/project/findings"),
		PromesasNuevas: nuevos(viejo.ObjetivoTecnologico.Invariantes, m.ObjetivoTecnologico.Invariantes),
		MejorasNuevas:  mejorasNuevas(viejo.Mejoras, m.Mejoras),
	}
}

func codigoCambiado(root string, rutas []string) []string {
	agregadas, quitadas := lineasDelCambio(root, "", rutas...)
	for archivo, l := range quitadas {
		agregadas[archivo] = append(agregadas[archivo], l...)
	}
	for _, nuevo := range noSeguidos(root, rutas...) {
		agregadas[nuevo] = nil
	}
	var out []string
	for _, archivo := range ordenados(agregadas) {
		if !sourceExts[path.Ext(archivo)] || esArchivoDePruebas(archivo) || isTestFile(archivo) {
			continue
		}
		out = append(out, archivo)
	}
	return out
}

func nuevos(antes, ahora []string) []string {
	habia := map[string]bool{}
	for _, x := range antes {
		habia[strings.Join(strings.Fields(x), " ")] = true
	}
	var out []string
	for _, x := range ahora {
		if !habia[strings.Join(strings.Fields(x), " ")] {
			out = append(out, x)
		}
	}
	return out
}

func mejorasNuevas(antes, ahora []Mejora) []Mejora {
	habia := map[Mejora]bool{}
	for _, x := range antes {
		habia[x] = true
	}
	var out []Mejora
	for _, x := range ahora {
		if !habia[x] {
			out = append(out, x)
		}
	}
	return out
}

// ProblemasDeMejora: todos los campos son obligatorios, calidad también, y antes y despues son números.
func ProblemasDeMejora(x Mejora) []string {
	campos := []struct{ nombre, valor string }{{"fecha", x.Fecha}, {"que", x.Que}, {"metrica", x.Metrica}, {"antes", x.Antes},
		{"despues", x.Despues}, {"como", x.Como}, {"calidad", x.Calidad}, {"significa", x.Significa}}
	var out []string
	for _, c := range campos {
		if strings.TrimSpace(c.valor) == "" {
			out = append(out, c.nombre+": obligatorio")
		}
	}
	for _, c := range campos[3:5] {
		if strings.TrimSpace(c.valor) != "" && !esNumero(c.valor) {
			out = append(out, fmt.Sprintf("%s: un número de la métrica, no «%s»", c.nombre, c.valor))
		}
	}
	return out
}

func esNumero(s string) bool {
	_, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(s), ",", "."), 64)
	return err == nil
}

// lineaDeMejora es como el contexto muestra una mejora: qué, cuánto, qué significa y cómo repetir la medición.
func lineaDeMejora(x Mejora) string {
	return fmt.Sprintf("%s · %s: %s → %s %s; %s (medido con «%s»; %s)", x.Fecha, x.Que, x.Antes, x.Despues, x.Metrica, x.Significa, x.Como, x.Calidad)
}

func mejorasDe(m Module) []string {
	out := make([]string, 0, len(m.Mejoras))
	for _, x := range m.Mejoras {
		out = append(out, lineaDeMejora(x))
	}
	return out
}
