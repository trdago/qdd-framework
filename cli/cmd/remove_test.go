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

// RFC 0026, fase 2: qdd remove quita lo instalado solo con el sí de la persona (su terminal o un pedido suyo
// confirmado); una IA no puede. Los datos se listan y quedan.
// contrato: quitar-qdd#441e9c82
func TestRemove_SinElSiDeLaPersonaNoQuitaNada(t *testing.T) {
	e := maquinaDePrueba(t)
	llamadas := 0
	h := quitar.Herramientas{
		DesactivarPanel: func() ([]string, error) {
			llamadas++
			return []string{"Panel desinstalado."}, os.Remove(filepath.Join(e.QDDHome, "claude", "activo.json"))
		},
		QuitarServicio: func() error { llamadas++; return nil },
	}
	var salida bytes.Buffer
	if err := quitarLoInstalado(&salida, e, h, nil); err == nil || !strings.Contains(err.Error(), "la persona") {
		t.Fatalf("sin terminal ni pedido suyo se niega: %v", err)
	}
	if err := quitarLoInstalado(&salida, e, h, func(string) bool { return false }); err != nil || llamadas != 0 {
		t.Fatalf("si dice que no, no quita nada: %v (%d)", err, llamadas)
	}
	salida.Reset()
	if err := quitarLoInstalado(&salida, e, h, func(string) bool { return true }); err != nil || llamadas != 1 {
		t.Fatalf("con su sí, quita lo instalado: %v (%d)", err, llamadas)
	}
	texto := salida.String()
	for _, quiere := range []string{"Panel desinstalado", "Baúl", "quedan", "npm uninstall -g qdd-framework"} {
		if !strings.Contains(texto, quiere) {
			t.Errorf("dice %q: %s", quiere, texto)
		}
	}
	if _, err := os.Stat(filepath.Join(e.QDDHome, "baul", "indice.json")); err != nil {
		t.Fatal("el baúl queda")
	}
	salida.Reset()
	if err := quitarLoInstalado(&salida, e, h, func(string) bool { t.Fatal("sin nada instalado no pregunta"); return false }); err != nil {
		t.Fatalf("la segunda vez no falla: %v", err)
	}
}

// qdd remove es de la máquina: corre fuera de un proyecto, sin el gatekeeper que exige .qdd/.
func TestRemove_CorreFueraDeUnProyecto(t *testing.T) {
	if removeCmd.PersistentPreRunE == nil || removeCmd.PersistentPreRunE(removeCmd, nil) != nil {
		t.Fatal("qdd remove no pasa por el gatekeeper de proyecto")
	}
}

// RFC 0026, fase 3: --datos borra un dato solo con el sí de la persona en su terminal, en ese momento: todos juntos o
// uno por uno. Sin terminal (una IA, un pedido) se niega.
// contrato: quitar-qdd#f7c5901b
func TestRemoveDatos_CadaUnoConSuSi(t *testing.T) {
	e := maquinaDePrueba(t)
	historial := filepath.Join(e.QDDHome, "puertas", "x.jsonl")
	if err := os.MkdirAll(filepath.Dir(historial), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(historial, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	baulQuitado := 0
	h := quitar.HerramientasDeDatos{QuitarBaul: func() error { baulQuitado++; return nil }, Desemparejar: func() error { return nil }}
	var salida bytes.Buffer
	if err := quitarLosDatos(&salida, e, h, nil); err == nil || !strings.Contains(err.Error(), "tu terminal") {
		t.Fatalf("sin terminal se niega: %v", err)
	}
	var preguntas []string
	soloHistoriales := func(p string) bool {
		preguntas = append(preguntas, p)
		return strings.Contains(p, "Historiales")
	}
	if err := quitarLosDatos(&salida, e, h, soloHistoriales); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(preguntas[0], "todos") {
		t.Fatalf("primero pregunta por todos juntos: %v", preguntas)
	}
	if _, err := os.Stat(historial); err == nil {
		t.Fatal("el que dijo que sí se borra")
	}
	if _, err := os.Stat(filepath.Join(e.QDDHome, "baul", "indice.json")); err != nil || baulQuitado != 0 {
		t.Fatal("el que no, queda")
	}
	if err := quitarLosDatos(&salida, e, h, func(string) bool { return true }); err != nil || baulQuitado != 1 {
		t.Fatalf("todos juntos: %v (baúl %d)", err, baulQuitado)
	}
	if _, err := os.Stat(filepath.Join(e.QDDHome, "claude", "activo.json")); err != nil {
		t.Fatal("--datos no toca lo instalado")
	}
}
