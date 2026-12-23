package flujo

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Rule: Prohibido usar 'else'

// Ítems de un nodo (pedido de la persona, 2026-11-07). Al probar con qdd-human son las pruebas de ese paso, cada una
// pendiente, pasada o fallada con su evidencia; en cualquier flujo sirven para notas, características y funciones. Se
// agregan desde el panel o el teléfono, como cualquier otra edición.

const (
	ItemPrueba         = "prueba"
	ItemNota           = "nota"
	ItemCaracteristica = "caracteristica"
	ItemFuncion        = "funcion"

	PruebaPendiente = "pendiente"
	PruebaPasa      = "pasa"
	PruebaFalla     = "falla"

	// VisibleCompartida marca un ítem que el cliente ve en la foto; sin marca, el ítem es interno (RFC 0025).
	VisibleCompartida = "compartida"

	maxItem          = 500
	maxItemsPorNodo  = 50
	maxEvidenciaItem = 300
	// maxCorrida: un paso de una prueba que dura más de un día no es una corrida, es una marca equivocada (MEJ-041).
	maxCorrida = 24 * time.Hour
)

var tiposDeItem = []string{ItemPrueba, ItemNota, ItemCaracteristica, ItemFuncion}

var estadosDePrueba = []string{PruebaPendiente, PruebaPasa, PruebaFalla}

// Item es una prueba, una nota, una característica o una función de un nodo. Estado, Evidencia y Cuando son de una prueba.
type Item struct {
	ID        string `yaml:"id" json:"id"`
	Tipo      string `yaml:"tipo" json:"tipo"`
	Texto     string `yaml:"texto" json:"texto"`
	Estado    string `yaml:"estado,omitempty" json:"estado,omitempty"`
	Evidencia string `yaml:"evidencia,omitempty" json:"evidencia,omitempty"`
	Cuando    string `yaml:"cuando,omitempty" json:"cuando,omitempty"`
	// Inicio y Fin son cuándo la corrida entró y salió de este paso (RFC 3339, MEJ-041); vacíos si la marca no los trae.
	Inicio  string `yaml:"inicio,omitempty" json:"inicio,omitempty"`
	Fin     string `yaml:"fin,omitempty" json:"fin,omitempty"`
	Autor   string `yaml:"autor,omitempty" json:"autor,omitempty"`
	Visible string `yaml:"visible,omitempty" json:"visible,omitempty"`
}

// AgregarItem suma un ítem al nodo; una prueba nace pendiente. La IA ve qué hay que probar y cómo marcarlo.
func AgregarItem(nodo, tipo, texto string, ahora time.Time) Cambio {
	return agregarItemDe(nodo, tipo, texto, "", "", ahora)
}

// agregarItemDe suma el ítem a nombre de un invitado y con su visibilidad: la nota técnica del experto.
func agregarItemDe(nodo, tipo, texto, autor, visible string, ahora time.Time) Cambio {
	return func(f *Flujo) (hecho, error) {
		if !slices.Contains(tiposDeItem, tipo) {
			return hecho{}, fmt.Errorf("tipo de ítem %q: usa %s", tipo, strings.Join(tiposDeItem, ", "))
		}
		texto = limpiar(texto)
		if texto == "" {
			return hecho{}, fmt.Errorf("el ítem está vacío")
		}
		if largo := len([]rune(texto)); largo > maxItem {
			return hecho{}, fmt.Errorf("el ítem tiene %d caracteres: el tope es %d", largo, maxItem)
		}
		i, err := indiceDe(f, nodo)
		if err != nil {
			return hecho{}, err
		}
		n := &f.Nodos[i]
		if len(n.Items) >= maxItemsPorNodo {
			return hecho{}, fmt.Errorf("el nodo %q ya tiene %d ítems: el tope es %d", nodo, len(n.Items), maxItemsPorNodo)
		}
		it := Item{ID: idDeItem(n.Items), Tipo: tipo, Texto: texto, Autor: autor, Visible: visible}
		if tipo == ItemPrueba {
			it.Estado = PruebaPendiente
		}
		n.Items = append(n.Items, it)
		if problemas := problemasDeItem(n.ID, it); len(problemas) > 0 {
			return hecho{}, fmt.Errorf("%s", strings.Join(problemas, "; "))
		}
		h := hecho{linea: fmt.Sprintf("☐ %s «%s»: %s nueva %s%s: %s", n.ID, n.Nombre, tipo, it.ID, enLinea(it.Visible), texto), entera: true}
		if tipo == ItemPrueba {
			h.pista = fmt.Sprintf("Al probarla, márcala con: qdd flujo item marcar %s %s %s pasa|falla --evidencia <run o commit>", f.ID, n.ID, it.ID)
		}
		return h, nil
	}
}

