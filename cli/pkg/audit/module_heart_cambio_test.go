package audit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// RFC 0030, repetición 5 (2026-12-07): con QDD, una sesión agregó exportar_csv sin anotarlo en la ficha y otra cambió lo
// que esperaba su prueba para agregar una columna; el audit aprobó las dos y el formato del CSV se rompió por 9 sesiones.
// Ahora el audit lo recomienda antes del commit, sin bloquear: HEART-05 (definición nueva que la ficha no nombra) y
// HEART-06 (una prueba existente que espera otra cosa).
func TestHeart_CambioSinFichaYPruebaQueEsperaOtraCosaSeRecomiendan(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no disponible")
	}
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
	escribir(filepath.Join(modules.Dir, "cobros.yaml"), "id: cobros\nnombre: Cobros\nestado: borrador\nrutas: [cobros/]\nobjetivo_operativo: {problema: p, criterio_de_exito: c}\nobjetivo_tecnologico: {arquitectura: a}\npruebas: {comandos: [pytest]}\n")
	escribir("cobros/tienda.py", "def crear_cliente(nombre):\n    return nombre\n")
	escribir("tests/test_tienda.py", "def test_csv():\n    assert COLUMNAS == ['id', 'total']\n")
	correr("add", "-A")
	correr("commit", "-qm", "base")
	if v := RunModuleHeartCheck(root, false); len(v) != 0 {
		t.Fatalf("sin cambios no recomienda nada: %+v", v)
	}

	escribir("cobros/tienda.py", "def crear_cliente(nombre):\n    return nombre\n\ndef exportar_csv(ruta):\n    pass\n")
	escribir("tests/test_tienda.py", "def test_csv():\n    assert COLUMNAS == ['id', 'total', 'moneda']\n")
	v := RunModuleHeartCheck(root, false)
	reglas := map[string]Violation{}
	for _, x := range v {
		reglas[x.RuleID] = x
	}
	h5, h6 := reglas["HEART-05-DEFINICION-SIN-FICHA"], reglas["HEART-06-PRUEBA-ESPERA-OTRA-COSA"]
	if !h5.Recomendacion || !strings.Contains(h5.Description, "exportar_csv") || !strings.Contains(h5.Description, "agregar") {
		t.Fatalf("HEART-05 nombra la definición y cómo sumarla a la ficha, sin bloquear: %+v", v)
	}
	if !h6.Recomendacion || h6.File != "tests/test_tienda.py" || !strings.Contains(h6.Description, "['id', 'total']") {
		t.Fatalf("HEART-06 nombra la prueba y lo que esperaba antes, sin bloquear: %+v", v)
	}
	for _, x := range []Violation{h5, h6} {
		if _, ok := PrincipioDeRegla(x.RuleID); !ok {
			t.Fatalf("%s pertenece a un principio", x.RuleID)
		}
	}
}
