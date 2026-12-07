package modules

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0030, repetición 5 (2026-12-07): la sesión 5 agregó exportar_csv sin anotarlo en la ficha y el audit la aprobó;
// la 10 agregó una columna al CSV y cambió lo que esperaba su prueba. Nada de eso se veía antes del commit: HEART-02 solo
// cuenta commits. Estas dos lecturas miran el cambio sin commitear contra HEAD, sin depender del lenguaje.

func proyectoConFichaCobros(t *testing.T) (string, Module) {
	t.Helper()
	root := gitRepo(t)
	put(t, root, "cobros/tienda.py", "class Tienda:\n    def crear_cliente(self, nombre):\n        return nombre\n")
	put(t, root, "tests/test_tienda.py", "def test_crear():\n    assert Tienda().crear_cliente('a') == 'a'\n    assert COLUMNAS == ['id', 'total']\n")
	m := Module{ID: "cobros", Nombre: "Cobros", Rutas: []string{"cobros/"},
		ObjetivoOperativo:   ObjetivoOperativo{Problema: "facturar", CriterioDeExito: "cuadra"},
		ObjetivoTecnologico: ObjetivoTecnologico{Arquitectura: "Python", Decisiones: []string{"crear_cliente valida el nombre"}},
		Pruebas:             Pruebas{Comandos: []string{"pytest"}}}
	if _, problemas := Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "base")
	g, _ := Find(root, "cobros")
	return root, g
}

func TestDefinicionesSinFicha_UnaFuncionNuevaQueLaFichaNoNombra(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/tienda.py", "class Tienda:\n    def crear_cliente(self, nombre):\n        return nombre\n\n    def exportar_csv(self, ruta):\n        pass\n\n    def _fila(self):\n        pass\n")
	put(t, root, "cobros/cli.py", "def main():\n    pass\n")
	got := strings.Join(DefinicionesSinFicha(root, m), ",")
	if got != "main,exportar_csv" {
		t.Fatalf("nombra las definiciones públicas nuevas que la ficha no menciona, sin las privadas, por archivo en orden: %q", got)
	}
}

func TestDefinicionesSinFicha_CallaSiLaFichaCambioOLaNombraOEsSoloUnArreglo(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/tienda.py", "class Tienda:\n    def crear_cliente(self, nombre):\n        return nombre.strip()\n")
	if got := DefinicionesSinFicha(root, m); len(got) > 0 {
		t.Fatalf("un arreglo sin definiciones nuevas no pide nada: %v", got)
	}
	put(t, root, "cobros/tienda.py", "class Tienda:\n    def crear_cliente(self, nombre):\n        return nombre\n\n    def exportar_csv(self, ruta):\n        pass\n")
	if _, problemas := Agregar(root, "cobros", Agregado{Decisiones: []string{"exporta a CSV"}}); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	g, _ := Find(root, "cobros")
	if got := DefinicionesSinFicha(root, g); len(got) > 0 {
		t.Fatalf("si la ficha cambió en el mismo cambio, la IA ya la revisó: %v", got)
	}
}

func TestDefinicionesSinFicha_GoSoloLasExportadas(t *testing.T) {
	root := gitRepo(t)
	put(t, root, "pkg/crm/crm.go", "package crm\n")
	m := Module{ID: "crm", Nombre: "CRM", Rutas: []string{"pkg/crm"},
		ObjetivoOperativo:   ObjetivoOperativo{Problema: "embudo", CriterioDeExito: "nada vencido"},
		ObjetivoTecnologico: ObjetivoTecnologico{Arquitectura: "Go", Decisiones: []string{"usa PostgreSQL"}},
		Pruebas:             Pruebas{Comandos: []string{"go test ./pkg/crm/..."}}}
	if _, problemas := Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "base")
	put(t, root, "pkg/crm/crm.go", "package crm\n\nfunc Exportar() {}\n\nfunc ayuda() {}\n\nfunc (c *Cliente) Cerrar() {}\n")
	g, _ := Find(root, "crm")
	if got := strings.Join(DefinicionesSinFicha(root, g), ","); got != "Exportar,Cerrar" {
		t.Fatalf("en Go, solo las exportadas: %q", got)
	}
}

func TestAsercionesCambiadas_UnaPruebaExistenteQueEsperaOtraCosa(t *testing.T) {
	root, _ := proyectoConFichaCobros(t)
	put(t, root, "tests/test_tienda.py", "def test_crear():\n    assert Tienda().crear_cliente('a') == 'a'\n    assert COLUMNAS == ['id', 'total', 'moneda']\n\ndef test_nuevo():\n    assert True\n")
	put(t, root, "tests/test_otro.py", "def test_x():\n    assert 1 == 2\n")
	got := PruebasCambiadas(root)
	if len(got) != 1 || got[0].Archivo != "tests/test_tienda.py" || got[0].Lineas != 1 || !strings.Contains(got[0].Antes, "['id', 'total']") {
		t.Fatalf("una aserción cambiada en una prueba que ya existía se nombra; una prueba nueva o un archivo nuevo no: %+v", got)
	}
}

// contrato: fichas#5e5daf90
func TestAsercionesCambiadas_MoverUnaAsercionNoCuenta(t *testing.T) {
	root, _ := proyectoConFichaCobros(t)
	put(t, root, "tests/test_tienda.py", "def test_crear():\n    assert COLUMNAS == ['id', 'total']\n    assert Tienda().crear_cliente('a') == 'a'\n")
	if got := PruebasCambiadas(root); len(got) > 0 {
		t.Fatalf("reordenar aserciones no cambia lo que se espera: %+v", got)
	}
}

func TestPruebasCambiadas_LaSegundaLineaDeUnaAsercionLarga_RFC0030Rep5(t *testing.T) {
	root, _ := proyectoConFichaCobros(t)
	put(t, root, "tests/test_csv.py", "def test_csv():\n    assert fila == [\"id\", \"total\",\n                    \"3000\", \"3213\"]\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "csv")
	put(t, root, "tests/test_csv.py", "def test_csv():\n    # columnas en orden\n    assert fila == [\"id\", \"total\",\n                    \"3000\", \"3213\", \"CLP\"]\n")
	got := PruebasCambiadas(root)
	if len(got) != 1 || got[0].Archivo != "tests/test_csv.py" || !strings.Contains(got[0].Antes, `"3213"]`) {
		t.Fatalf("lo que cambió en la línea de continuación de una aserción también cuenta; el comentario nuevo no: %+v", got)
	}
}
