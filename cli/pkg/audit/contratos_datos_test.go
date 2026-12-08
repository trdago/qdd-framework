package audit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/contratos"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// RFC 0032 (la persona, 2026-12-07): el audit exige un contrato de datos cuando el cambio toca datos (DATA-01) y frena
// un cambio a un contrato ya entregado hasta que la persona lo aprueba en el panel (DATA-02).

func repoConCobros(t *testing.T, ficha string) (string, func(string, string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no disponible")
	}
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	correr := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	escribir := func(rel, contenido string) {
		os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755)
		os.WriteFile(filepath.Join(root, rel), []byte(contenido), 0o644)
	}
	correr("init", "-q")
	correr("config", "user.email", "t@t")
	correr("config", "user.name", "t")
	escribir(filepath.Join(modules.Dir, "cobros.yaml"), ficha)
	escribir("cobros/tienda.py", "def crear_cliente(nombre):\n    return nombre\n")
	escribir("tests/test_csv.py", "def test_x():\n    pass\n")
	correr("add", "-A")
	correr("commit", "-qm", "base")
	return root, escribir
}

const fichaCobros = "id: cobros\nnombre: Cobros\nestado: borrador\nrutas: [cobros/]\nobjetivo_operativo: {problema: p, criterio_de_exito: c}\nobjetivo_tecnologico: {arquitectura: a}\npruebas: {comandos: [pytest]}\n"

func reglasDeDatos(v []Violation) map[string]Violation {
	out := map[string]Violation{}
	for _, x := range v {
		out[x.RuleID] = x
	}
	return out
}

// contrato: fichas#e49b250f
func TestDatos_LoQueEscribeDatosSinPruebaBloqueaYSinContratoSeRecomienda(t *testing.T) {
	root, escribir := repoConCobros(t, fichaCobros)
	escribir("cobros/tienda.py", "import csv\n\ndef crear_cliente(nombre):\n    return nombre\n\ndef exportar_csv(ruta):\n    csv.writer(open(ruta, 'w'))\n")
	v := reglasDeDatos(RunModuleHeartCheck(root, false))
	d := v["DATA-01-SIN-PRUEBA"]
	if d.Recomendacion || !strings.Contains(d.Description, "exportar_csv") || !strings.Contains(d.Description, "clave") || d.File != "cobros/tienda.py" {
		t.Fatalf("DATA-01 bloquea si ninguna prueba ejercita lo que escribe datos: %+v", v)
	}
	if _, doble := v["DATA-03-CONTRATO-SIN-ANOTAR"]; doble {
		t.Fatal("sin prueba, DATA-01 ya lo dice todo")
	}

	escribir("tests/test_csv.py", "def test_csv():\n    exportar_csv('x.csv')\n")
	v = reglasDeDatos(RunModuleHeartCheck(root, false))
	r := v["DATA-03-CONTRATO-SIN-ANOTAR"]
	if _, bloquea := v["DATA-01-SIN-PRUEBA"]; bloquea || !r.Recomendacion || !strings.Contains(r.Description, "exportar_csv") {
		t.Fatalf("con su prueba, anotar el contrato en la ficha es una recomendación (la persona, 2026-12-08): %+v", v)
	}
	for _, regla := range []string{"DATA-01-SIN-PRUEBA", "DATA-03-CONTRATO-SIN-ANOTAR"} {
		if _, ok := PrincipioDeRegla(regla); !ok {
			t.Fatalf("%s pertenece a un principio", regla)
		}
	}
}

