package consola

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Rule: Prohibido usar 'else'
// Linux: la tabla de procesos sale de /proc. Solo se leen los del usuario (el environ de otro no se puede leer, y
// entonces no lleva la marca).

// marcaSubsesion es la variable con que Claude Code marca una subsesión.
const marcaSubsesion = "CLAUDE_CODE_CHILD_SESSION=1"

// TablaProcesos lee la tabla de procesos; false si no se puede en este sistema.
func TablaProcesos() (map[int]Proceso, bool) {
	return tablaProcesos("/proc")
}

func tablaProcesos(raiz string) (map[int]Proceso, bool) {
	entradas, err := os.ReadDir(raiz)
	if err != nil {
		return nil, false
	}
	tabla := map[int]Proceso{}
	for _, e := range entradas {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		if p, ok := leerProceso(filepath.Join(raiz, e.Name()), pid); ok {
			tabla[pid] = p
		}
	}
	return tabla, true
}

func leerProceso(dir string, pid int) (Proceso, bool) {
	status, err := os.ReadFile(filepath.Join(dir, "status"))
	if err != nil {
		return Proceso{}, false
	}
	p := Proceso{PID: pid}
	for _, l := range strings.Split(string(status), "\n") {
		if nombre, ok := strings.CutPrefix(l, "Name:"); ok {
			p.Nombre = strings.TrimSpace(nombre)
		}
		if padre, ok := strings.CutPrefix(l, "PPid:"); ok {
			p.Padre, _ = strconv.Atoi(strings.TrimSpace(padre))
		}
	}
	p.Carpeta, _ = os.Readlink(filepath.Join(dir, "cwd"))
	environ, _ := os.ReadFile(filepath.Join(dir, "environ"))
	p.Hija = bytes.Contains(append(append([]byte{0}, environ...), 0), []byte("\x00"+marcaSubsesion+"\x00"))
	return p, true
}
