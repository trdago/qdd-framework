// Package mapa es el mapa de funcionalidades (RFC 0035): un flujo, .qdd/project/flujos/mapa.yaml, cuyos nodos son lo que
// el producto hace visto por quien lo usa. Cada nodo cita las promesas de las fichas que lo cumplen (ficha#id) y de
// ellas se calcula lo demás, sin copiar nada: si tienen prueba, dónde vive en el código y qué quedó desfasado.
package mapa

// Rule: Prohibido usar 'else'

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/qdd-framework/qdd/pkg/flujo"
	"github.com/qdd-framework/qdd/pkg/modules"
)

const (
	// ID es el id del flujo del mapa.
	ID = "mapa"

	// Estados de un nodo. «Con prueba» dice que cada promesa tiene una prueba que la cita, no que pasó: el resultado de
	// cada prueba todavía no se guarda (fase 2 del RFC).
	ConPrueba   = "con prueba"
	SinPrueba   = "sin prueba"
	SinPromesas = "sin promesas"
	Desfasado   = "desfasado"

	// Inicio es el nodo con que nace el mapa: las funcionalidades cuelgan de él hasta que la persona las ordena.
	Inicio = "inicio"

	ReglaSinMapa   = "MAP-01-PROMESA-SIN-MAPA"
	ReglaDesfasado = "MAP-02-MAPA-DESFASADO"
)

// Origen es desde cuándo existe una promesa: la fecha del commit que la trajo y la primera versión que la publicó
// (vacía si todavía no sale en ninguna). Sin git, vacío: nunca se inventa una fecha.
type Origen struct {
	Fecha   string `json:"fecha,omitempty"`
	Version string `json:"version,omitempty"`
}

// Promesa es una cita de un nodo, resuelta contra las fichas de hoy.
type Promesa struct {
	Cita    string   `json:"cita"`
	Ficha   string   `json:"ficha"`
	Texto   string   `json:"texto,omitempty"`
	Pruebas []string `json:"pruebas"`
	Existe  bool     `json:"existe"`
	Desde   Origen   `json:"desde,omitzero"`
}

// Nodo es una funcionalidad del mapa con lo calculado de sus promesas.
type Nodo struct {
	ID       string    `json:"id"`
	Nombre   string    `json:"nombre"`
	Grupo    string    `json:"grupo,omitempty"`
	Estado   string    `json:"estado"`
	Promesas []Promesa `json:"promesas"`
	Fichas   []string  `json:"fichas"`
	Rutas    []string  `json:"rutas"`
	// Desde es el de su promesa más antigua.
	Desde Origen `json:"desde,omitzero"`
}

// Grupo son las promesas de una ficha que ningún nodo cita, con la operación lista para proponerlas como un nodo
// (qdd flujo proponer mapa '<operación>'); la IA cambia el nombre por lo que hace, dicho por quien lo usa.
type Grupo struct {
	Ficha     string    `json:"ficha"`
	Nombre    string    `json:"nombre"`
	Promesas  []Promesa `json:"promesas"`
	Operacion string    `json:"operacion"`
}

// Aviso es lo que MAP-01 o MAP-02 encontró.
type Aviso struct {
	Regla   string `json:"regla"`
	Cita    string `json:"cita"`
	Nodo    string `json:"nodo,omitempty"`
	Mensaje string `json:"mensaje"`
}

type conocida struct {
	ficha, texto string
	aprobada     bool
	rutas        []string
}

// Calcular resuelve cada nodo del flujo contra las fichas y las pruebas que citan sus invariantes (ruta:línea por cita).
func Calcular(f flujo.Flujo, mods []modules.Module, citas map[string][]string) []Nodo {
	return CalcularConOrigen(f, mods, citas, nil)
}

// CalcularConOrigen es Calcular con desde cuándo existe cada promesa; origen nil no lo calcula.
func CalcularConOrigen(f flujo.Flujo, mods []modules.Module, citas map[string][]string, origen func(ficha, texto string) Origen) []Nodo {
	promesas := conocidas(mods)
	out := make([]Nodo, 0, len(f.Nodos))
	for _, n := range f.Nodos {
		out = append(out, conOrigen(calcular(n, promesas, citas), origen))
	}
	return out
}

func conOrigen(n Nodo, origen func(ficha, texto string) Origen) Nodo {
	if origen == nil {
		return n
	}
	for i, p := range n.Promesas {
		if !p.Existe {
			continue
		}
		n.Promesas[i].Desde = origen(p.Ficha, p.Texto)
		if masAntiguo(n.Promesas[i].Desde, n.Desde) {
			n.Desde = n.Promesas[i].Desde
		}
	}
	return n
}

func masAntiguo(a, b Origen) bool {
	return a.Fecha != "" && (b.Fecha == "" || a.Fecha < b.Fecha)
}

// Candidatas junta por ficha aprobada las promesas que ningún nodo cita. Sin todas, solo las que se ven desde afuera
// (hablan de la persona, el panel, el teléfono o un comando): las internas no necesitan nodo.
func Candidatas(nodos []Nodo, mods []modules.Module, todas bool) []Grupo {
	ya := citadas(nodos)
	ordenadas := append([]modules.Module{}, mods...)
	sort.SliceStable(ordenadas, func(i, j int) bool { return ordenadas[i].ID < ordenadas[j].ID })
	var grupos []Grupo
	for _, m := range ordenadas {
		g := grupoDe(m, ya, todas)
		if len(g.Promesas) > 0 {
			grupos = append(grupos, g)
		}
	}
	return grupos
}