// contrato: fichas#1f7109dc
func TestDatos_CambiarUnContratoEsperaALaPersonaYConSuSiPasa(t *testing.T) {
	c := modules.ContratoDeDatos{Superficie: "exportar_csv", Forma: "columnas id, total", Clave: "id"}
	ficha := strings.Replace(fichaCobros, "objetivo_tecnologico: {arquitectura: a}", "objetivo_tecnologico:\n    arquitectura: a\n    contratos:\n        - {superficie: exportar_csv, forma: \"columnas id, total\", clave: id}", 1)
	root, escribir := repoConCobros(t, ficha)
	cita := "# " + modules.CitaInvariante("cobros", c.IDForma()) + "\n"
	escribir("tests/test_csv.py", cita+"def test_csv():\n    assert COLUMNAS == ['id', 'total']\n")
	exec.Command("git", "-C", root, "commit", "-qam", "prueba").Run()

	escribir("tests/test_csv.py", cita+"def test_csv():\n    assert COLUMNAS == ['id', 'total', 'moneda']\n")
	v := reglasDeDatos(RunModuleHeartCheck(root, false))
	d := v["DATA-02-CONTRATO-CAMBIADO"]
	if d.Recomendacion || !strings.Contains(d.Description, "exportar_csv") || !strings.Contains(d.Description, "panel") {
		t.Fatalf("DATA-02 bloquea hasta la persona: %+v", v)
	}
	if _, ok := v["HEART-06-PRUEBA-ESPERA-OTRA-COSA"]; ok {
		t.Fatal("la prueba del contrato ya la frena DATA-02: HEART-06 no la repite")
	}

	home := os.Getenv("QDD_HOME")
	pendientes := contratos.Pendientes(home, comprension.ClaveDelRepositorio(root))
	if len(pendientes) != 1 || pendientes[0].Carpeta != root {
		t.Fatalf("queda pendiente para el panel: %+v", pendientes)
	}
	if _, _, err := contratos.Responder(home, comprension.ClaveDelRepositorio(root), pendientes[0].Huella, true, contratos.DispositivoPanel, pendientes[0].Pedido); err != nil {
		t.Fatal(err)
	}
	if _, sigue := reglasDeDatos(RunModuleHeartCheck(root, false))["DATA-02-CONTRATO-CAMBIADO"]; sigue {
		t.Fatal("con el sí de la persona, ese cambio exacto pasa")
	}
}

// FND-382: en la validación del RFC 0032 (pedido 05, sin MCP), la IA no sabía cómo se escribe un contrato en la
// ficha y corrió strings sobre el binario de qdd para deducirlo. El mensaje dice dónde va, con qué campos y cómo ver
// los ids para citarlo, con o sin MCP.
func TestDatos_ElMensajeDiceComoSeEscribeElContrato_FND382(t *testing.T) {
	root, escribir := repoConCobros(t, fichaCobros)
	escribir("cobros/tienda.py", "import csv\n\ndef exportar_csv(ruta):\n    csv.writer(open(ruta, 'w'))\n")
	sinPrueba := reglasDeDatos(RunModuleHeartCheck(root, false))["DATA-01-SIN-PRUEBA"].Description
	escribir("tests/test_csv.py", "def test_csv():\n    exportar_csv('x.csv')\n")
	sinContrato := reglasDeDatos(RunModuleHeartCheck(root, false))["DATA-03-CONTRATO-SIN-ANOTAR"].Description
	for _, d := range []string{sinPrueba, sinContrato} {
		for _, want := range []string{"objetivo_tecnologico.contratos", "{superficie: exportar_csv, forma: ", "clave: ", "qdd modules context cobros/tienda.py", "contrato: cobros#"} {
			if !strings.Contains(d, want) {
				t.Errorf("falta %q en:\n%s", want, d)
			}
		}
	}
}

// FND-387: un parche guardado como fixture (.diff, .patch) es texto de otro código, no código del módulo: sus líneas
// «+ open(...)» no son un borde de datos que pida contrato.
func TestDatos_UnParcheGuardadoNoEsUnBordeDeDatos_FND387(t *testing.T) {
	root, escribir := repoConCobros(t, fichaCobros)
	parche := "--- a/cobros/tienda.py\n+++ b/cobros/tienda.py\n@@ -1,2 +1,4 @@\n+import csv\n+def exportar_csv(ruta):\n+    csv.writer(open(ruta, 'w'))\n"
	escribir("cobros/referencia/29.diff", parche)
	escribir("cobros/referencia/30.patch", parche)
	for _, x := range RunModuleHeartCheck(root, false) {
		if strings.HasPrefix(x.RuleID, "DATA-") {
			t.Fatalf("un parche guardado no es código que toque datos: %+v", x)
		}
	}
	escribir("cobros/tienda.py", "import csv\n\ndef exportar_csv(ruta):\n    csv.writer(open(ruta, 'w'))\n")
	if _, ok := reglasDeDatos(RunModuleHeartCheck(root, false))["DATA-01-SIN-PRUEBA"]; !ok {
		t.Fatal("el mismo código en un archivo fuente sigue pidiendo su prueba")
	}
}
