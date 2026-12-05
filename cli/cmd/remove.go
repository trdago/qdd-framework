package cmd

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/quitar"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// qdd remove (RFC 0026, MEJ-031). Fase 1: --plan dice qué dejó QDD en la máquina fuera de los proyectos, pieza por
// pieza, y no borra nada. Quitar lo instalado y, con confirmación, los datos llega en las fases 2 y 3.

const grupoQuitarQDD = "Lo que QDD dejó en esta máquina"

var removePlan bool

var removeCmd = &cobra.Command{
	Use:   "remove --plan",
	Short: "Dice qué dejó QDD en la máquina fuera de los proyectos, pieza por pieza, y cómo se quita cada una (no borra nada)",
	Run: func(cmd *cobra.Command, args []string) {
		if !removePlan {
			salirCon("qdd remove todavía solo muestra el plan: córrelo con --plan (quitar lo instalado llega en la fase 2 del RFC 0026)")
		}
		e, err := entornoDeQuitar()
		if err != nil {
			salirCon("%v", err)
		}
		mostrarPlanDeQuitar(os.Stdout, quitar.Plan(e))
	},
}

// entornoDeQuitar es esta máquina.
func entornoDeQuitar() (quitar.Entorno, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return quitar.Entorno{}, err
	}
	qddHome, err := blueprints.Home()
	if err != nil {
		return quitar.Entorno{}, err
	}
	return quitar.Entorno{SO: runtime.GOOS, Home: home, QDDHome: qddHome, QDDHomeFijado: strings.TrimSpace(os.Getenv(blueprints.HomeEnv)),
		ClaudeDir: consola.ClaudeDir(), TmpDir: os.TempDir(), LocalAppData: os.Getenv("LOCALAPPDATA")}, nil
}

// mostrarPlanDeQuitar escribe lo instalado y los datos, cada pieza con sus rutas y cómo se quita.
func mostrarPlanDeQuitar(w io.Writer, plan []quitar.Pieza) {
	if len(plan) == 0 {
		fmt.Fprintln(w, "[✓] QDD no dejó nada en esta máquina fuera de los proyectos.")
		return
	}
	for _, titulo := range []struct {
		dato  bool
		texto string
	}{{false, "Instalado (se vuelve a instalar sin perder nada):"}, {true, "Tus datos (no se recuperan):"}} {
		fmt.Fprintln(w, titulo.texto)
		for _, p := range plan {
			if p.Dato != titulo.dato {
				continue
			}
			fmt.Fprintf(w, "  • %s · %s · se quita con: %s\n", p.Nombre, pesoLegible(p.Bytes), p.Quita)
			for _, r := range p.Rutas {
				fmt.Fprintf(w, "      %s\n", r)
			}
		}
	}
	fmt.Fprintln(w, "El paquete de npm se quita con: npm uninstall -g qdd-framework. Nada dentro de tus proyectos es de qdd remove (eso es qdd undo init).")
}

// grupoQuitar resume el plan para doctor: una línea para lo instalado y otra para los datos.
func grupoQuitar(plan []quitar.Pieza) *CheckGroup {
	g := &CheckGroup{Name: grupoQuitarQDD}
	if len(plan) == 0 {
		return g
	}
	for _, clase := range []struct {
		dato   bool
		nombre string
	}{{false, "Instalado"}, {true, "Tus datos"}} {
		var nombres []string
		var bytes int64
		for _, p := range plan {
			if p.Dato == clase.dato {
				nombres = append(nombres, p.Nombre)
				bytes += p.Bytes
			}
		}
		detalle := fmt.Sprintf("%s · %s · el detalle con qdd remove --plan", strings.Join(nombres, ", "), pesoLegible(bytes))
		if len(nombres) == 0 {
			detalle = "nada"
		}
		g.Items = append(g.Items, &CheckItem{Name: clase.nombre, Success: true, Error: detalle})
	}
	return g
}

func buildQuitarChecks() *CheckGroup {
	e, err := entornoDeQuitar()
	if err != nil {
		return &CheckGroup{Name: grupoQuitarQDD}
	}
	return grupoQuitar(quitar.Plan(e))
}

// pesoLegible: 1234567 → «1,2 MB».
func pesoLegible(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	unidades := []string{"KB", "MB", "GB"}
	v := float64(b) / 1024
	i := 0
	for v >= 1024 && i < len(unidades)-1 {
		v /= 1024
		i++
	}
	return strings.Replace(fmt.Sprintf("%.1f %s", v, unidades[i]), ".", ",", 1)
}

func init() {
	removeCmd.Flags().BoolVar(&removePlan, "plan", false, "muestra lo que QDD dejó en la máquina, sin borrar nada")
	rootCmd.AddCommand(removeCmd)
}
