package audit

import (
	"fmt"
	"strings"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// RFC 0034 (la persona, 2026-12-12, eligió «Por ficha, frena sin medir»). Mira el cambio sin commitear, al final:
//   - MEJ-01-SIN-DECLARAR: código cambiado dentro de una ficha que en HEAD estaba aprobada, sin finding, sin una promesa
//     nueva y sin un registro de mejora nuevo. La ficha tiene que decir si fue funcionalidad nueva o una mejora.
//   - MEJ-02-MEJORA-SIN-MEDIR: un registro de mejora nuevo con un campo vacío o sin números en antes y despues.
// Con la política mejora_medida encendida (lo está aunque policies.yaml no la nombre) frenan; con false, recomiendan.

// RunMejoraMedida revisa, ficha por ficha, que el cambio diga qué fue y que una mejora venga medida.
func RunMejoraMedida(cwd string, exigir bool) []Violation {
	mods, _ := modules.Load(cwd)
	var out []Violation
	for _, m := range mods {
		d := modules.DeclaracionDelCambio(cwd, m)
		for _, x := range d.MejorasNuevas {
			if p := modules.ProblemasDeMejora(x); len(p) > 0 {
				out = append(out, violacionDeMejora(cwd, "MEJ-02-MEJORA-SIN-MEDIR", m, fmt.Sprintf(
					"La mejora «%s» de la ficha %s no está medida: %s. Mide con el mismo comando sobre el commit anterior (antes) y sobre el cambio (despues), y anota que la calidad se mantuvo.",
					x.Que, m.ID, strings.Join(p, "; ")), exigir))
			}
		}
		if d.Declarado() {
			continue
		}
		out = append(out, violacionDeMejora(cwd, "MEJ-01-SIN-DECLARAR", m, fmt.Sprintf(
			"Cambiaste código de la ficha %s (%s) y la ficha no dice qué fue. Si es funcionalidad nueva, súmale su promesa como invariante. Si es una mejora, mídela y regístrala en mejoras con fecha, que, metrica, antes, despues (números, con el mismo comando), como, calidad (que pasan las mismas pruebas, sin regresiones) y significa (qué gana quien usa el módulo). Si es un arreglo, va con su finding en .qdd/project/findings.",
			m.ID, strings.Join(primeros(d.Codigo, 4), ", ")), exigir))
	}
	return out
}

func violacionDeMejora(cwd, regla string, m modules.Module, desc string, exigir bool) Violation {
	return Violation{Category: "MODULE-HEART", RuleID: regla, File: relPath(cwd, m.File), Description: desc, Recomendacion: !exigir}
}

func primeros(xs []string, n int) []string {
	if len(xs) <= n {
		return xs
	}
	return append(append([]string{}, xs[:n]...), fmt.Sprintf("y %d más", len(xs)-n))
}
