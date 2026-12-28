package cmd

import (
	"os"
	"path/filepath"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// MEJ-115: la carpeta de un aporte vive fuera de todo proyecto. «qdd blueprint certify <carpeta>» no necesita uno, así
// que corre ahí; con un id sí lo necesita, y el gatekeeper dice cómo seguir.

// sinProyectoQueExigir: el comando corre sin proyecto QDD. Hoy, certify con la carpeta de un aporte y qdd mutantes
// con --comando (no lee fichas; RFC 0031).
func sinProyectoQueExigir(cmd *cobra.Command, args []string) bool {
	if cmd == terminalCmd {
		return true
	}
	if cmd == mutantesCmd {
		return mutantesOpc.comando != ""
	}
	if cmd != blueprintCertifyCmd || len(args) == 0 {
		return false
	}
	_, err := os.Stat(filepath.Join(args[0], blueprints.ManifestName))
	return err == nil
}

// pistaDelGatekeeper es lo que se agrega al bloqueo cuando el comando tiene otra forma de correr.
func pistaDelGatekeeper(cmd *cobra.Command) string {
	if cmd == mutantesCmd {
		return "[i] Sin QDD no hay fichas de donde sacar las pruebas: pásale el comando y mide igual, qdd mutantes --comando \"<pruebas>\"."
	}
	if cmd != blueprintCertifyCmd {
		return ""
	}
	return "[i] Con un id, qdd blueprint certify se corre desde el proyecto. Desde la carpeta del aporte, pásale la carpeta: qdd blueprint certify <carpeta> (o «.»)."
}