func grupoDe(m modules.Module, ya map[string]bool, todas bool) Grupo {
	g := Grupo{Ficha: m.ID, Nombre: m.Nombre, Promesas: []Promesa{}}
	if m.Estado != modules.EstadoAprobado {
		return g
	}
	var citas []string
	for _, texto := range m.ObjetivoTecnologico.Invariantes {
		c := m.ID + "#" + modules.IDInvariante(texto)
		if ya[c] || (!todas && !SeVeDesdeAfuera(texto)) {
			continue
		}
		g.Promesas = append(g.Promesas, Promesa{Cita: c, Ficha: m.ID, Texto: texto, Pruebas: []string{}, Existe: true})
		citas = append(citas, c)
	}
	g.Operacion = operacionDe(m.Nombre, citas)
	return g
}

func operacionDe(nombre string, citas []string) string {
	op := struct {
		Op       string   `json:"op"`
		Nodo     string   `json:"nodo"`
		Rama     bool     `json:"rama"`
		Nombre   string   `json:"nombre"`
		Promesas []string `json:"promesas"`
	}{"agregar", Inicio, true, nombre, citas}
	datos, _ := json.Marshal(op)
	return string(datos)
}

// palabrasDeAfuera marcan una promesa que se ve desde afuera. Es una búsqueda de palabras: con --todas entra el resto.
var palabrasDeAfuera = []string{"la persona", "el usuario", "quien ", "cliente", "panel", "teléfono", "pantalla", "botón", "qdd "}

// SeVeDesdeAfuera dice si la promesa habla de quien usa el producto.
func SeVeDesdeAfuera(texto string) bool {
	bajo := strings.ToLower(texto)
	for _, p := range palabrasDeAfuera {
		if strings.Contains(bajo, p) {
			return true
		}
	}
	return false
}

// Avisos devuelve, en este orden, las promesas aprobadas que no estaban en base y ningún nodo cita (MAP-01) y las citas a
// promesas que ya no existen (MAP-02). base nil (el mapa no está en git) no pide nada por MAP-01.
func Avisos(nodos []Nodo, mods []modules.Module, base map[string]bool) []Aviso {
	avisos := sinMapa(mods, citadas(nodos), base)
	for _, n := range nodos {
		for _, p := range n.Promesas {
			if p.Existe {
				continue
			}
			avisos = append(avisos, Aviso{Regla: ReglaDesfasado, Cita: p.Cita, Nodo: n.ID,
				Mensaje: fmt.Sprintf("el nodo «%s» del mapa cita %s, que ya no es una promesa de ninguna ficha: cita la de hoy o quítala", n.Nombre, p.Cita)})
		}
	}
	return avisos
}

func conocidas(mods []modules.Module) map[string]conocida {
	out := map[string]conocida{}
	for _, m := range mods {
		for _, texto := range m.ObjetivoTecnologico.Invariantes {
			out[m.ID+"#"+modules.IDInvariante(texto)] = conocida{ficha: m.ID, texto: texto, aprobada: m.Estado == modules.EstadoAprobado, rutas: m.Rutas}
		}
	}
	return out
}

func calcular(n flujo.Nodo, promesas map[string]conocida, citas map[string][]string) Nodo {
	out := Nodo{ID: n.ID, Nombre: n.Nombre, Grupo: n.Grupo, Promesas: []Promesa{}, Fichas: []string{}, Rutas: []string{}}
	for _, c := range n.Promesas {
		k, existe := promesas[c]
		pruebas := append([]string{}, citas[c]...)
		sort.Strings(pruebas)
		out.Promesas = append(out.Promesas, Promesa{Cita: c, Ficha: strings.SplitN(c, "#", 2)[0], Texto: k.texto, Pruebas: pruebas, Existe: existe})
		if existe {
			out.Fichas = sumar(out.Fichas, k.ficha)
			out.Rutas = sumar(out.Rutas, k.rutas...)
		}
	}
	out.Estado = estadoDe(out.Promesas)
	return out
}

func estadoDe(promesas []Promesa) string {
	if len(promesas) == 0 {
		return SinPromesas
	}
	estado := ConPrueba
	for _, p := range promesas {
		if !p.Existe {
			return Desfasado
		}
		if len(p.Pruebas) == 0 {
			estado = SinPrueba
		}
	}
	return estado
}

func sumar(lista []string, nuevos ...string) []string {
	for _, n := range nuevos {
		if !contiene(lista, n) {
			lista = append(lista, n)
		}
	}
	return lista
}

func contiene(lista []string, s string) bool {
	for _, x := range lista {
		if x == s {
			return true
		}
	}
	return false
}

func citadas(nodos []Nodo) map[string]bool {
	out := map[string]bool{}
	for _, n := range nodos {
		for _, p := range n.Promesas {
			out[p.Cita] = true
		}
	}
	return out
}

// sinMapa: las promesas de fichas aprobadas que no estaban cuando se creó el mapa y que ningún nodo cita, por ficha y en
// su orden. Sin base (el mapa no está en git) no se pide nada: todo lo de hoy cuenta como base.
func sinMapa(mods []modules.Module, citadas, base map[string]bool) []Aviso {
	if base == nil {
		return nil
	}
	sort.SliceStable(mods, func(i, j int) bool { return mods[i].ID < mods[j].ID })
	var avisos []Aviso
	for _, m := range mods {
		if m.Estado != modules.EstadoAprobado {
			continue
		}
		for _, texto := range m.ObjetivoTecnologico.Invariantes {
			c := m.ID + "#" + modules.IDInvariante(texto)
			if base[c] || citadas[c] {
				continue
			}
			avisos = append(avisos, Aviso{Regla: ReglaSinMapa, Cita: c,
				Mensaje: fmt.Sprintf("la promesa %s («%s») llegó después del mapa y ningún nodo la cita: súmala a la funcionalidad que cumple, o a una nueva", c, recortar(texto, 90))})
		}
	}
	return avisos
}

func recortar(s string, n int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}
