package consola

import "testing"

// Rule: Prohibido usar 'else'

// FND-346 (2026-12-04, al encolar el merge de un lote apilado): «qdd consola mergear-pr 371» con el motivo «Integrar
// #371, después de #370» quitó el pedido automático de #370 porque el motivo lo nombraba. El pedido nuevo heredó su
// número y --despues apuntó a sí mismo. Si el comando mergea otros PR, nombrar uno en el motivo es solo decir que lo
// espera (como FND-319 con el comando).
func TestPRs_ElMotivoQueNombraElPRQueEsperaNoLoTapa_FND346(t *testing.T) {
	root := proyectoConCola(t)
	abiertos := []PR{{Numero: 370, Titulo: "a"}}
	if err := OfrecerPRs(root, abiertos, enCola); err != nil {
		t.Fatal(err)
	}
	nuevo := mustPedir(t, root, "qdd consola mergear-pr 371", "🔀 Integrar #371, después de #370", "")
	prs := pedidosDePR(t, root)
	if p, ok := prs[370]; !ok || p.ID == nuevo.ID {
		t.Fatalf("el pedido de #370 sigue, con su número: %v, nuevo %s", prs, nuevo.ID)
	}
}
