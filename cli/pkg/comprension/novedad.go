package comprension

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/qdd-framework/qdd/pkg/gitenv"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'

const carpetaFichas = ".qdd/project/modules"

var (
	reFeat  = regexp.MustCompile(`^feat(\([^)]*\))?!?:`)
	reHunk  = regexp.MustCompile(`^@@ -\S+ \+(\d+)(?:,(\d+))? @@`)
	reNuevo = regexp.MustCompile(`^\+\+\+ b/(.+)$`)
)

// Detectar compara head con su base como lo haría el PR (base...head): qué fichas agrega o cambia en su objetivo, si
// el título es un feat, qué se puede citar de las fichas de head y qué líneas agregó o cambió.
func Detectar(dir, base, head, titulo string) (Novedad, error) {
	n := Novedad{Feat: reFeat.MatchString(strings.TrimSpace(titulo)), Citables: map[string]bool{}, Decisiones: map[string]bool{}}
	desde, err := correrGit(dir, "merge-base", base, head)
	if err != nil {
		return Novedad{}, fmt.Errorf("no se pudo comparar %s con %s: %w", head, base, err)
	}
	desde = strings.TrimSpace(desde)
	if n.Fichas, err = fichasNuevas(dir, desde, head); err != nil {
		return Novedad{}, err
	}
	if err := anotarCitables(dir, head, n); err != nil {
		return Novedad{}, err
	}
	if n.Lineas, err = lineasCambiadas(dir, desde, head); err != nil {
		return Novedad{}, err
	}
	return n, nil
}

func fichasNuevas(dir, desde, head string) ([]string, error) {
	salida, err := correrGit(dir, "diff", "--name-status", "--no-renames", desde, head, "--", carpetaFichas)
	if err != nil {
		return nil, err
	}
	var fichas []string
	for _, linea := range strings.Split(strings.TrimSpace(salida), "\n") {
		estado, ruta, ok := strings.Cut(linea, "\t")
		if !ok || !strings.HasSuffix(ruta, ".yaml") || estado == "D" {
			continue
		}
		ahora, err := fichaEn(dir, head, ruta)
		if err != nil {
			return nil, err
		}
		if estado == "A" || cambioElObjetivo(dir, desde, ruta, ahora) {
			fichas = append(fichas, ahora.ID)
		}
	}
	sort.Strings(fichas)
	return fichas, nil
}

// cambioElObjetivo: el objetivo operativo o el tecnológico (decisiones e invariantes incluidas). Rutas, pruebas y
// fechas de revisión no son algo nuevo.
func cambioElObjetivo(dir, desde, ruta string, ahora modules.Module) bool {
	antes, err := fichaEn(dir, desde, ruta)
	if err != nil {
		return true
	}
	return !reflect.DeepEqual(antes.ObjetivoOperativo, ahora.ObjetivoOperativo) || !reflect.DeepEqual(antes.ObjetivoTecnologico, ahora.ObjetivoTecnologico)
}

func fichaEn(dir, ref, ruta string) (modules.Module, error) {
	datos, err := correrGit(dir, "show", ref+":"+ruta)
	if err != nil {
		return modules.Module{}, err
	}
	m, err := modules.Parse([]byte(datos))
	if err != nil {
		return modules.Module{}, fmt.Errorf("%s en %s: %w", ruta, ref, err)
	}
	if m.ID == "" {
		m.ID = strings.TrimSuffix(path.Base(ruta), ".yaml")
	}
	return m, nil
}

// anotarCitables: cada invariante y decisión de las fichas de head, como «ficha#id».
func anotarCitables(dir, head string, n Novedad) error {
	salida, err := correrGit(dir, "ls-tree", "-r", "--name-only", head, "--", carpetaFichas)
	if err != nil {
		return err
	}
	for _, ruta := range strings.Fields(salida) {
		if !strings.HasSuffix(ruta, ".yaml") {
			continue
		}
		m, err := fichaEn(dir, head, ruta)
		if err != nil {
			return err
		}
		for _, texto := range m.ObjetivoTecnologico.Invariantes {
			n.Citables[m.ID+"#"+modules.IDInvariante(texto)] = true
		}
		for _, texto := range m.ObjetivoTecnologico.Decisiones {
			n.Citables[m.ID+"#"+modules.IDInvariante(texto)] = true
			n.Decisiones[m.ID+"#"+modules.IDInvariante(texto)] = true
		}
	}
	return nil
}

func lineasCambiadas(dir, desde, head string) (map[string]map[int]bool, error) {
	salida, err := correrGit(dir, "diff", "--unified=0", "--no-color", "--no-renames", desde, head)
	if err != nil {
		return nil, err
	}
	lineas := map[string]map[int]bool{}
	ruta := ""
	sc := bufio.NewScanner(strings.NewReader(salida))
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		if m := reNuevo.FindStringSubmatch(sc.Text()); m != nil {
			ruta = m[1]
			continue
		}
		m := reHunk.FindStringSubmatch(sc.Text())
		if m == nil || ruta == "" {
			continue
		}
		anotarHunk(lineas, ruta, m[1], m[2])
	}
	return lineas, sc.Err()
}

func anotarHunk(lineas map[string]map[int]bool, ruta, inicio, largo string) {
	desde, _ := strconv.Atoi(inicio)
	cuantas := 1
	if largo != "" {
		cuantas, _ = strconv.Atoi(largo)
	}
	if lineas[ruta] == nil {
		lineas[ruta] = map[int]bool{}
	}
	for i := desde; i < desde+cuantas; i++ {
		lineas[ruta][i] = true
	}
}

func correrGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = gitenv.Limpio(os.Environ())
	out, err := cmd.Output()
	if err == nil {
		return string(out), nil
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(ee.Stderr)))
	}
	return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
}

// ClaveDelRepositorio es la misma para todos los worktrees de un repositorio: la IA prepara en un worktree y el panel
// busca desde el checkout principal. Fuera de git, la de la carpeta.
func ClaveDelRepositorio(dir string) string {
	comun, err := correrGit(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return ClaveProyecto(dir)
	}
	comun = filepath.Clean(strings.TrimSpace(comun))
	if filepath.Base(comun) == ".git" {
		return ClaveProyecto(filepath.Dir(comun))
	}
	return ClaveProyecto(comun)
}