// idDeItem es i<n> con n uno más que el mayor del nodo.
func idDeItem(items []Item) string {
	mayor := 0
	for _, it := range items {
		n, err := strconv.Atoi(strings.TrimPrefix(it.ID, "i"))
		if err == nil && n > mayor {
			mayor = n
		}
	}
	return "i" + strconv.Itoa(mayor+1)
}

// Corrida es cuándo la prueba entró y salió del paso (MEJ-041): las dos o ninguna, en RFC 3339.
type Corrida struct {
	Inicio string
	Fin    string
}

// duracion valida el tramo y dice cuánto duró; sin tramo, ok y cero.
func (c Corrida) duracion() (time.Duration, bool, error) {
	if c.Inicio == "" && c.Fin == "" {
		return 0, false, nil
	}
	if c.Inicio == "" || c.Fin == "" {
		return 0, false, fmt.Errorf("la corrida lleva --inicio y --fin juntos")
	}
	ini, err := time.Parse(time.RFC3339, c.Inicio)
	if err != nil {
		return 0, false, fmt.Errorf("--inicio %q no es una hora RFC 3339 (2026-11-07T10:00:00Z)", c.Inicio)
	}
	fin, err := time.Parse(time.RFC3339, c.Fin)
	if err != nil {
		return 0, false, fmt.Errorf("--fin %q no es una hora RFC 3339 (2026-11-07T10:00:00Z)", c.Fin)
	}
	d := fin.Sub(ini)
	if d < 0 {
		return 0, false, fmt.Errorf("--fin es anterior a --inicio")
	}
	if d > maxCorrida {
		return 0, false, fmt.Errorf("la corrida dura %s: más de un día no es un paso de una prueba", DuracionTexto(d))
	}
	return d, true, nil
}

// DuracionTexto escribe una duración para la persona: «<1 s», «12 s», «1 min 05 s», «1 h 02 min».
func DuracionTexto(d time.Duration) string {
	if d < time.Second {
		return "<1 s"
	}
	if d < time.Minute {
		return fmt.Sprintf("%d s", int(d/time.Second))
	}
	if d < time.Hour {
		return fmt.Sprintf("%d min %02d s", int(d/time.Minute), int(d%time.Minute/time.Second))
	}
	return fmt.Sprintf("%d h %02d min", int(d/time.Hour), int(d%time.Hour/time.Minute))
}

// MarcarItem pone el estado de una prueba. La evidencia es de esta marca: una marca nueva la reemplaza.
func MarcarItem(nodo, item, estado, evidencia string, ahora time.Time) Cambio {
	return MarcarItemConCorrida(nodo, item, estado, evidencia, Corrida{}, ahora)
}

