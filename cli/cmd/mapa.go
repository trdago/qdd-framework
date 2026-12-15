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

var mapaJSON bool

var mapaCmd = &cobra.Command{
	Use:   "mapa [--json]",
	Short: "El mapa de funcionalidades: qué hace el producto visto por el usuario, enlazado a las promesas de las fichas",
	Long: `El mapa de funcionalidades (RFC 0035) es el flujo .qdd/project/flujos/mapa.yaml: cada nodo es una funcionalidad
dicha como la vive quien usa el producto y cita en «promesas» los invariantes de las fichas que la cumplen (ficha#id).
De ellas se calcula su estado (con prueba, sin prueba, desfasado), las fichas y las rutas donde vive.

  qdd mapa [--json]            cada funcionalidad con su estado, sus fichas y sus promesas
  qdd mapa revisar [--json]    MAP-01 (promesa nueva sin nodo) y MAP-02 (nodo que cita una promesa que ya no existe)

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

func init() {
	mapaCmd.Flags().BoolVar(&mapaJSON, "json", false, "salida JSON")
	mapaRevisarCmd.Flags().BoolVar(&mapaJSON, "json", false, "salida JSON")
	mapaCmd.AddCommand(mapaRevisarCmd)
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
