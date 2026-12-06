package estado

import (
	"fmt"
	"strings"
)

// Rule: Prohibido usar 'else'
// UnaTarea es «qdd estado ver <tarea>» (MEJ-107): solo esa tarea, una línea por etapa con su evidencia, lo que espera y
// de quién, o su falla. La referencia se entiende como en set (id, o el nombre de una única tarea abierta); si no
// existe, el error sugiere la más parecida.
func (e Estado) UnaTarea(ref string) (string, error) {
	id := e.idDeTarea(ref)
	if err := e.ValidarTarea(id); err != nil {
		return "", err
	}
	f := e.Frentes[e.buscar(id)]
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s (%s)\n", f.ID, f.Nombre, f.Estado)
	if f.Objetivo != "" {
		fmt.Fprintf(&b, "objetivo: %s\n", f.Objetivo)
	}
	if len(f.DependeDe) > 0 {
		fmt.Fprintf(&b, "depende de: %s\n", strings.Join(f.DependeDe, ", "))
	}
	for _, etapa := range e.EtapasDe(f) {
		b.WriteString(strings.TrimRight(etapa+" "+lineaDeCelda(f.Celdas[etapa]), " ") + "\n")
	}
	if f.MotivoCierre != "" {
		fmt.Fprintf(&b, "cerrada el %s: %s\n", f.CerradoEl, f.MotivoCierre)
	}
	return b.String(), nil
}

func lineaDeCelda(c Celda) string {
	estado := c.Estado
	if estado == "" {
		estado = "·"
	}
	if c.Falla != "" {
		return estado + " " + c.Falla
	}
	if c.Bloqueo != "" && c.DeQuien != "" {
		return fmt.Sprintf("%s %s (de %s)", estado, c.Bloqueo, c.DeQuien)
	}
	if c.Bloqueo != "" {
		return estado + " " + c.Bloqueo
	}
	return estado + " " + c.Evidencia
}
