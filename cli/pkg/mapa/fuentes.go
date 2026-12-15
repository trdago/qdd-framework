package mapa

// Rule: Prohibido usar 'else'

// fuentes.go es el adaptador del mapa: lee el flujo y las fichas del disco y pregunta a git qué promesas había cuando se
// creó el mapa. El cálculo (mapa.go) no toca ni el disco ni git.

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/qdd-framework/qdd/pkg/flujo"
	"github.com/qdd-framework/qdd/pkg/gitenv"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// Ruta es el archivo del mapa en un proyecto.
func Ruta(root string) string {
	return filepath.Join(root, flujo.Carpeta, ID+".yaml")
}

// Nodos lee el mapa y lo calcula con las fichas y las pruebas del proyecto; hay dice si el proyecto tiene mapa.
func Nodos(root string) ([]Nodo, bool, error) {
	f, hay, err := cargar(root)
	if err != nil || !hay {
		return nil, hay, err
	}
	mods, _ := modules.Load(root)
	return Calcular(f, mods, modules.CitasDePruebas(root)), true, nil
}

// Revisar trae los avisos del mapa del proyecto (Avisos); sin mapa no hay nada que revisar.
func Revisar(root string) ([]Aviso, error) {
	nodos, hay, err := Nodos(root)
	if err != nil || !hay {
		return nil, err
	}
	mods, _ := modules.Load(root)
	return Avisos(nodos, mods, base(root)), nil
}

func cargar(root string) (flujo.Flujo, bool, error) {
	if _, err := os.Stat(Ruta(root)); errors.Is(err, os.ErrNotExist) {
		return flujo.Flujo{}, false, nil
	}
	f, err := flujo.Cargar(root, ID)
	return f, true, err
}

// base son las promesas que había en el commit que agregó el mapa; nil si el mapa no está en git.
func base(root string) map[string]bool {
	commit := strings.TrimSpace(ultimaLinea(correrGit(root, "log", "--diff-filter=A", "--format=%H", "--", filepath.ToSlash(filepath.Join(flujo.Carpeta, ID+".yaml")))))
	if commit == "" {
		return nil
	}
	out := map[string]bool{}
	for _, archivo := range strings.Fields(correrGit(root, "ls-tree", "-r", "--name-only", commit, "--", ".qdd/project/modules/")) {
		m, err := modules.Parse([]byte(correrGit(root, "show", commit+":"+archivo)))
		if err != nil {
			continue
		}
		for _, texto := range m.ObjetivoTecnologico.Invariantes {
			out[m.ID+"#"+modules.IDInvariante(texto)] = true
		}
	}
	return out
}

func correrGit(root string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = root, gitenv.Limpio(os.Environ())
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func ultimaLinea(texto string) string {
	lineas := strings.Split(strings.TrimSpace(texto), "\n")
	return lineas[len(lineas)-1]
}
