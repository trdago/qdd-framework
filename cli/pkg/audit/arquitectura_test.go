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
// RFC 0033 (la persona, 2026-12-08: «lo mismo para clean architecture y estructura hexagonal», y «lo que QDD define
// como calidad puede ser opcional, pero por defecto tiene que venir activado»).

const fichaConCapas = "id: cobros\nnombre: Cobros\nestado: borrador\nrutas: [cobros/]\nobjetivo_operativo: {problema: p, criterio_de_exito: c}\nobjetivo_tecnologico:\n    arquitectura: hexagonal\n    capas:\n        - {nombre: dominio, rutas: [cobros/dominio]}\n        - {nombre: adaptadores, rutas: [cobros/adaptadores]}\npruebas: {comandos: [pytest]}\n"

func repoArquitectura(t *testing.T, ficha string, archivos map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no disponible")
	}
	root := t.TempDir()
	escribir := func(rel, contenido string) {
		os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755)
		os.WriteFile(filepath.Join(root, rel), []byte(contenido), 0o644)
	}
	escribir(filepath.Join(modules.Dir, "cobros.yaml"), ficha)
	for rel, c := range archivos {
		escribir(rel, c)
	}
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}, {"add", "-A"}, {"commit", "-qm", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Run()
	}
	return root
}

// contrato: cobertura-auditoria#7d27cb77
func TestArquitectura_ElDominioNoImportaAfueraNiInfraestructura(t *testing.T) {
	root := repoArquitectura(t, fichaConCapas, map[string]string{
		"cobros/dominio/factura.py":  "import sqlalchemy\nfrom cobros.adaptadores import db\n\nclass Factura:\n    pass\n",
		"cobros/adaptadores/db.py":   "from cobros.dominio import factura\nimport psycopg2\n",
		"cobros/dominio/__init__.py": "",
	})
	v := reglasDeDatos(RunArquitecturaCheck(root, true))
	a1, a2 := v["ARQ-01-DEPENDENCIA-HACIA-AFUERA"], v["ARQ-02-DOMINIO-CON-INFRAESTRUCTURA"]
	if a1.Recomendacion || a1.File != "cobros/dominio/factura.py" || a1.Line != 2 || !strings.Contains(a1.Description, "adaptadores") {
		t.Fatalf("ARQ-01 frena que el dominio importe un adaptador: %+v", v)
	}
	if a2.Recomendacion || a2.Line != 1 || !strings.Contains(a2.Description, "sqlalchemy") || !strings.Contains(a2.Description, "puerto") {
		t.Fatalf("ARQ-02 frena la infraestructura en el dominio y dice qué hacer: %+v", v)
	}
	for _, x := range RunArquitecturaCheck(root, true) {
		if x.File == "cobros/adaptadores/db.py" {
			t.Fatalf("un adaptador puede importar el dominio y la infraestructura: %+v", x)
		}
	}
	for _, x := range RunArquitecturaCheck(root, false) {
		if !x.Recomendacion {
			t.Fatalf("con arquitectura_limpia: false, solo recomienda: %+v", x)
		}
	}
	for _, regla := range []string{"ARQ-01-DEPENDENCIA-HACIA-AFUERA", "ARQ-02-DOMINIO-CON-INFRAESTRUCTURA", "ARQ-03-MODULO-SIN-CAPAS"} {
		if _, ok := PrincipioDeRegla(regla); !ok {
			t.Errorf("%s pertenece a un principio", regla)
		}
	}
}

// contrato: cobertura-auditoria#7d27cb77
func TestArquitectura_UnaFichaNuevaDeclaraSusCapas(t *testing.T) {
	sinCapas := strings.Replace(fichaConCapas, "    capas:\n        - {nombre: dominio, rutas: [cobros/dominio]}\n        - {nombre: adaptadores, rutas: [cobros/adaptadores]}\n", "", 1)
	root := repoArquitectura(t, sinCapas, map[string]string{"cobros/x.py": "x = 1\n"})
	if _, ok := reglasDeDatos(RunArquitecturaCheck(root, true))["ARQ-03-MODULO-SIN-CAPAS"]; ok {
		t.Fatal("una ficha que ya existía no se llena de bloqueos de golpe")
	}
	os.WriteFile(filepath.Join(root, modules.Dir, "pagos.yaml"), []byte(strings.NewReplacer("id: cobros", "id: pagos", "cobros/", "pagos/").Replace(sinCapas)), 0o644)
	os.MkdirAll(filepath.Join(root, "pagos"), 0o755)
	os.WriteFile(filepath.Join(root, "pagos", "p.py"), []byte("x = 1\n"), 0o644)
	a3 := reglasDeDatos(RunArquitecturaCheck(root, true))["ARQ-03-MODULO-SIN-CAPAS"]
	if a3.Recomendacion || !strings.Contains(a3.Description, "pagos") || !strings.Contains(a3.Description, "capas") {
		t.Fatalf("una ficha nueva sin capas se frena: %+v", a3)
	}
}
