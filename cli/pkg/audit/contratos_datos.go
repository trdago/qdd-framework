package audit

import (
	"fmt"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/contratos"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// Contratos de datos (RFC 0032; la persona, 2026-12-07). DATA-01 y DATA-02 bloquean siempre; DATA-03, con la política contratos_de_datos (encendida por defecto). Las tres
// miran solo el cambio sin commitear:
//   - DATA-01-SIN-PRUEBA: una superficie que el cambio hace escribir o leer datos necesita una prueba que la ejercite.
//     Con prueba, lo que falta de su contrato en la ficha es DATA-03-CONTRATO-SIN-ANOTAR, una recomendación.
//   - DATA-02-CONTRATO-CAMBIADO: un cambio a un contrato ya entregado (su forma o su clave, o una prueba que lo cita)
//     espera a que la persona lo apruebe en el panel; con su sí, ese cambio exacto pasa.

func contratosDeDatos(cwd string, mods []modules.Module, citas map[string][]string, ahora time.Time) ([]Violation, map[string]bool) {
	var out []Violation
	for _, m := range mods {
		for _, b := range modules.BordesSinContrato(cwd, m, citas) {
			out = append(out, violacionDeBorde(m.ID, b))
		}
	}
	cambios := sinPromesasSiSeApagan(cwd, modules.CambiosDeContrato(cwd, mods))
	frenados := map[string]bool{}
	home, err := blueprints.Home()
	if err != nil {
		return append(out, Violation{Category: "DATOS", RuleID: "DATA-02-CONTRATO-CAMBIADO", Description: "No se pudo leer la carpeta central de QDD para ver qué aprobó la persona: " + err.Error()}), frenados
	}
	regs, err := contratos.Sincronizar(home, comprension.ClaveDelRepositorio(cwd), cwd, cambios, ahora)
	if err != nil {
		return append(out, Violation{Category: "DATOS", RuleID: "DATA-02-CONTRATO-CAMBIADO", Description: "No se pudo anotar el cambio de contrato para la persona: " + err.Error()}), frenados
	}
	for _, r := range regs {
		if r.Estado == contratos.Aprobado {
			continue
		}
		frenados[r.Archivo] = true
		out = append(out, violacionDeCambio(r))
	}
	return out, frenados
}

// sinPromesasSiSeApagan: con promesas_aprobadas: false, la prueba de una promesa vuelve a ser solo el aviso HEART-06.
func sinPromesasSiSeApagan(cwd string, cambios []modules.CambioDeContrato) []modules.CambioDeContrato {
	if LoadPolicies(cwd).PromesasAprobadasEnabled() {
		return cambios
	}
	out := cambios[:0:0]
	for _, c := range cambios {
		if c.Tipo != modules.TipoPromesa {
			out = append(out, c)
		}
	}
	return out
}

// violacionDeCambio: un cambio a un contrato de datos es DATA-02; a la prueba de una promesa aprobada, HEART-07.
// Las dos bloquean hasta la persona.
func violacionDeCambio(r contratos.Registro) Violation {
	if r.Tipo == modules.TipoPromesa {
		return Violation{Category: "MODULE-HEART", RuleID: "HEART-07-PROMESA-CAMBIADA", File: r.Archivo, Description: descripcionDePromesa(r)}
	}
	return Violation{Category: "DATOS", RuleID: "DATA-02-CONTRATO-CAMBIADO", File: r.Archivo, Description: descripcionDeCambio(r)}
}

func descripcionDePromesa(r contratos.Registro) string {
	cambio := fmt.Sprintf("antes esperaba «%s», ahora «%s»", recortarAviso(strings.TrimSpace(strings.Join(r.Antes, " "))), recortarAviso(strings.TrimSpace(strings.Join(r.Ahora, " "))))
	if r.Estado == contratos.Rechazado {
		return fmt.Sprintf("La persona rechazó cambiar la promesa «%s» de la ficha %s (%s): deja la prueba como estaba y haz que el código la cumpla.", r.Superficie, r.Ficha, cambio)
	}
	return fmt.Sprintf("Esta prueba demuestra la promesa «%s» de la ficha %s, que la persona aprobó, y ahora espera otra cosa (%s). Si el pedido no lo pide, deja la prueba como estaba y haz que el código la cumpla. Si es a propósito, lo aprueba la persona en el panel («▶ Para ti»): díselo en una línea y espera su respuesta.", r.Superficie, r.Ficha, cambio)
}

func descripcionDeCambio(r contratos.Registro) string {
	cambio := fmt.Sprintf("antes «%s», ahora «%s»", recortarAviso(strings.TrimSpace(strings.Join(r.Antes, " "))), recortarAviso(strings.TrimSpace(strings.Join(r.Ahora, " "))))
	if r.Estado == contratos.Rechazado {
		return fmt.Sprintf("La persona rechazó este cambio al contrato de datos «%s» (ficha %s; %s): deja la prueba y el contrato como estaban y haz que el código los cumpla.", r.Superficie, r.Ficha, cambio)
	}
	return fmt.Sprintf("Cambia el contrato de datos «%s» (ficha %s; %s), que ya estaba entregado. Lo aprueba la persona en el panel («▶ Para ti»): díselo en una línea y espera su respuesta. Si el pedido no lo pide, deja la prueba como estaba y haz que el código la cumpla.", r.Superficie, r.Ficha, cambio)
}

// violacionDeBorde: sin una prueba que ejercite la superficie bloquea (DATA-01); con prueba, lo que falta del contrato
// en la ficha se recomienda (DATA-03). La persona, 2026-12-08: «las pruebas son prioridad, el resto complementario».
func violacionDeBorde(ficha string, b modules.BordeSinContrato) Violation {
	if b.SinPrueba {
		return Violation{Category: "DATOS", RuleID: "DATA-01-SIN-PRUEBA", File: b.Archivo, Description: fmt.Sprintf(
			"«%s» (%s) toca datos (%s) y ninguna prueba la ejercita. Escribe una que verifique su forma (los campos o columnas, en orden y con su tipo) y su clave (lo que hace único a cada dato: que no se duplique). Después %s",
			b.Superficie, ficha, b.Borde, comoAnotarContrato(ficha, b))}
	}
	return Violation{Category: "DATOS", RuleID: "DATA-03-CONTRATO-SIN-ANOTAR", Recomendacion: true, File: b.Archivo, Description: fmt.Sprintf(
		"«%s» (%s) toca datos (%s) y tiene prueba, pero le falta %s. %s",
		b.Superficie, ficha, b.Borde, b.Falta, comoAnotarContrato(ficha, b))}
}

// comoAnotarContrato dice dónde va el contrato, con qué campos y cómo citarlo, con o sin MCP (FND-382: sin esto, la
// IA leyó el binario de qdd para deducir el formato).
func comoAnotarContrato(ficha string, b modules.BordeSinContrato) string {
	return fmt.Sprintf("Anota el contrato en la ficha %s, bajo objetivo_tecnologico.contratos (con qdd_module_save o editando su archivo en %s): «- {superficie: %s, forma: <campos o columnas en orden, con su tipo>, clave: <lo que hace único a cada dato>}». Luego «qdd modules context %s» muestra sus ids, y la prueba los cita en un comentario «contrato: %s#<id>», uno para la forma y otro para la clave. Así un cambio futuro a su forma o su clave lo aprueba la persona.",
		ficha, modules.Dir, b.Superficie, b.Archivo, ficha)
}

// exigirContratos: con la política contratos_de_datos encendida (lo es por defecto), DATA-03 bloquea como cualquier
// regla de calidad. Devuelve una copia; la lista original no cambia.
func exigirContratos(vs []Violation, exigir bool) []Violation {
	out := append([]Violation(nil), vs...)
	for i := range out {
		if exigir && out[i].RuleID == "DATA-03-CONTRATO-SIN-ANOTAR" {
			out[i].Recomendacion = false
		}
	}
	return out
}
