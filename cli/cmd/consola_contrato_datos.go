package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/contratos"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// qdd consola contrato (RFC 0032, DATA-02): el botón del panel con el que la persona aprueba o rechaza un cambio a un
// contrato de datos ya entregado. La IA no lo corre: la puerta persona se lo rechaza (pkg/puertas).

var consolaContratoCmd = &cobra.Command{
	Use:   "contrato <contrato:huella> <si|no>",
	Short: "Un botón del panel: la persona aprueba o rechaza un cambio a un contrato de datos",
	Long: `Lo corre el panel cuando la persona responde «¿El contrato ahora espera esto?» (RFC 0032): «si» deja pasar ese
cambio exacto en el próximo qdd audit; «no» lo deja rechazado. Imprime en JSON el estado y el mensaje que el panel le
pasa a la IA. La IA no lo corre: un contrato entregado lo aprueba solo la persona.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		os.Exit(contratoEnPanel(estadoRaiz(), args[0], args[1], os.Stdout, os.Stderr))
	},
}

func init() {
	consolaCmd.AddCommand(consolaContratoCmd)
}

func contratoEnPanel(root, id, eleccion string, salida, errores io.Writer) int {
	r, mensaje, err := consola.ResponderContrato(root, id, eleccion, contratos.DispositivoPanel, time.Now())
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	datos, err := json.Marshal(struct {
		Estado  string `json:"estado"`
		Mensaje string `json:"mensaje"`
	}{r.Estado, mensaje})
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	fmt.Fprintln(salida, string(datos))
	return 0
}
