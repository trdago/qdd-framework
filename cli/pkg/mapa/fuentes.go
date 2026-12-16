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
	return CalcularConOrigen(f, mods, modules.CitasDePruebas(root), origenEnGit(root)), true, nil
}

// Revisar trae los avisos del mapa del proyecto (Avisos); sin mapa no hay nada que revisar. Corre en qdd audit: no busca
// las pruebas ni el origen de cada promesa, que los avisos no usan.
func Revisar(root string) ([]Aviso, error) {
	f, hay, err := cargar(root)
	if err != nil || !hay {
		return nil, err
	}
	mods, _ := modules.Load(root)
	return Avisos(Calcular(f, mods, nil), mods, base(root)), nil
}

// origenEnGit busca el primer commit que trajo el texto a la ficha y el primer tag que lo contiene. Busca un trozo del
// texto sin comillas, porque el YAML las escapa.
func origenEnGit(root string) func(ficha, texto string) Origen {
	return func(ficha, texto string) Origen {
		archivo := filepath.ToSlash(filepath.Join(modules.Dir, ficha+".yaml"))
		primero := strings.Fields(primeraLinea(correrGit(root, "log", "--reverse", "--format=%as %H", "-S", trozo(texto), "--", archivo)))
		if len(primero) != 2 {
			return Origen{}
		}
		version := strings.TrimSpace(correrGit(root, "describe", "--contains", "--tags", primero[1]))
		version, _, _ = strings.Cut(version, "~")
		version, _, _ = strings.Cut(version, "^")
		return Origen{Fecha: primero[0], Version: version}
	}
}

func primeraLinea(texto string) string {
	linea, _, _ := strings.Cut(texto, "\n")
	return linea
}

// trozo es el tramo más largo del texto sin comillas, de hasta 80 caracteres.
func trozo(texto string) string {
	mejor := ""
	for _, tramo := range strings.FieldsFunc(strings.Join(strings.Fields(texto), " "), func(r rune) bool { return r == '\'' || r == '"' }) {
		if len([]rune(tramo)) > len([]rune(mejor)) {
			mejor = tramo
		}
	}
	r := []rune(mejor)
	return string(r[:min(len(r), 80)])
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

// Crear guarda un mapa con solo el nodo de inicio, si el proyecto no tiene uno; dice si lo creó.
func Crear(root string) (bool, error) {
	if _, err := os.Stat(Ruta(root)); !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	f := flujo.Flujo{Formato: flujo.Formato, ID: ID, Nombre: "Mapa de funcionalidades", Nodos: []flujo.Nodo{
		{ID: Inicio, Tipo: flujo.TipoResultado, Nombre: "Quien usa el producto"},
	}}
	return true, flujo.Guardar(root, f)
}

// Proponer da las promesas sin nodo del proyecto, por ficha (Candidatas).
func Proponer(root string, todas bool) ([]Grupo, error) {
	f, _, err := cargar(root)
	if err != nil {
		return nil, err
	}
	mods, _ := modules.Load(root)
	return Candidatas(Calcular(f, mods, nil), mods, todas), nil
}
