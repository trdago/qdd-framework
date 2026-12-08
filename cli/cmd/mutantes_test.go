package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// RFC 0031, fase 1: qdd mutantes usa las pruebas de la ficha de cada archivo (o --comando) y dice qué líneas
// cambiadas no protegen las pruebas, con el archivo, la línea, la mutación y el comando que la dejó pasar.

func proyectoParaMutantes(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil || runtime.GOOS == "windows" {
		t.Skip("necesita git y sh")
	}
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		c := exec.Command("git", args...)
		c.Dir = root
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	os.MkdirAll(filepath.Join(root, "cobros"), 0o755)
	os.WriteFile(filepath.Join(root, "cobros", "precio.py"), []byte("def caro(p):\n    return p > 100\n"), 0o644)
	m := modules.Module{ID: "cobros", Nombre: "Cobros", Rutas: []string{"cobros/"},
		ObjetivoOperativo:   modules.ObjetivoOperativo{Problema: "p", CriterioDeExito: "c"},
		ObjetivoTecnologico: modules.ObjetivoTecnologico{Arquitectura: "a"},
		Pruebas:             modules.Pruebas{Comandos: []string{`grep -q "p > 100" cobros/precio.py`}}}
	if _, problemas := modules.Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-qm", "base"}} {
		c := exec.Command("git", args...)
		c.Dir = root
		c.Run()
	}
	os.WriteFile(filepath.Join(root, "cobros", "precio.py"), []byte("def caro(p):\n    return p > 100\n\nIVA = 19\n"), 0o644)
	return root
}

func TestMutantes_UsaLaFichaYNombraLosSobrevivientes(t *testing.T) {
	root := proyectoParaMutantes(t)
	var out bytes.Buffer
	if err := mutantesEn(context.Background(), &out, root, opcionesMutantes{tope: 10 * time.Second}); err != nil {
		t.Fatal(err)
	}
	texto := out.String()
	for _, want := range []string{"1 mutante", "sobrevivieron 1", "cobros/precio.py:4", "«IVA = 19» → «IVA = 20»", `grep -q "p > 100" cobros/precio.py`} {
		if !strings.Contains(texto, want) {
			t.Errorf("falta %q:\n%s", want, texto)
		}
	}
}

func TestMutantes_JSONYComandoPropio(t *testing.T) {
	root := proyectoParaMutantes(t)
	var out bytes.Buffer
	err := mutantesEn(context.Background(), &out, root, opcionesMutantes{json: true, comando: `grep -q "IVA = 19" cobros/precio.py`, tope: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	var inf struct {
		Atrapados int `json:"atrapados"`
		Puntaje   int `json:"puntaje"`
	}
	if err := json.Unmarshal(out.Bytes(), &inf); err != nil || inf.Atrapados != 1 || inf.Puntaje != 100 {
		t.Fatalf("--comando reemplaza el de la ficha y --json da el informe: %v %s", err, out.String())
	}
}

func TestMutantes_SinCambiosLoDice(t *testing.T) {
	root := proyectoParaMutantes(t)
	os.WriteFile(filepath.Join(root, "cobros", "precio.py"), []byte("def caro(p):\n    return p > 100\n"), 0o644)
	var out bytes.Buffer
	if err := mutantesEn(context.Background(), &out, root, opcionesMutantes{}); err != nil || !strings.Contains(out.String(), "Nada que mutar") {
		t.Fatalf("sin líneas de código cambiadas no corre nada y lo dice: %v %s", err, out.String())
	}
}

// RFC 0031, fase 1: con --comando, qdd mutantes no lee ninguna ficha y mide en cualquier repositorio, también uno sin
// QDD (así se comparan las pruebas de Claude solo con las de Claude con QDD). Sin --comando sigue pidiendo el proyecto.
func TestGatekeeper_MutantesConComandoNoPideProyecto(t *testing.T) {
	defer func() { mutantesOpc.comando = "" }()
	mutantesOpc.comando = ""
	if sinProyectoQueExigir(mutantesCmd, nil) {
		t.Fatal("sin --comando, las pruebas salen de las fichas: el gatekeeper sigue")
	}
	mutantesOpc.comando = "pytest -q"
	if !sinProyectoQueExigir(mutantesCmd, nil) {
		t.Fatal("con --comando corre en un repositorio sin QDD")
	}
	if sinProyectoQueExigir(auditCmd, nil) {
		t.Fatal("solo mutantes se libera")
	}
	if !strings.Contains(pistaDelGatekeeper(mutantesCmd), "--comando") {
		t.Fatal("sin proyecto, el gatekeeper dice cómo medir igual")
	}
}
