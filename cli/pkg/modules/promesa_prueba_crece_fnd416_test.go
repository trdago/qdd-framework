package modules

import "testing"

// FND-416 (2027-01-01, reportado desde otra instalación en MEJ-157): agregar un dato a una prueba que crece se leía
// como cambio de promesa. Una lista de varias líneas cuyo último elemento no lleva coma la gana al sumar otro: esa
// línea sale y vuelve con la coma, y el trozo parecía quitar lo que la prueba esperaba.

const listaDeMarcas = "MARCAS = [\n    '🧪 [SONDA]',\n    '🧪 [PRUEBA]'\n]\n"

func proyectoConPromesaYLista(t *testing.T) string {
	t.Helper()
	root := proyectoConPromesaSonda(t, true)
	put(t, root, "tests/test_marcas.py", "# "+CitaInvariante("cobros", IDInvariante(promesaSonda))+"\n"+listaDeMarcas)
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "lista de marcas")
	return root
}

func TestCambiosDeContrato_SumarUnDatoAlFinalDeUnaListaNoCambiaLaPromesa_FND416(t *testing.T) {
	root := proyectoConPromesaYLista(t)
	put(t, root, "tests/test_marcas.py", "# "+CitaInvariante("cobros", IDInvariante(promesaSonda))+"\nMARCAS = [\n    '🧪 [SONDA]',\n    '🧪 [PRUEBA]',\n    '🧪 [ENSAYO]'\n]\n")

	if got := CambiosDeContrato(root, modulosDe(t, root)); len(got) > 0 {
		t.Fatalf("la línea que solo gana su coma final sigue esperando lo mismo: %+v", got)
	}
}

// Quitar la coma final al sacar el último dato sí quita algo: la línea que salió.
func TestCambiosDeContrato_SacarUnDatoDeLaListaSigueSiendoCambio_FND416(t *testing.T) {
	root := proyectoConPromesaYLista(t)
	put(t, root, "tests/test_marcas.py", "# "+CitaInvariante("cobros", IDInvariante(promesaSonda))+"\nMARCAS = [\n    '🧪 [SONDA]'\n]\n")

	if got := CambiosDeContrato(root, modulosDe(t, root)); len(got) != 1 {
		t.Fatalf("sacar un dato que la prueba esperaba cambia la promesa: %+v", got)
	}
}

// Cambiar el dato y además ponerle coma sigue siendo un cambio.
func TestCambiosDeContrato_CambiarUnDatoAlSumarOtroSigueSiendoCambio_FND416(t *testing.T) {
	root := proyectoConPromesaYLista(t)
	put(t, root, "tests/test_marcas.py", "# "+CitaInvariante("cobros", IDInvariante(promesaSonda))+"\nMARCAS = [\n    '🧪 [SONDA]',\n    '[PRUEBA]',\n    '🧪 [ENSAYO]'\n]\n")

	if got := CambiosDeContrato(root, modulosDe(t, root)); len(got) != 1 {
		t.Fatalf("un dato que cambió no es la misma línea con coma: %+v", got)
	}
}
