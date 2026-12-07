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
}

// Agregar suma a la ficha id lo que trae a, sin repetir lo que ya tiene, y la guarda como borrador por el mismo camino
// que una ficha entera: misma validación y mismas claves desconocidas conservadas.
func Agregar(root, id string, a Agregado) (Module, []string) {
	m, ok := Find(root, id)
	if !ok {
		return Module{}, []string{noEncontrada(root, id) + " Una ficha nueva se guarda entera, con ficha_yaml."}
	}
	antes := m.cuenta()
	m.ObjetivoTecnologico.Decisiones = sumar(m.ObjetivoTecnologico.Decisiones, a.Decisiones)
	m.ObjetivoTecnologico.Invariantes = sumar(m.ObjetivoTecnologico.Invariantes, a.Invariantes)
	m.Pruebas.Comandos = sumar(m.Pruebas.Comandos, a.Comandos)
	m.Rutas = sumar(m.Rutas, a.Rutas)
	m.Fuentes = sumar(m.Fuentes, a.Fuentes)
	if m.cuenta() == antes {
		return Module{}, []string{fmt.Sprintf("nada nuevo que agregar a la ficha '%s': todo lo enviado ya estaba o venía vacío", id)}
	}
	path, problemas := Save(root, m)
	if len(problemas) > 0 {
		return Module{}, problemas
	}
	m.Estado, m.File = EstadoBorrador, path
	return m, nil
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
var camposQueSeSuman = "decision, invariante, comando, ruta o fuente"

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
