package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/terminal"
)

// Rule: Prohibido usar 'else'
// FND-413 (la persona, 2026-12-28): en Windows el panel se ve mal en la consola antigua y qdd no lo decía.

func terminalDeDoctor(t *testing.T, tt terminal.Terminal, aLaVista bool) *CheckItem {
	t.Helper()
	t.Setenv("QDD_HOME", t.TempDir())
	antes := terminalActual
	terminalActual = func() (terminal.Terminal, bool) { return tt, aLaVista }
	t.Cleanup(func() { terminalActual = antes })
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".qdd"), 0755)
	for _, it := range buildConsolaChecks(root).Items {
		if it.Name == nombreTerminal {
			return it
		}
	}
	return nil
}

func TestDoctor_EnLaConsolaAntiguaDeWindowsDiceQueTerminalUsar_FND413(t *testing.T) {
	item := terminalDeDoctor(t, terminal.Terminal{Antigua: true}, true)
	if item == nil || item.Success || !strings.Contains(item.Error, "Windows Terminal") || !strings.Contains(item.Error, "WezTerm") {
		t.Fatalf("doctor avisa y dice qué usar: %+v", item)
	}
}

func TestDoctor_UnaTerminalQueDibujaBienNoAgregaNada_FND413(t *testing.T) {
	if item := terminalDeDoctor(t, terminal.Terminal{Nombre: "WezTerm"}, true); item != nil {
		t.Fatalf("sin problema no hay ítem: %+v", item)
	}
}

func TestDoctor_SinUnaVentanaALaVistaNoFalla_FND413(t *testing.T) {
	if item := terminalDeDoctor(t, terminal.Terminal{Antigua: true}, false); item != nil {
		t.Fatalf("en un CI o un script no hay ventana que cambiar: %+v", item)
	}
}

func TestDoctor_FixNoReinstalaLaConsolaPorLaTerminal_FND413(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	g := &CheckGroup{Name: grupoConsola, Items: []*CheckItem{{Name: nombreTerminal, Error: terminal.Terminal{Antigua: true}.Aviso()}}}
	r, w, _ := os.Pipe()
	salida := os.Stdout
	os.Stdout = w
	repairConsola(t.TempDir(), g)
	w.Close()
	os.Stdout = salida
	dicho, _ := io.ReadAll(r)
	if strings.Contains(string(dicho), "Reparando la consola") || !strings.Contains(string(dicho), "doctor no cambia tu terminal") {
		t.Fatalf("--fix solo lo explica: %q", dicho)
	}
}
