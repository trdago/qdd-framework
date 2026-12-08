package cmd

import (
	"fmt"
	"strings"

	"github.com/qdd-framework/qdd/pkg/audit"
)

// Rule: Prohibido usar 'else'

// maxIdsEnPanel son los ids que caben en una línea del panel angosto sin cortarse.
const maxIdsEnPanel = 3

// resumenParaPanel son las 4 líneas que muestra «Auditar» en el panel (las últimas de la salida): el veredicto primero,
// qué bloquea, las recomendaciones con sus ids y lo no evaluado en una línea. Siempre 4, para que ninguna línea de
// arriba se cuele en la vista.
func resumenParaPanel(r audit.Resultado) []string {
	bloqueantes := audit.Bloqueantes(r.Violaciones)
	recomendaciones := audit.Recomendaciones(r.Violaciones)
	out := []string{"✓ Auditoría aprobada · " + puntaje(r), "nada bloquea el gate"}
	if len(bloqueantes) > 0 {
		out = []string{fmt.Sprintf("✗ No pasa: %s · %s", plural(len(bloqueantes), "bloquea", "bloquean"), puntaje(r)), "bloquean: " + idsCortos(bloqueantes, false)}
	}
	out = append(out, "sin recomendaciones")
	if len(recomendaciones) > 0 {
		out[2] = fmt.Sprintf("%s: %s", plural(len(recomendaciones), "recomendación", "recomendaciones"), idsCortos(recomendaciones, true))
	}
	return append(out, lineaDeCobertura(r.Cobertura))
}

func plural(n int, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}
	return fmt.Sprintf("%d %s", n, varios)
}

func puntaje(r audit.Resultado) string {
	return fmt.Sprintf("%d/100", audit.Score(r.Violaciones))
}

func lineaDeCobertura(c audit.Cobertura) string {
	sin := c.Aplicables - c.Evaluados
	apagados := ""
	if c.Desactivados > 0 {
		apagados = fmt.Sprintf(", %d apagados", c.Desactivados)
	}
	if sin <= 0 {
		return fmt.Sprintf("los %d principios evaluados%s", c.Aplicables, apagados)
	}
	return fmt.Sprintf("%d de %d principios sin evaluar del todo%s · detalle: qdd audit", sin, c.Aplicables, apagados)
}

// idsCortos son los ids de regla sin su descripción (HEART-04-INVARIANTE-SIN-PRUEBA → HEART-04), en orden de
// aparición, los primeros maxIdsEnPanel y «y N más»; con contar, «×N» si se repite.
func idsCortos(vs []audit.Violation, contar bool) string {
	var orden []string
	veces := map[string]int{}
	for _, v := range vs {
		id := idCorto(v.RuleID)
		if veces[id] == 0 {
			orden = append(orden, id)
		}
		veces[id]++
	}
	var partes []string
	for _, id := range orden[:min(len(orden), maxIdsEnPanel)] {
		if contar && veces[id] > 1 {
			id = fmt.Sprintf("%s ×%d", id, veces[id])
		}
		partes = append(partes, id)
	}
	texto := strings.Join(partes, ", ")
	if len(orden) > maxIdsEnPanel {
		texto += fmt.Sprintf(" y %d más", len(orden)-maxIdsEnPanel)
	}
	return texto
}

func idCorto(regla string) string {
	partes := strings.SplitN(regla, "-", 3)
	if len(partes) < 2 {
		return regla
	}
	return partes[0] + "-" + partes[1]
}
