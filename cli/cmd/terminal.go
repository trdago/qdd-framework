package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/terminal"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// qdd terminal (ficha terminal): la misma ventana de terminal en Windows, Linux y macOS. Abre WezTerm con una
// configuración de QDD, aparte de la de la persona. qdd no instala WezTerm: dice cómo.

var terminalCmd = &cobra.Command{
	Use:   "terminal [-- programa…]",
	Short: "Abre la terminal de QDD (WezTerm) en esta carpeta: el panel se ve igual en Windows, Linux y macOS",
	Long: `Abre una ventana de WezTerm con la configuración de QDD (<QDD_HOME>/terminal/wezterm.lua), en la carpeta actual.
Tu propia configuración de WezTerm no se toca ni se usa en esa ventana. Con «-- programa» corre eso en vez del
intérprete: qdd terminal -- claude

Si WezTerm no está instalado, dice cómo instalarlo; qdd no instala programas por su cuenta.`,
	Run: func(cmd *cobra.Command, args []string) {
		cwd, _ := os.Getwd()
		dicho, err := abrirTerminal(cwd, args)
		if err != nil {
			salirCon("%v", err)
		}
		fmt.Println("[+] " + dicho)
	},
}

func init() {
	rootCmd.AddCommand(terminalCmd)
}

// buscarWezTerm: el primer candidato que existe en esta máquina.
var buscarWezTerm = func() (string, bool) {
	for _, c := range terminal.Candidatos(runtime.GOOS, os.Getenv) {
		if bin, err := exec.LookPath(c); err == nil {
			return bin, true
		}
	}
	return "", false
}

// lanzarTerminal abre la ventana y no la espera: queda viva cuando qdd termina.
var lanzarTerminal = func(bin string, args []string) error {
	return exec.Command(bin, args...).Start()
}

// abrirTerminal escribe la configuración de QDD y abre WezTerm con ella en la carpeta.
func abrirTerminal(carpeta string, programa []string) (string, error) {
	bin, ok := buscarWezTerm()
	if !ok {
		return "", fmt.Errorf("no encuentro WezTerm en esta máquina. Instálalo: %s. Después corre qdd terminal de nuevo", terminal.ComoInstalar(runtime.GOOS))
	}
	home, err := blueprints.Home()
	if err != nil {
		return "", err
	}
	config := filepath.Join(home, "terminal", "wezterm.lua")
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(config, []byte(terminal.ConfigWezTerm(runtime.GOOS)), 0o644); err != nil {
		return "", err
	}
	if err := lanzarTerminal(bin, terminal.Argumentos(config, carpeta, programa)); err != nil {
		return "", fmt.Errorf("WezTerm no abrió (%s): %w", bin, err)
	}
	return "Terminal de QDD abierta en " + carpeta + " (WezTerm, configuración en " + config + ")", nil
}
