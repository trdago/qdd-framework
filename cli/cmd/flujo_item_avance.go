package cmd

import (
	"fmt"
	"time"

	"github.com/qdd-framework/qdd/pkg/flujo"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// Fase 2 de MEJ-039: ver en vivo la corrida de qdd-human sobre el nodo. Un paso no es un cambio del flujo: no pasa por
// Editar ni por el historial; queda en la carpeta de trabajo y la marca final de la prueba lo borra.

var (
	flujoPaso    string
	flujoCaptura string
)

var flujoItemAvanceCmd = &cobra.Command{
	Use:   "avance <flujo> <nodo> <item> --paso <texto> [--captura <ruta>]",
	Short: "Muestra en vivo, sobre el nodo, el paso en curso de una prueba que corre (qdd-human); la marca final lo quita",
	Long: "Mientras corre una prueba de qdd-human, anota cada paso con --paso (y la captura de ese paso con --captura, una " +
		"ruta dentro del proyecto). El nodo lo dibuja «▶ <item> <paso>» y el panel lo ve en menos de un segundo. No toca el " +
		"flujo versionado. qdd flujo item marcar lo quita; sin noticias por 10 minutos se ve «⏸ … sin noticias».",
	Args: cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		if err := flujo.AnotarAvance(estadoRaiz(), args[0], args[1], args[2], flujoPaso, flujoCaptura, time.Now()); err != nil {
			salirCon("%v", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "▶ %s %s %s: %s\n", args[0], args[1], args[2], flujoPaso)
	},
}

func init() {
	flujoItemAvanceCmd.Flags().StringVar(&flujoPaso, "paso", "", "Qué está haciendo la prueba ahora, en una línea")
	flujoItemAvanceCmd.Flags().StringVar(&flujoCaptura, "captura", "", "La captura de este paso, dentro del proyecto")
	flujoItemCmd.AddCommand(flujoItemAvanceCmd)
}
