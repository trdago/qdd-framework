package cmd

// Rule: Prohibido usar 'else'

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/qdd-framework/qdd/pkg/mapa"
	"github.com/spf13/cobra"
)

var mapaJSON, mapaTodas bool

var mapaCmd = &cobra.Command{
	Use:   "mapa [--json]",
	Short: "El mapa de funcionalidades: qué hace el producto visto por el usuario, enlazado a las promesas de las fichas",
	Long: `El mapa de funcionalidades (RFC 0035) es el flujo .qdd/project/flujos/mapa.yaml: cada nodo es una funcionalidad
dicha como la vive quien usa el producto y cita en «promesas» los invariantes de las fichas que la cumplen (ficha#id).
De ellas se calcula su estado (con prueba, sin prueba, desfasado), las fichas y las rutas donde vive.

  qdd mapa [--json]            cada funcionalidad con su estado, sus fichas y sus promesas
  qdd mapa revisar [--json]    MAP-01 (promesa nueva sin nodo) y MAP-02 (nodo que cita una promesa que ya no existe)
  qdd mapa proponer [--todas] [--json]
                               crea el mapa si falta y da, por ficha, las promesas sin nodo con la operación para
                               proponer el nodo (qdd flujo proponer mapa …): la persona lo aprueba en «Para ti»

El mapa se crea y edita como cualquier flujo (qdd flujo crear, qdd flujo modificar) y se ve en la pestaña Flujos.`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		os.Exit(mapaVer(estadoRaiz(), mapaJSON, os.Stdout, os.Stderr))
	},
}

var mapaRevisarCmd = &cobra.Command{
	Use:   "revisar [--json]",
	Short: "Los avisos del mapa: promesas nuevas sin nodo (MAP-01) y citas a promesas que ya no existen (MAP-02)",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		os.Exit(mapaRevisar(estadoRaiz(), mapaJSON, os.Stdout, os.Stderr))
	},
}

var mapaProponerCmd = &cobra.Command{
	Use:   "proponer [--todas] [--json]",
	Short: "Crea el mapa si falta y da, por ficha, las promesas sin nodo con la operación para proponer cada nodo",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		os.Exit(mapaProponer(estadoRaiz(), mapaTodas, mapaJSON, os.Stdout, os.Stderr))
	},
}

func init() {
	mapaCmd.Flags().BoolVar(&mapaJSON, "json", false, "salida JSON")
	mapaRevisarCmd.Flags().BoolVar(&mapaJSON, "json", false, "salida JSON")
	mapaProponerCmd.Flags().BoolVar(&mapaJSON, "json", false, "salida JSON")
	mapaProponerCmd.Flags().BoolVar(&mapaTodas, "todas", false, "también las promesas internas, que no hablan de quien usa el producto")
	mapaCmd.AddCommand(mapaRevisarCmd)
	mapaCmd.AddCommand(mapaProponerCmd)
	rootCmd.AddCommand(mapaCmd)
}

func mapaVer(root string, comoJSON bool, salida, errores io.Writer) int {
	nodos, hay, err := mapa.Nodos(root)
	if err != nil {
		fmt.Fprintf(errores, "[!] el mapa no se puede leer: %v\n", err)
		return 1
	}
	if comoJSON {
		json.NewEncoder(salida).Encode(append([]mapa.Nodo{}, nodos...))
		return 0
	}
	if !hay {
		fmt.Fprintln(salida, "[i] Este proyecto no tiene mapa de funcionalidades: créalo como un flujo con id «mapa» (qdd flujo crear) y cita en «promesas» los invariantes de las fichas (RFC 0035).")
		return 0
	}
	for _, n := range nodos {
		fmt.Fprintf(salida, "%s  %s  (%s)\n", simboloDeNodo(n.Estado), n.Nombre, n.Estado)
		if len(n.Fichas) > 0 {
			fmt.Fprintf(salida, "     fichas: %s\n", strings.Join(n.Fichas, ", "))
		}
	}
	return 0
}

func simboloDeNodo(estado string) string {
	simbolos := map[string]string{mapa.ConPrueba: "✓", mapa.SinPrueba: "·", mapa.SinPromesas: "·", mapa.Desfasado: "!"}
	return simbolos[estado]
}

func mapaRevisar(root string, comoJSON bool, salida, errores io.Writer) int {
	avisos, err := mapa.Revisar(root)
	if err != nil {
		fmt.Fprintf(errores, "[!] el mapa no se puede leer: %v\n", err)
		return 1
	}
	if comoJSON {
		json.NewEncoder(salida).Encode(append([]mapa.Aviso{}, avisos...))
		return 0
	}
	if len(avisos) == 0 {
		fmt.Fprintln(salida, "[✓] El mapa está al día con las promesas de las fichas.")
		return 0
	}
	for _, a := range avisos {
		fmt.Fprintf(salida, "[%s] %s\n", a.Regla, a.Mensaje)
	}
	return 0
}

func mapaProponer(root string, todas, comoJSON bool, salida, errores io.Writer) int {
	creado, err := mapa.Crear(root)
	if err != nil {
		fmt.Fprintf(errores, "[!] el mapa no se puede crear: %v\n", err)
		return 1
	}
	grupos, err := mapa.Proponer(root, todas)
	if err != nil {
		fmt.Fprintf(errores, "[!] el mapa no se puede leer: %v\n", err)
		return 1
	}
	if comoJSON {
		json.NewEncoder(salida).Encode(append([]mapa.Grupo{}, grupos...))
		return 0
	}
	if creado {
		fmt.Fprintf(salida, "[+] Mapa creado en %s, con el nodo «%s»: las funcionalidades cuelgan de él.\n", mapa.Ruta(root), mapa.Inicio)
	}
	if len(grupos) == 0 {
		fmt.Fprintln(salida, "[✓] Todas las promesas que se ven desde afuera ya tienen nodo (con --todas, también las internas).")
		return 0
	}
	fmt.Fprintf(salida, "[i] %d ficha(s) con promesas sin nodo. Por cada funcionalidad, cambia «nombre» por lo que hace, dicho por quien la usa (puedes partir el grupo), y propónla: la persona la aprueba en «Para ti».\n", len(grupos))
	for _, g := range grupos {
		fmt.Fprintf(salida, "\n%s (%s), %d promesa(s):\n", g.Ficha, g.Nombre, len(g.Promesas))
		for _, p := range g.Promesas {
			fmt.Fprintf(salida, "  %s  %s\n", p.Cita, p.Texto)
		}
		fmt.Fprintf(salida, "  qdd flujo proponer mapa '%s'\n", strings.ReplaceAll(g.Operacion, "'", "'\\''"))
	}
	return 0
}
