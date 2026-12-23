package modules

import (
	"fmt"
	"strings"
)

// Rule: Prohibido usar 'else'
// Agregado es lo nuevo que una IA suma a una ficha que ya existe. RFC 0030 (2026-12-07): reescribir la ficha entera
// para sumar una decisión repetía 85–90 % del texto en cada guardado y era la mayor parte de la salida extra de QDD.
type Agregado struct {
	Decisiones  []string
	Invariantes []string
	Comandos    []string
	Rutas       []string
	Fuentes     []string
	Cambios     []Cambio
}

// Cambio reemplaza el texto de una decisión o invariante por su id (plan 1 de tiempo, 2026-12-07): el id entero de 8
// letras o un prefijo de al menos 4, el que el contexto muestra entre corchetes.
type Cambio struct {
	ID    string
	Texto string
}

// Agregar suma a la ficha id lo que trae a, sin repetir lo que ya tiene, y la guarda como borrador por el mismo camino
// que una ficha entera: misma validación y mismas claves desconocidas conservadas.
func Agregar(root, id string, a Agregado) (Module, []string) {
	m, ok := Find(root, id)
	if !ok {
		return Module{}, []string{noEncontrada(root, id) + " Una ficha nueva se guarda entera, con ficha_yaml."}
	}
	cambiados, problemas := cambiar(&m, a.Cambios)
	if len(problemas) > 0 {
		return Module{}, problemas
	}
	antes := m.cuenta()
	m.ObjetivoTecnologico.Decisiones = sumar(m.ObjetivoTecnologico.Decisiones, a.Decisiones)
	m.ObjetivoTecnologico.Invariantes = sumar(m.ObjetivoTecnologico.Invariantes, a.Invariantes)
	m.Pruebas.Comandos = sumar(m.Pruebas.Comandos, a.Comandos)
	m.Rutas = sumar(m.Rutas, a.Rutas)
	m.Fuentes = sumar(m.Fuentes, a.Fuentes)
	if m.cuenta() == antes && cambiados == 0 {
		return Module{}, []string{fmt.Sprintf("nada nuevo que agregar a la ficha '%s': todo lo enviado ya estaba o venía vacío", id)}
	}
	path, problemas := Save(root, m)
	if len(problemas) > 0 {
		return Module{}, problemas
	}
	m.Estado, m.File = EstadoBorrador, path
	return m, nil
}

// cambiar reemplaza en m cada decisión o invariante cuyo id empieza con el del cambio. Un id que no calza con nada, o
// con más de una, no cambia nada: la ficha no se guarda a medias.
func cambiar(m *Module, cambios []Cambio) (int, []string) {
	var problemas []string
	for _, c := range cambios {
		if strings.TrimSpace(c.Texto) == "" {
			problemas = append(problemas, fmt.Sprintf("«cambia %s» viene sin texto: para cambiar una decisión se manda su texto nuevo", c.ID))
			continue
		}
		lista, i, problema := ubicar(m, c.ID)
		if problema != "" {
			problemas = append(problemas, problema)
			continue
		}
		(*lista)[i] = strings.TrimSpace(c.Texto)
	}
	if len(problemas) > 0 {
		return 0, problemas
	}
	return len(cambios), nil
}

func ubicar(m *Module, id string) (*[]string, int, string) {
	id = strings.ToLower(strings.TrimSpace(id))
	if len(id) < 4 {
		return nil, 0, fmt.Sprintf("«cambia %s»: el id lleva al menos 4 letras (el que muestra qdd modules context entre corchetes)", id)
	}
	var lista *[]string
	indice, calces := 0, 0
	for _, l := range []*[]string{&m.ObjetivoTecnologico.Decisiones, &m.ObjetivoTecnologico.Invariantes} {
		for i, texto := range *l {
			if strings.HasPrefix(IDInvariante(texto), id) {
				lista, indice, calces = l, i, calces+1
			}
		}
	}
	if calces == 0 {
		return nil, 0, fmt.Sprintf("la ficha '%s' no tiene una decisión ni invariante con id %s: los ids salen entre corchetes en qdd modules context", m.ID, id)
	}
	if calces > 1 {
		return nil, 0, fmt.Sprintf("el id %s calza con más de una decisión o invariante de '%s': usa más letras (el id entero tiene 8)", id, m.ID)
	}
	return lista, indice, ""
}

func (m Module) cuenta() int {
	return len(m.ObjetivoTecnologico.Decisiones) + len(m.ObjetivoTecnologico.Invariantes) + len(m.Pruebas.Comandos) +
		len(m.Rutas) + len(m.Fuentes)
}

// sumar agrega a lista cada texto de nuevos que no esté vacío ni ya presente (comparando sin espacios en los bordes).
func sumar(lista, nuevos []string) []string {
	for _, n := range nuevos {
		n = strings.TrimSpace(n)
		if n == "" || contiene(lista, n) {
			continue
		}
		lista = append(lista, n)
	}
	return lista
}

func contiene(lista []string, texto string) bool {
	for _, l := range lista {
		if strings.TrimSpace(l) == texto {
			return true
		}
	}
	return false
}

// camposQueSeSuman son los campos de una línea «campo: texto» de LeerAgregado, además de «id».
var camposQueSeSuman = "decision, invariante, comando, ruta, fuente o «cambia <id>»"

// LeerAgregado lee líneas planas «id: X» y «decision|invariante|comando|ruta|fuente: texto»: sin YAML anidado, una IA
// no puede escribirlas mal de una forma que rechace todo (6 de 65 guardados enteros fallaron así en RFC 0030).
func LeerAgregado(texto string) (string, Agregado, []string) {
	var id string
	var a Agregado
	destinos := map[string]*[]string{"decision": &a.Decisiones, "invariante": &a.Invariantes, "comando": &a.Comandos,
		"ruta": &a.Rutas, "fuente": &a.Fuentes}
	var problemas []string
	for _, linea := range strings.Split(texto, "\n") {
		campo, valor, _ := strings.Cut(linea, ":")
		campo, valor = strings.TrimSpace(campo), strings.TrimSpace(valor)
		if campo == "" && valor == "" {
			continue
		}
		if campo == "id" {
			id = valor
			continue
		}
		if id8, ok := strings.CutPrefix(campo, "cambia"); ok && (id8 == "" || id8[0] == ' ') {
			id8 = strings.TrimSpace(id8)
			if id8 == "" {
				problemas = append(problemas, "«cambia» lleva el id de la decisión o invariante: «cambia a1b2: texto nuevo»")
				continue
			}
			a.Cambios = append(a.Cambios, Cambio{ID: id8, Texto: valor})
			continue
		}
		destino, ok := destinos[campo]
		if !ok {
			problemas = append(problemas, fmt.Sprintf("«%s» no se suma por partes: usa %s (para cambiar otra cosa, ficha_yaml entera)", campo, camposQueSeSuman))
			continue
		}
		*destino = append(*destino, valor)
	}
	if id == "" {
		problemas = append(problemas, "falta la línea «id: <ficha>»")
	}
	return id, a, problemas
}
