package audit

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// RunModuleHeartCheck valida las fichas de módulo (.qdd/project/modules).
//   - HEART-01-INVALID-RECORD: siempre; una ficha rota o incompleta engaña a
//     cualquier IA que la lea.
//   - HEART-04-INVARIANTE-SIN-PRUEBA: siempre, como recomendación; un invariante de una ficha aprobada que ninguna
//     prueba cita («contrato: <ficha>#<id>») es una promesa que nada demuestra.
//   - HEART-05-DEFINICION-SIN-FICHA y HEART-06-PRUEBA-ESPERA-OTRA-COSA: siempre, como recomendación, sobre el cambio
//     sin commitear (RFC 0030, repetición 5): una definición pública nueva que la ficha no nombra, y una prueba que ya
//     existía y ahora espera otra cosa.
//   - HEART-07-PROMESA-CAMBIADA: con la política promesas_aprobadas (encendida por defecto), una prueba que cita un
//     invariante de una ficha aprobada en HEAD y ahora espera otra cosa bloquea hasta la persona, por el mismo camino
//     que DATA-02 (contratos_datos.go); apagada, es HEART-06.
//   - DATA-01-SIN-PRUEBA y DATA-02-CONTRATO-CAMBIADO: siempre, y bloquean; DATA-03-CONTRATO-SIN-ANOTAR recomienda
//     (contratos_datos.go, RFC 0032).
//   - HEART-02-STALE-RECORD y HEART-03-ZONE-WITHOUT-RECORD: solo con la
//     política module_heart activa (adopción gradual por proyecto).
func RunModuleHeartCheck(cwd string, enforce bool) []Violation {
	mods, loadErrs := modules.Load(cwd)
	var violations []Violation
	citas := sync.OnceValue(func() map[string][]string { return modules.CitasDePruebas(cwd) })
	for _, err := range loadErrs {
		violations = append(violations, heartViolation("HEART-01-INVALID-RECORD", "", fmt.Sprintf("Ficha ilegible: %v", err)))
	}
	for _, m := range mods {
		rel := relPath(cwd, m.File)
		if problems := m.Validate(cwd); len(problems) > 0 {
			violations = append(violations, heartViolation("HEART-01-INVALID-RECORD", rel, "Ficha incompleta: "+strings.Join(problems, "; ")))
			continue
		}
		if !enforce {
			continue
		}
		if drift := modules.Drift(cwd, m); m.Estado == modules.EstadoAprobado && drift > 0 {
			violations = append(violations, heartViolation("HEART-02-STALE-RECORD", rel,
				fmt.Sprintf("El código del módulo '%s' cambió en %d commit(s) desde su última revisión, contando lo que falta commitear. Revisa la ficha y apruébala de nuevo (qdd modules approve %s).", m.ID, drift, m.ID)))
		}
	}
	violations = append(violations, invariantesSinPrueba(mods, citas())...)
	datos, frenados := contratosDeDatos(cwd, mods, citas(), time.Now())
	violations = append(violations, datos...)
	violations = append(violations, cambioSinFicha(cwd, mods, frenados)...)
	if !enforce {
		return violations
	}
	for _, zone := range modules.UncoveredZones(cwd, mods) {
		violations = append(violations, heartViolation("HEART-03-ZONE-WITHOUT-RECORD", zone,
			"Zona de código sin ficha de módulo: falta registrar su objetivo operativo y tecnológico."))
	}
	return violations
}

func heartViolation(rule, file, desc string) Violation {
	return Violation{Category: "MODULE-HEART", RuleID: rule, Description: desc, File: file}
}

func relPath(root, p string) string {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return p
	}
	return rel
}

// invariantesSinPrueba recomienda, una vez por proyecto, citar desde una prueba cada invariante de una ficha aprobada que
// nadie demuestra: con las fichas que más tienen primero. El detalle por invariante está en qdd modules context.
func invariantesSinPrueba(mods []modules.Module, citas map[string][]string) []Violation {
	type porFicha struct {
		id       string
		sin, son int
	}
	var fichas []porFicha
	total, sinPrueba := 0, 0
	for _, m := range mods {
		if m.Estado != modules.EstadoAprobado {
			continue
		}
		contrato := modules.Contrato(m, citas)
		sin := len(modules.SinPrueba(contrato))
		total += len(contrato)
		sinPrueba += sin
		if sin > 0 {
			fichas = append(fichas, porFicha{m.ID, sin, len(contrato)})
		}
	}
	if sinPrueba == 0 {
		return nil
	}
	sort.SliceStable(fichas, func(i, j int) bool { return fichas[i].sin > fichas[j].sin })
	detalle := make([]string, 0, maxFichasEnAviso)
	for _, f := range fichas[:min(len(fichas), maxFichasEnAviso)] {
		detalle = append(detalle, fmt.Sprintf("%s %d/%d", f.id, f.sin, f.son))
	}
	v := heartViolation("HEART-04-INVARIANTE-SIN-PRUEBA", modules.Dir, fmt.Sprintf(
		"%d de %d invariantes de las fichas aprobadas sin una prueba que los cite (%s): una prueba que demuestre uno lleva «contrato: <ficha>#<id>» en un comentario; qdd modules context muestra los ids.",
		sinPrueba, total, strings.Join(detalle, ", ")))
	v.Recomendacion = true
	return []Violation{v}
}

// maxFichasEnAviso es cuántas fichas nombra el aviso.
const maxFichasEnAviso = 5

// maxNombresEnAviso es cuántas definiciones nombra HEART-05 por ficha.
const maxNombresEnAviso = 4

// cambioSinFicha recomienda, antes del commit, anotar en la ficha lo nuevo que no nombra y revisar una prueba existente
// que ahora espera otra cosa: cambiar lo que una prueba esperaba es cambiar una promesa ya entregada.
func cambioSinFicha(cwd string, mods []modules.Module, frenados map[string]bool) []Violation {
	var out []Violation
	for _, m := range mods {
		nombres := modules.DefinicionesSinFicha(cwd, m)
		if len(nombres) == 0 {
			continue
		}
		v := heartViolation("HEART-05-DEFINICION-SIN-FICHA", relPath(cwd, m.File), fmt.Sprintf(
			"El cambio agrega %s en '%s' y su ficha no lo nombra: si es parte de lo que el módulo promete (formato, columnas, comando), súmalo con qdd_module_save agregar «id: %s» y «decision: …»; la próxima sesión lo cuida.",
			strings.Join(nombres[:min(len(nombres), maxNombresEnAviso)], ", "), m.ID, m.ID))
		v.Recomendacion = true
		out = append(out, v)
	}
	for _, c := range modules.PruebasCambiadas(cwd) {
		if frenados[c.Archivo] {
			continue
		}
		v := heartViolation("HEART-06-PRUEBA-ESPERA-OTRA-COSA", c.Archivo, fmt.Sprintf(
			"Esta prueba ya existía y ahora espera otra cosa (%d línea(s) cambiada(s); antes: «%s»): cambia una promesa ya entregada. Si el pedido no lo pide, deja la prueba como estaba y haz que el código la cumpla; si es a propósito, anótalo como decisión de la ficha y díselo a la persona.",
			c.Lineas, recortarAviso(c.Antes)))
		v.Recomendacion = true
		out = append(out, v)
	}
	return out
}

func recortarAviso(s string) string {
	r := []rune(s)
	if len(r) <= 100 {
		return s
	}
	return string(r[:99]) + "…"
}
