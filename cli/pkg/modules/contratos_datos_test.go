package modules

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0032 (la persona, 2026-12-07: «QDD debería exigir verificar que exista un contrato siempre que toca datos» y
// «velar por la unicidad del dato»): una superficie que escribe o lee datos declara en la ficha su forma y su clave, y
// una prueba cita cada una.

const tiendaConCSV = "import csv\n\nclass Tienda:\n    def crear_cliente(self, nombre):\n        return nombre\n\n    def exportar_csv(self, ruta):\n        with open(ruta, 'w') as a:\n            escritor = csv.writer(a)\n            escritor.writerow(self._fila())\n\n    def _fila(self):\n        return ['id']\n"

func contratoCSV() ContratoDeDatos {
	return ContratoDeDatos{Superficie: "exportar_csv", Forma: "CSV con columnas id, total, en ese orden", Clave: "id: una fila por factura"}
}

func TestContratos_FormaYClaveTienenSuPropioIdYSuCita(t *testing.T) {
	c := contratoCSV()
	if c.IDForma() == c.IDClave() || len(c.IDForma()) != 8 {
		t.Fatalf("forma %q y clave %q se citan por separado", c.IDForma(), c.IDClave())
	}
	otro := c
	otro.Superficie = "importar_csv"
	if otro.IDForma() == c.IDForma() {
		t.Fatal("la misma forma en otra superficie es otra promesa")
	}
	m := Module{ID: "cobros", ObjetivoTecnologico: ObjetivoTecnologico{Contratos: []ContratoDeDatos{c}}}
	clausulas := ClausulasDeDatos(m, map[string][]string{"cobros#" + c.IDForma(): {"tests/test_csv.py"}})
	if len(clausulas) != 2 || len(clausulas[0].Pruebas) != 1 || len(clausulas[1].Pruebas) != 0 || !strings.Contains(clausulas[1].Texto, "clave") {
		t.Fatalf("una cláusula por forma y otra por clave, con sus pruebas: %+v", clausulas)
	}
}

func TestContratos_LaFichaLosLeeYLosValida(t *testing.T) {
	m, err := Parse([]byte("id: cobros\nobjetivo_tecnologico:\n    contratos:\n        - superficie: exportar_csv\n          forma: columnas id, total\n          clave: id\n        - superficie: importar\n          forma: json\n"))
	if err != nil || len(m.ObjetivoTecnologico.Contratos) != 2 || m.ObjetivoTecnologico.Contratos[0].Clave != "id" {
		t.Fatalf("contratos = %+v, err %v", m.ObjetivoTecnologico.Contratos, err)
	}
	problemas := strings.Join(m.validarCampos(), "\n")
	if !strings.Contains(problemas, "contratos[1].clave") || strings.Contains(problemas, "contratos[0]") {
		t.Fatalf("un contrato sin clave no se acepta (la unicidad es la mitad del contrato):\n%s", problemas)
	}
}

// contrato: fichas#e49b250f
func TestBordesSinContrato_UnaFuncionQueEscribeDatosSinContrato(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/tienda.py", tiendaConCSV)
	put(t, root, "tests/test_csv.py", "import json\n\ndef test_x():\n    json.dumps({})\n")
	got := BordesSinContrato(root, m, CitasDePruebas(root))
	if len(got) != 1 || got[0].Superficie != "exportar_csv" || got[0].Archivo != "cobros/tienda.py" || !got[0].SinPrueba || !strings.Contains(got[0].Falta, "prueba") {
		t.Fatalf("exportar_csv escribe datos y ninguna prueba la ejercita (las líneas de las pruebas no cuentan): %+v", got)
	}
}

// La persona, 2026-12-08: «las pruebas son prioridad, el resto complementario». Con una prueba que ejercita la
// superficie, lo que falta del contrato en la ficha ya no bloquea.
// contrato: fichas#e49b250f
func TestBordesSinContrato_ConUnaPruebaQueLaEjercitaSoloFaltaElContrato(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/tienda.py", tiendaConCSV)
	put(t, root, "tests/test_csv.py", "def test_csv():\n    Tienda().exportar_csv('x.csv')\n")
	got := BordesSinContrato(root, m, CitasDePruebas(root))
	if len(got) != 1 || got[0].SinPrueba || !strings.Contains(got[0].Falta, "contrato") {
		t.Fatalf("con prueba, solo falta anotar el contrato: %+v", got)
	}
}

// Sin una definición pública, la superficie es el archivo: la ejercita una prueba que lleva su nombre (registro_test.go,
// test_registro.py, registro.test.ts), porque en Go una prueba del mismo paquete no nombra el archivo.
func TestBordesSinContrato_UnArchivoLoEjercitaLaPruebaConSuNombre(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/registro.py", "import json\n\n_X = json.dumps({})\n")
	if got := BordesSinContrato(root, m, nil); len(got) != 1 || !got[0].SinPrueba {
		t.Fatalf("sin prueba: %+v", got)
	}
	put(t, root, "tests/test_registro.py", "def test_x():\n    pass\n")
	if got := BordesSinContrato(root, m, nil); len(got) != 1 || got[0].SinPrueba {
		t.Fatalf("test_registro.py ejercita cobros/registro.py: %+v", got)
	}
}

func TestBordesSinContrato_ConContratoPideQueUnaPruebaCiteFormaYClave(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/tienda.py", tiendaConCSV)
	c := contratoCSV()
	m.ObjetivoTecnologico.Contratos = []ContratoDeDatos{c}
	got := BordesSinContrato(root, m, CitasDePruebas(root))
	if len(got) != 1 || !strings.Contains(got[0].Falta, "forma") || !strings.Contains(got[0].Falta, "clave") {
		t.Fatalf("sin pruebas que citen la forma y la clave: %+v", got)
	}
	put(t, root, "tests/test_csv.py", "# "+CitaInvariante("cobros", c.IDForma())+"\n# "+CitaInvariante("cobros", c.IDClave())+"\ndef test_csv():\n    pass\n")
	if got := BordesSinContrato(root, m, CitasDePruebas(root)); len(got) > 0 {
		t.Fatalf("con contrato y sus dos pruebas no falta nada: %+v", got)
	}
}

func TestBordesSinContrato_SoloElCambioYNoLosComentarios(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/tienda.py", "class Tienda:\n    def crear_cliente(self, nombre):\n        # antes se guardaba con json.dumps(nombre)\n        return nombre\n")
	put(t, root, "otro/x.py", "def guardar():\n    open('x', 'w')\n")
	if got := BordesSinContrato(root, m, nil); len(got) > 0 {
		t.Fatalf("un comentario o un archivo de otra ficha no tocan datos de esta: %+v", got)
	}
}

func TestBordesSinContrato_BaseDeDatosYRedSinDefinicionUsanElArchivo(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/esquema.sql", "CREATE TABLE facturas (id INTEGER PRIMARY KEY);\n")
	put(t, root, "cobros/api.py", "@app.post('/facturas')\ndef crear_factura():\n    pass\n")
	got := BordesSinContrato(root, m, nil)
	var superficies []string
	for _, b := range got {
		superficies = append(superficies, b.Superficie)
	}
	if strings.Join(superficies, ",") != "crear_factura,cobros/esquema.sql" {
		t.Fatalf("la ruta HTTP es de la función que decora; una tabla sin definición es de su archivo: %v", superficies)
	}
}

func TestContexto_MuestraLosContratosConSuIdYSuPrueba(t *testing.T) {
	root := t.TempDir()
	c := contratoCSV()
	escribir(t, root, Dir+"/cobros.yaml", `id: cobros
nombre: Cobros
estado: aprobado
rutas: [cobros]
objetivo_operativo: {problema: p, criterio_de_exito: c}
objetivo_tecnologico:
    arquitectura: a
    contratos:
        - {superficie: exportar_csv, forma: "CSV con columnas id, total, en ese orden", clave: "id: una fila por factura"}
pruebas: {comandos: [pytest]}
`)
	escribir(t, root, "cobros/tienda.py", "x = 1\n")
	escribir(t, root, "tests/test_csv.py", "# "+CitaInvariante("cobros", c.IDForma())+"\n")
	out := BuildContext(ContextInput{Root: root, Paths: []string{"cobros/tienda.py"}})
	if !strings.Contains(out, "Contratos de datos") || !strings.Contains(out, "[cobros#"+c.IDForma()+"] exportar_csv · forma: CSV con columnas id, total") || !strings.Contains(out, "(probado en tests/test_csv.py:1)") {
		t.Fatalf("la forma con su id y su prueba:\n%s", out)
	}
	if !strings.Contains(out, "[cobros#"+c.IDClave()+"] exportar_csv · clave: id: una fila por factura (⚠️ sin prueba") {
		t.Fatalf("la clave sin prueba lo dice:\n%s", out)
	}
}

// Al construir DATA-01 (2026-12-08) el audit de qdd atribuyó a «Mensaje» la escritura de guardar, una función privada
// que venía después: la superficie es la definición que encierra la línea, y si esa es privada o no hay, el archivo.
func TestBordesSinContrato_LaSuperficieEsLaDefinicionQueEncierraLaLinea(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/tienda.py", "def mensaje(r):\n    return 'x'\n\ndef _guardar(r):\n    if r:\n        open(r, 'w').write('x')\n\nCAMBIOS = json.dumps({})\n")
	got := BordesSinContrato(root, m, nil)
	if len(got) != 1 || got[0].Superficie != "cobros/tienda.py" {
		t.Fatalf("lo de una función privada y lo de arriba del archivo es del archivo, no de «mensaje»: %+v", got)
	}
}

// Al construir DATA-01 (2026-12-08) la palabra writeFile dentro de un texto (el regex de las marcas) contó como borde:
// una marca es una llamada, con su paréntesis.
func TestBordesSinContrato_UnaMarcaEsUnaLlamadaNoUnTexto(t *testing.T) {
	root, m := proyectoConFichaCobros(t)
	put(t, root, "cobros/marcas.py", "MARCAS = r'writeFile|os\\.WriteFile\\(|json\\.dumps\\('\n")
	if got := BordesSinContrato(root, m, nil); len(got) > 0 {
		t.Fatalf("nombrar una función no es llamarla: %+v", got)
	}
}
