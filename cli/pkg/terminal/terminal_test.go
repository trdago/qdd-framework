package terminal

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// FND-413 (la persona, 2026-12-28): en Windows el panel se ve mal en la ventana de consola antigua y nada lo dice.

func con(valores map[string]string) func(string) string {
	return func(k string) string { return valores[k] }
}

// contrato: terminal#3d3d60bb
func TestDetectar_ReconoceLaTerminalPorSuEntorno(t *testing.T) {
	casos := []struct {
		entorno map[string]string
		nombre  string
	}{
		{map[string]string{"WT_SESSION": "c2f1"}, "Windows Terminal"},
		{map[string]string{"TERM_PROGRAM": "WezTerm"}, "WezTerm"},
		{map[string]string{"WEZTERM_EXECUTABLE": `C:\Program Files\WezTerm\wezterm-gui.exe`}, "WezTerm"},
		{map[string]string{"ALACRITTY_WINDOW_ID": "42"}, "Alacritty"},
		{map[string]string{"KITTY_WINDOW_ID": "1"}, "kitty"},
		{map[string]string{"GHOSTTY_RESOURCES_DIR": "/usr/share/ghostty"}, "Ghostty"},
		{map[string]string{"ConEmuPID": "900"}, "ConEmu"},
		{map[string]string{"TERM_PROGRAM": "vscode"}, "VS Code"},
		{map[string]string{"TERM_PROGRAM": "Tabby"}, "Tabby"},
	}
	for _, c := range casos {
		for _, goos := range []string{"windows", "linux", "darwin"} {
			got := Detectar(goos, con(c.entorno))
			if got.Nombre != c.nombre || got.Antigua {
				t.Errorf("%s en %s: %+v", c.nombre, goos, got)
			}
		}
	}
}

// contrato: terminal#02548667
func TestDetectar_EnWindowsSinNingunaSenalEsLaConsolaAntigua(t *testing.T) {
	got := Detectar("windows", con(nil))
	if !got.Antigua || got.Nombre != "" {
		t.Fatalf("Windows sin señales de una terminal: %+v", got)
	}
}

// contrato: terminal#3d3d60bb
func TestDetectar_FueraDeWindowsUnaDesconocidaNoEsAntigua(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		if got := Detectar(goos, con(map[string]string{"TERM": "xterm-256color"})); got.Antigua {
			t.Errorf("%s: una terminal que no reconozco no es la consola antigua de Windows: %+v", goos, got)
		}
	}
}

func TestDetectar_PorSSHNoSeSabeQueVentanaEs(t *testing.T) {
	if got := Detectar("windows", con(map[string]string{"SSH_CONNECTION": "10.0.0.2 5000 10.0.0.3 22"})); got.Antigua {
		t.Fatalf("por SSH la ventana está en otra máquina: %+v", got)
	}
}

// contrato: terminal#136682b3
func TestAviso_DiceQueHacerSoloEnLaAntigua(t *testing.T) {
	if a := (Terminal{Nombre: "WezTerm"}).Aviso(); a != "" {
		t.Fatalf("una terminal reconocida no avisa nada: %q", a)
	}
	a := Terminal{Antigua: true}.Aviso()
	for _, quiero := range []string{"consola antigua de Windows", "Windows Terminal", "WezTerm"} {
		if !strings.Contains(a, quiero) {
			t.Fatalf("el aviso nombra %q: %q", quiero, a)
		}
	}
}
