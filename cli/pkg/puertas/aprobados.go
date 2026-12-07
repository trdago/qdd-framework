package puertas

import (
	"os"
	"path/filepath"
	"strings"
)

// archivoAprobados vive en la carpeta común de git (la ven todos los worktrees, no se commitea): las huellas de lo que
// qdd audit aprobó en esta máquina. El merge por pedido la usa cuando GitHub no le dio máquina a un trabajo del CI
// (2026-12-07): las pruebas locales son las que evitan quedar a merced del CI.
const archivoAprobados = "qdd-audits-aprobados"

// maxAprobados: lo anotado se usa para merges de los últimos días, no hace falta más.
const maxAprobados = 500

// RegistrarAprobado anota la huella del árbol de dir como aprobada por qdd audit.
func RegistrarAprobado(dir string) error {
	huella, err := Huella(dir)
	if err != nil {
		return err
	}
	ruta, err := rutaAprobados(dir)
	if err != nil {
		return err
	}
	lineas := append(leerAprobados(ruta), huella)
	if len(lineas) > maxAprobados {
		lineas = lineas[len(lineas)-maxAprobados:]
	}
	return os.WriteFile(ruta, []byte(strings.Join(lineas, "\n")+"\n"), 0o600)
}

// AprobadoEnLocal dice si qdd audit aprobó en esta máquina el mismo contenido que commit (salvo FueraDeHuella).
// Ante cualquier duda (un commit que git no tiene, nada anotado), no.
func AprobadoEnLocal(dir, commit string) bool {
	if strings.TrimSpace(commit) == "" {
		return false
	}
	huella, err := huellaDeCommit(dir, commit)
	if err != nil {
		return false
	}
	ruta, err := rutaAprobados(dir)
	if err != nil {
		return false
	}
	for _, h := range leerAprobados(ruta) {
		if h == huella {
			return true
		}
	}
	return false
}

// huellaDeCommit es Huella para el árbol de un commit: en un índice aparte, sin lo que qdd escribe solo.
func huellaDeCommit(dir, commit string) (string, error) {
	comun, err := gitSalida(dir, nil, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(comun, "qdd-huella-*")
	if err != nil {
		return "", err
	}
	tmp.Close()
	os.Remove(tmp.Name())
	defer os.Remove(tmp.Name())
	env := []string{"GIT_INDEX_FILE=" + tmp.Name()}
	if _, err := gitSalida(dir, env, "read-tree", commit+"^{tree}"); err != nil {
		return "", err
	}
	if _, err := gitSalida(dir, env, append([]string{"rm", "-r", "--cached", "-q", "--ignore-unmatch", "--"}, FueraDeHuella...)...); err != nil {
		return "", err
	}
	return gitSalida(dir, env, "write-tree")
}

func rutaAprobados(dir string) (string, error) {
	comun, err := gitSalida(dir, nil, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	return filepath.Join(comun, archivoAprobados), nil
}

func leerAprobados(ruta string) []string {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil
	}
	return strings.Fields(string(datos))
}
