package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/terminal"
)

// Rule: Prohibido usar 'else'
// qdd terminal (paso 2 del camino acordado, 2026-12-28): abre WezTerm con la configuración de QDD.

func conWezTerm(t *testing.T, bin string) *[]string {
	t.Helper()
	t.Setenv("QDD_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	antesBuscar, antesLanzar := buscarWezTerm, lanzarTerminal
	lanzado := &[]string{}
	buscarWezTerm = func() (string, bool) { return bin, bin != "" }
	lanzarTerminal = func(b string, args []string) error {
		*lanzado = append([]string{b}, args...)
		return nil
	}
	t.Cleanup(func() { buscarWezTerm, lanzarTerminal = antesBuscar, antesLanzar })
	return lanzado
}

// contrato: terminal#d918f2d2
// contrato: terminal#48b00f40
// contrato: terminal#47aa431d
func TestTerminal_AbreWezTermConLaConfiguracionDeQDD(t *testing.T) {
	lanzado := conWezTerm(t, "/opt/wezterm-gui")
	carpeta := t.TempDir()
	dicho, err := abrirTerminal(carpeta, nil)
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(os.Getenv("QDD_HOME"), "terminal", "wezterm.lua")
	escrito, _ := os.ReadFile(config)
	if !strings.Contains(string(escrito), "config.initial_cols") {
		t.Fatalf("la configuración queda en la carpeta de QDD: %q", escrito)
	}
	if got := strings.Join(*lanzado, " "); got != "/opt/wezterm-gui "+strings.Join(terminal.Argumentos(config, carpeta, nil), " ") {
		t.Fatalf("lanza WezTerm con esa configuración en la carpeta: %s", got)
	}
	if !strings.Contains(dicho, carpeta) {
		t.Fatalf("dice dónde abre: %q", dicho)
	}
	for _, suya := range []string{".wezterm.lua", filepath.Join(".config", "wezterm")} {
		if _, e := os.Stat(filepath.Join(os.Getenv("HOME"), suya)); e == nil {
			t.Fatalf("no escribe la configuración de la persona: %s", suya)
		}
	}
}

func TestTerminal_PasaElProgramaQueSeLePide(t *testing.T) {
	lanzado := conWezTerm(t, "/opt/wezterm-gui")
	if _, err := abrirTerminal(t.TempDir(), []string{"claude"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(*lanzado, " "); !strings.HasSuffix(got, " -- claude") {
		t.Fatalf("corre el programa dentro de la ventana: %s", got)
	}
}

// contrato: terminal#57535edf
func TestTerminal_SinWezTermDiceComoInstalarloYNoLanzaNada(t *testing.T) {
	lanzado := conWezTerm(t, "")
	_, err := abrirTerminal(t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "WezTerm") || !strings.Contains(err.Error(), "qdd terminal") {
		t.Fatalf("dice qué instalar y qué correr después: %v", err)
	}
	if len(*lanzado) != 0 {
		t.Fatalf("no lanza nada: %q", *lanzado)
	}
	if _, e := os.Stat(filepath.Join(os.Getenv("QDD_HOME"), "terminal")); e == nil {
		t.Fatal("ni escribe la configuración")
	}
}

func TestTerminal_SeAbreTambienFueraDeUnProyecto(t *testing.T) {
	if !sinProyectoQueExigir(terminalCmd, nil) {
		t.Fatal("la terminal se abre en cualquier carpeta: no exige un proyecto con QDD")
	}
}