// MarcarItemConCorrida es MarcarItem con el tramo de la corrida (MEJ-041). Como la evidencia, el tramo es de esta marca:
// una marca sin tramo borra el de la anterior, y la duración queda en la línea del historial.
func MarcarItemConCorrida(nodo, item, estado, evidencia string, corrida Corrida, ahora time.Time) Cambio {
	return func(f *Flujo) (hecho, error) {
		if !slices.Contains(estadosDePrueba, estado) {
			return hecho{}, fmt.Errorf("estado %q: usa %s", estado, strings.Join(estadosDePrueba, ", "))
		}
		evidencia = limpiar(evidencia)
		if largo := len([]rune(evidencia)); largo > maxEvidenciaItem {
			return hecho{}, fmt.Errorf("la evidencia tiene %d caracteres: el tope es %d", largo, maxEvidenciaItem)
		}
		n, it, err := itemDe(f, nodo, item)
		if err != nil {
			return hecho{}, err
		}
		if it.Tipo != ItemPrueba {
			return hecho{}, fmt.Errorf("el ítem %s de %q es %s: solo una prueba pasa o falla", item, nodo, it.Tipo)
		}
		d, conTramo, err := corrida.duracion()
		if err != nil {
			return hecho{}, err
		}
		it.Estado, it.Evidencia, it.Cuando = estado, evidencia, ahora.UTC().Format(time.RFC3339)
		it.Inicio, it.Fin = corrida.Inicio, corrida.Fin
		linea := fmt.Sprintf("%s %s «%s» %s %s: %s", simboloDePrueba(estado), n.ID, n.Nombre, it.ID, estado, it.Texto)
		if conTramo {
			linea += " (" + DuracionTexto(d) + ")"
		}
		return hecho{linea: linea, entera: true}, nil
	}
}

// VolverAProbar deja pendiente una prueba del nodo, o todas sus pruebas si item está vacío (MEJ-039). La evidencia y el
// cuándo quedan como la última corrida hasta la próxima marca, y la IA recibe cómo correrla y marcarla.
func VolverAProbar(nodo, item string) Cambio {
	return func(f *Flujo) (hecho, error) {
		i, err := indiceDe(f, nodo)
		if err != nil {
			return hecho{}, err
		}
		n := &f.Nodos[i]
		var ids, textos []string
		for j := range n.Items {
			it := &n.Items[j]
			if item != "" && it.ID != item {
				continue
			}
			if it.Tipo != ItemPrueba && item != "" {
				return hecho{}, fmt.Errorf("el ítem %s de %q es %s: solo una prueba se vuelve a probar", item, nodo, it.Tipo)
			}
			if it.Tipo != ItemPrueba {
				continue
			}
			it.Estado = PruebaPendiente
			ids = append(ids, it.ID)
			textos = append(textos, it.ID+" "+it.Texto)
		}
		if len(ids) == 0 && item != "" {
			return hecho{}, fmt.Errorf("el nodo %q no tiene un ítem %q", nodo, item)
		}
		if len(ids) == 0 {
			return hecho{}, fmt.Errorf("el nodo %q no tiene pruebas que volver a probar", nodo)
		}
		marcar := "<item>"
		if len(ids) == 1 {
			marcar = ids[0]
		}
		return hecho{
			linea: fmt.Sprintf("↻ %s «%s» volver a probar: %s", n.ID, n.Nombre, strings.Join(textos, "; ")),
			pista: fmt.Sprintf("Córrela con qdd certify human (qdd-human-certifier); en cada paso, muéstralo en vivo con qdd flujo item avance %s %s %s --paso \"<qué hace>\" [--captura <png>], y márcala con: qdd flujo item marcar %s %s %s pasa|falla --evidencia <run>",
				f.ID, n.ID, marcar, f.ID, n.ID, marcar),
			entera: true,
		}, nil
	}
}

func simboloDePrueba(estado string) string {
	if estado == PruebaPasa {
		return "✓"
	}
	if estado == PruebaFalla {
		return "✗"
	}
	return "☐"
}

// QuitarItem saca un ítem del nodo.
func QuitarItem(nodo, item string) Cambio {
	return func(f *Flujo) (hecho, error) {
		n, it, err := itemDe(f, nodo, item)
		if err != nil {
			return hecho{}, err
		}
		texto := it.Texto
		n.Items = slices.DeleteFunc(n.Items, func(x Item) bool { return x.ID == item })
		return hecho{linea: fmt.Sprintf("− %s «%s» quitó %s: %s", n.ID, n.Nombre, item, texto)}, nil
	}
}

