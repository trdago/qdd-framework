package consola

import (
	"testing"
)

// Rule: Prohibido usar 'else'

// contrato: estado (aprobaciones entendibles por sí solas, 2026-11-26)
func TestMotivoSoloCodigos_SeRechazaUnoQueNoDiceQueHace(t *testing.T) {
	soloCodigos := []string{
		"rc.69 (FND-202) #253 → tag → npm",
		"Mergear #367",
		"Publicar rc.136",
		"v2.11.0-rc.2 → npm",
		"FND-336 · MEJ-131 · a55d04ae",
	}
	for _, m := range soloCodigos {
		if MotivoSinPalabras(m) == "" {
			t.Errorf("%q se aceptó: no dice qué hace ni para qué", m)
		}
	}
	entendibles := []string{
		"Publicar arreglo: modificar un token ya no lo duplica (rc.69)",
		"Instalar 2.11.0-rc.2 y reiniciar qdd remoto",
		"Integrar el panel con preguntas antes del merge (#367)",
		"📮 Admitir MEJ-131: qdd bug genera pruebas sin gofmt",
	}
	for _, m := range entendibles {
		if falta := MotivoSinPalabras(m); falta != "" {
			t.Errorf("%q se rechazó: %s", m, falta)
		}
	}
}
