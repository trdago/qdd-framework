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
	Use:   "comprension <pedido:id> <leido|alternativa|otra>",
	Short: "Un botón del panel: la persona leyó el relato de un merge o eligió una alternativa (0 a 3)",
	Long: `Lo corre el panel cuando la persona toca un botón de las preguntas antes de integrar (RFC 0028): «leido» después
del relato, el número de la alternativa elegida, u «otra» con un punto sin entender («↻ Otra oportunidad»: la IA se lo
explica y prepara preguntas nuevas). Imprime en JSON lo que se muestra después: la explicación de la respuesta y la
pregunta que sigue, sin su correcta; con «otra», además el mensaje para la IA. La IA no lo corre: las responde solo
la persona.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		os.Exit(comprensionEnPanel(estadoRaiz(), args[0], args[1], os.Stdout, os.Stderr))
	},
}

func init() {
	consolaCmd.AddCommand(consolaComprensionCmd)
}

// conMensaje es la vista con lo que el panel le pasa a la IA después de «↻ Otra oportunidad».
type conMensaje struct {
	comprension.Vista
	Mensaje string `json:"mensaje,omitempty"`
}

func comprensionEnPanel(root, id, eleccion string, salida, errores io.Writer) int {
	vista, mensaje, err := eleccionEnPanel(root, id, eleccion)
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	datos, err := json.Marshal(conMensaje{Vista: vista, Mensaje: mensaje})
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	fmt.Fprintln(salida, string(datos))
	return 0
}

func eleccionEnPanel(root, id, eleccion string) (comprension.Vista, string, error) {
	if eleccion == consola.ResponderOtra {
		return consola.OtraOportunidad(root, id, comprension.DispositivoPanel, time.Now())
	}
	vista, err := consola.ResponderComprension(root, id, eleccion, comprension.DispositivoPanel, time.Now())
	return vista, "", err
}
