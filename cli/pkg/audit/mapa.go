package audit

// Rule: Prohibido usar 'else'

import (
	"path/filepath"

	"github.com/qdd-framework/qdd/pkg/flujo"
	"github.com/qdd-framework/qdd/pkg/mapa"
)

// RunMapaCheck trae los avisos del mapa de funcionalidades (RFC 0035): MAP-01, una promesa aprobada que llegó después
// del mapa y ningún nodo cita, y MAP-02, un nodo que cita una promesa que ya no existe. En la fase 1 no bloquean.
func RunMapaCheck(cwd string, activa bool) []Violation {
	if !activa {
		return nil
	}
	avisos, err := mapa.Revisar(cwd)
	archivo := filepath.ToSlash(filepath.Join(flujo.Carpeta, mapa.ID+".yaml"))
	if err != nil {
		return []Violation{{Category: "MAPA", RuleID: mapa.ReglaDesfasado, File: archivo, Recomendacion: true,
			Description: "El mapa de funcionalidades no se puede leer: " + err.Error()}}
	}
	out := make([]Violation, 0, len(avisos))
	for _, a := range avisos {
		out = append(out, Violation{Category: "MAPA", RuleID: a.Regla, Description: a.Mensaje, File: archivo, Recomendacion: true})
	}
	return out
}
