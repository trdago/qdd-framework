package modules

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0032, DATA-02: un contrato de datos ya entregado no lo cambia la IA sola. Cambia si cambia su forma o su clave en
// la ficha, o si una prueba que lo cita pierde o cambia líneas (solo esa prueba: otra del mismo archivo no cuenta).

func proyectoConContratoCSV(t *testing.T) (string, ContratoDeDatos) {
	t.Helper()
	root, m := proyectoConFichaCobros(t)
	c := contratoCSV()
	m.ObjetivoTecnologico.Contratos = []ContratoDeDatos{c}
	if _, problemas := Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	put(t, root, "tests/test_csv.py", "def test_totales():\n    assert totales() == {'total': 1}\n\n\n# "+CitaInvariante("cobros", c.IDForma())+"\ndef test_exportar_csv():\n    filas = leer()\n    assert filas[0] == ['id', 'total']\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "contrato")
	return root, c
}

func modulosDe(t *testing.T, root string) []Module {
	t.Helper()
	mods, errs := Load(root)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return mods
}

// contrato: fichas#1f7109dc
func TestCambiosDeContrato_UnaPruebaQueCitaElContratoYCambia(t *testing.T) {
	root, _ := proyectoConContratoCSV(t)
	put(t, root, "tests/test_csv.py", "def test_totales():\n    assert totales() == {'total': 1, 'moneda': 'CLP'}\n\n\n# x\ndef test_exportar_csv():\n    filas = leer()\n    assert filas[0] == ['id', 'total', 'moneda']\n")
	got := CambiosDeContrato(root, modulosDe(t, root))
	if len(got) != 1 || got[0].Archivo != "tests/test_csv.py" || got[0].Superficie != "exportar_csv" {
		t.Fatalf("solo la prueba que cita el contrato (la de totales no): %+v", got)
	}
	if !strings.Contains(strings.Join(got[0].Antes, "\n"), "['id', 'total']") || !strings.Contains(strings.Join(got[0].Ahora, "\n"), "'moneda']") {
		t.Fatalf("muestra el antes y el ahora de la aserción: %+v", got[0])
	}
	if len(got[0].Huella) != 12 {
		t.Fatalf("huella = %q", got[0].Huella)
	}
}

func TestCambiosDeContrato_AgregarUnaPruebaNoEsCambiarElContrato(t *testing.T) {
	root, _ := proyectoConContratoCSV(t)
	put(t, root, "tests/test_csv.py", "def test_totales():\n    assert totales() == {'total': 1}\n\n\n# x\ndef test_exportar_csv():\n    filas = leer()\n    assert filas[0] == ['id', 'total']\n    assert len(filas) == 2\n")
	if got := CambiosDeContrato(root, modulosDe(t, root)); len(got) > 0 {
		t.Fatalf("sumar una aserción no cambia lo prometido: %+v", got)
	}
}

func TestCambiosDeContrato_LaFormaOLaClaveCambiaEnLaFicha(t *testing.T) {
	root, c := proyectoConContratoCSV(t)
	m, _ := Find(root, "cobros")
	nuevo := c
	nuevo.Forma = "CSV con columnas id, total, moneda"
	m.ObjetivoTecnologico.Contratos = []ContratoDeDatos{nuevo, {Superficie: "importar", Forma: "json", Clave: "id"}}
	if _, problemas := Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	got := CambiosDeContrato(root, modulosDe(t, root))
	if len(got) != 1 || got[0].Superficie != "exportar_csv" || !strings.HasSuffix(got[0].Archivo, "cobros.yaml") {
		t.Fatalf("cambiar la forma es cambiar el contrato; sumar uno nuevo no: %+v", got)
	}
	if got[0].Antes[0] != "forma: "+c.Forma || got[0].Ahora[0] != "forma: "+nuevo.Forma {
		t.Fatalf("antes y ahora de la forma: %+v", got[0])
	}
}

func TestCambiosDeContrato_LaHuellaEsDelCambioExacto(t *testing.T) {
	a := CambioDeContrato{Archivo: "t.py", Antes: []string{"x"}, Ahora: []string{"y"}}
	b := CambioDeContrato{Archivo: "t.py", Antes: []string{"x"}, Ahora: []string{"z"}}
	if huellaDeCambio(a) == huellaDeCambio(b) || huellaDeCambio(a) != huellaDeCambio(a) {
		t.Fatal("otro cambio vuelve a preguntar; el mismo, no")
	}
}
