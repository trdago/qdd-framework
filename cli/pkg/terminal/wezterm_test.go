package terminal

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// Paso 2 del camino acordado (2026-12-28): qdd abre WezTerm con una configuración propia, aparte de la de la persona,
// para que el panel se vea igual en Windows, Linux y macOS.

func TestConfigWezTerm_DejaAnchoParaElPanelYNoNombraFuentes(t *testing.T) {
	for _, goos := range []string{"windows", "linux", "darwin"} {
		cfg := ConfigWezTerm(goos)
		for _, quiero := range []string{"require 'wezterm'", "config.initial_cols = 160", "return config"} {
			if !strings.Contains(cfg, quiero) {
				t.Errorf("%s: falta %q en:\n%s", goos, quiero, cfg)
			}
		}
		if strings.Contains(cfg, "config.font ") || strings.Contains(cfg, "font_with_fallback") {
			t.Errorf("%s: la fuente es la que WezTerm trae adentro, igual en los tres sistemas: no se nombra otra", goos)
		}
	}
}

func TestConfigWezTerm_SoloEnWindowsEligeElInterprete(t *testing.T) {
	if cfg := ConfigWezTerm("windows"); !strings.Contains(cfg, "config.default_prog") || !strings.Contains(cfg, "powershell.exe") {
		t.Fatalf("en Windows abre PowerShell y no cmd.exe:\n%s", cfg)
	}
	for _, goos := range []string{"linux", "darwin"} {
		if strings.Contains(ConfigWezTerm(goos), "default_prog") {
			t.Errorf("%s: se respeta el intérprete de la persona", goos)
		}
	}
}

func TestArgumentos_AbreConNuestraConfiguracionYEnLaCarpeta(t *testing.T) {
	got := strings.Join(Argumentos("/cfg/wezterm.lua", "/proyecto", nil), " ")
	if got != "--config-file /cfg/wezterm.lua start --cwd /proyecto" {
		t.Fatalf("argumentos: %s", got)
	}
	conPrograma := strings.Join(Argumentos("/cfg/wezterm.lua", "/proyecto", []string{"claude", "--continue"}), " ")
	if conPrograma != "--config-file /cfg/wezterm.lua start --cwd /proyecto -- claude --continue" {
		t.Fatalf("con un programa: %s", conPrograma)
	}
}

func TestComoInstalar_DaUnComandoPorSistema(t *testing.T) {
	casos := map[string]string{"windows": "winget install --id wez.wezterm", "darwin": "brew install --cask wezterm", "linux": "wezterm.org"}
	for goos, quiero := range casos {
		if got := ComoInstalar(goos); !strings.Contains(got, quiero) {
			t.Errorf("%s: %q no nombra %q", goos, got, quiero)
		}
	}
}

func TestCandidatos_EnWindowsMiraTambienSuCarpetaDeInstalacion(t *testing.T) {
	got := Candidatos("windows", con(map[string]string{"ProgramFiles": `C:\Program Files`}))
	if len(got) != 2 || got[0] != "wezterm-gui" || got[1] != `C:\Program Files\WezTerm\wezterm-gui.exe` {
		t.Fatalf("candidatos en Windows: %q", got)
	}
	if got := Candidatos("linux", con(nil)); len(got) != 1 || got[0] != "wezterm-gui" {
		t.Fatalf("candidatos en Linux: %q", got)
	}
	mac := Candidatos("darwin", con(nil))
	if len(mac) != 2 || mac[1] != "/Applications/WezTerm.app/Contents/MacOS/wezterm-gui" {
		t.Fatalf("candidatos en macOS: %q", mac)
	}
}
