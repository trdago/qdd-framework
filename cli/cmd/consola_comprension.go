package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// qdd consola comprension (RFC 0028, fase 2): el botón del panel con el que la persona lee el relato de un merge y
// responde sus preguntas. La IA no lo corre: la puerta persona lo rechaza (pkg/puertas).

var consolaComprensionCmd = &cobra.Command{
	Use:   "comprension <pedido:id> <leido|alternativa>",
	Short: "Un botón del panel: la persona leyó el relato de un merge o eligió una alternativa (0 a 3)",
	Long: `Lo corre el panel cuando la persona toca un botón de las preguntas antes de integrar (RFC 0028): «leido» después
del relato, o el número de la alternativa elegida. Imprime en JSON lo que se muestra después: la explicación de la
respuesta y la pregunta que sigue, sin su correcta. La IA no lo corre: las responde solo la persona.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		os.Exit(comprensionEnPanel(estadoRaiz(), args[0], args[1], os.Stdout, os.Stderr))
	},
}

func init() {
	consolaCmd.AddCommand(consolaComprensionCmd)
}

func comprensionEnPanel(root, id, eleccion string, salida, errores io.Writer) int {
	vista, err := consola.ResponderComprension(root, id, eleccion, comprension.DispositivoPanel, time.Now())
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	datos, err := json.Marshal(vista)
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	fmt.Fprintln(salida, string(datos))
	return 0
}
