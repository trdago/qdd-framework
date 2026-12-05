package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/quitar"
)

// Rule: Prohibido usar 'else'
// RFC 0026, fase 1 (MEJ-031): qdd remove --plan y qdd doctor dicen qué dejó QDD en la máquina, sin borrar nada.

func maquinaDePrueba(t *testing.T) quitar.Entorno {
	t.Helper()
	home := t.TempDir()
	e := quitar.Entorno{SO: "linux", Home: home, QDDHome: filepath.Join(home, "qdd"), ClaudeDir: filepath.Join(home, ".claude"), TmpDir: t.TempDir()}
	for _, r := range []string{filepath.Join(e.QDDHome, "claude", "activo.json"), filepath.Join(e.QDDHome, "claude", "goal", "p.json"), filepath.Join(e.QDDHome, "baul", "indice.json")} {
		if err := os.MkdirAll(filepath.Dir(r), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(r, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func TestRemovePlan_DiceCadaPiezaYNoBorra(t *testing.T) {
	e := maquinaDePrueba(t)
	var salida bytes.Buffer
	mostrarPlanDeQuitar(&salida, quitar.Plan(e))
	texto := salida.String()
	for _, quiere := range []string{"Instalado", "Panel de Claude Code", "qdd consola desactivar", "Tus datos", "Baúl", "Colas de los proyectos", "npm uninstall -g qdd-framework"} {
		if !strings.Contains(texto, quiere) {
			t.Errorf("el plan dice %q: %s", quiere, texto)
		}
	}
	if _, err := os.Stat(filepath.Join(e.QDDHome, "claude", "activo.json")); err != nil {
		t.Fatal("el plan no borra nada")
	}
}

func TestRemovePlan_DoctorLoResume(t *testing.T) {
	e := maquinaDePrueba(t)
	g := grupoQuitar(quitar.Plan(e))
	if len(g.Items) != 2 || !g.Items[0].Success || !strings.Contains(g.Items[0].Error, "Panel de Claude Code") || !strings.Contains(g.Items[1].Error, "Baúl") {
		t.Fatalf("doctor resume lo instalado y los datos en dos líneas: %+v %+v", g.Items[0], g.Items[1])
	}
	if g := grupoQuitar(nil); len(g.Items) != 0 {
		t.Fatal("sin nada de QDD, el grupo no aparece")
	}
}

// contrato: quitar-qdd#3f4ef13b
func TestRemovePlan_DoctorMiraEstaMaquina(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	t.Setenv("QDD_HOME", filepath.Join(home, "qdd"))
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("LOCALAPPDATA", "")
	if g := buildQuitarChecks(); len(g.Items) != 0 {
		t.Fatalf("una máquina sin QDD no tiene grupo: %+v", g.Items)
	}
	if err := os.MkdirAll(filepath.Join(home, "qdd", "baul"), 0o755); err != nil {
		t.Fatal(err)
	}
	if g := buildQuitarChecks(); len(g.Items) != 2 || !strings.Contains(g.Items[1].Error, "Baúl") {
		t.Fatalf("con el baúl, doctor lo nombra en tus datos: %+v", g.Items)
	}
}