func itemDe(f *Flujo, nodo, item string) (*Nodo, *Item, error) {
	i, err := indiceDe(f, nodo)
	if err != nil {
		return nil, nil, err
	}
	n := &f.Nodos[i]
	j := slices.IndexFunc(n.Items, func(x Item) bool { return x.ID == item })
	if j < 0 {
		return nil, nil, fmt.Errorf("el nodo %q no tiene un ítem %q", nodo, item)
	}
	return n, &n.Items[j], nil
}

func problemasDeItems(nodo string, items []Item) []string {
	var problemas []string
	vistos := map[string]bool{}
	for _, it := range items {
		if vistos[it.ID] || !idValido.MatchString(it.ID) {
			problemas = append(problemas, fmt.Sprintf("el nodo %q tiene un ítem con id %q repetido o inválido", nodo, it.ID))
		}
		vistos[it.ID] = true
		problemas = append(problemas, problemasDeItem(nodo, it)...)
	}
	return problemas
}

func problemasDeItem(nodo string, it Item) []string {
	if !slices.Contains(tiposDeItem, it.Tipo) {
		return []string{fmt.Sprintf("el ítem %s de %q es de tipo %q: usa %s", it.ID, nodo, it.Tipo, strings.Join(tiposDeItem, ", "))}
	}
	if strings.TrimSpace(it.Texto) == "" {
		return []string{fmt.Sprintf("el ítem %s de %q está vacío", it.ID, nodo)}
	}
	if it.Tipo != ItemPrueba && it.Estado != "" {
		return []string{fmt.Sprintf("el ítem %s de %q es %s: solo una prueba tiene estado", it.ID, nodo, it.Tipo)}
	}
	if it.Visible != "" && it.Visible != VisibleCompartida {
		return []string{fmt.Sprintf("el ítem %s de %q tiene visible %q: usa %s o nada (interna)", it.ID, nodo, it.Visible, VisibleCompartida)}
	}
	if it.Tipo == ItemPrueba && it.Visible != "" {
		return []string{fmt.Sprintf("la prueba %s de %q no se comparte: el cliente nunca ve pruebas", it.ID, nodo)}
	}
	if it.Tipo == ItemPrueba && !slices.Contains(estadosDePrueba, it.Estado) {
		return []string{fmt.Sprintf("la prueba %s de %q tiene estado %q: usa %s", it.ID, nodo, it.Estado, strings.Join(estadosDePrueba, ", "))}
	}
	return nil
}

// contarPruebas suma las pruebas de todos los nodos por estado; nil si el flujo no tiene ninguna.
func contarPruebas(f Flujo) *ConteoPruebas {
	var c ConteoPruebas
	for _, n := range f.Nodos {
		for _, it := range n.Items {
			if it.Tipo != ItemPrueba {
				continue
			}
			c.Pasa += btoi(it.Estado == PruebaPasa)
			c.Falla += btoi(it.Estado == PruebaFalla)
			c.Pendiente += btoi(it.Estado == PruebaPendiente)
		}
	}
	if c == (ConteoPruebas{}) {
		return nil
	}
	return &c
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// CompartirItem deja que el cliente vea el ítem en la foto, o lo vuelve interno. Una prueba nunca se comparte.
func CompartirItem(nodo, item string, compartida bool) Cambio {
	return func(f *Flujo) (hecho, error) {
		n, it, err := itemDe(f, nodo, item)
		if err != nil {
			return hecho{}, err
		}
		if it.Tipo == ItemPrueba {
			return hecho{}, fmt.Errorf("el ítem %s de %q es una prueba: el cliente nunca ve pruebas", item, nodo)
		}
		it.Visible = ""
		if compartida {
			it.Visible = VisibleCompartida
		}
		return hecho{linea: fmt.Sprintf("%s «%s» %s queda %s: %s", n.ID, n.Nombre, it.ID, visibilidad(it.Visible), it.Texto)}, nil
	}
}

func visibilidad(visible string) string {
	if visible == VisibleCompartida {
		return "compartida con el cliente"
	}
	return "interna"
}

// enLinea marca en la línea para la IA un ítem que el cliente verá.
func enLinea(visible string) string {
	if visible == "" {
		return ""
	}
	return " (" + visibilidad(visible) + ")"
}
