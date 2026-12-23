package consola

import (
	"fmt"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/contratos"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// RFC 0032, DATA-02: el audit frena un cambio a un contrato de datos ya entregado y lo anota en la carpeta central; el
// panel lo muestra en «▶ Para ti» con el antes y el ahora, y la persona responde con un clic (qdd consola contrato).

// TipoContrato es la acción de un cambio de contrato que espera a la persona.
const TipoContrato = "contrato"

const prefijoContrato = "contrato:"

// VistaContrato es lo que el panel muestra de un cambio de contrato.
type VistaContrato struct {
	Ficha      string   `json:"ficha"`
	Superficie string   `json:"superficie"`
	Archivo    string   `json:"archivo"`
	Antes      []string `json:"antes"`
	Ahora      []string `json:"ahora"`
}

func accionesDeContratos(root string) []Accion {
	home, err := blueprints.Home()
	if err != nil {
		return nil
	}
	var out []Accion
	for _, r := range contratos.Pendientes(home, comprension.ClaveDelRepositorio(root)) {
		out = append(out, Accion{
			ID: prefijoContrato + r.Huella, Tipo: TipoContrato, Carpeta: r.Carpeta, DePersona: true,
			Etiqueta: etiquetaDeContrato(r), Detalle: r.Archivo,
			Contrato: &VistaContrato{Ficha: r.Ficha, Superficie: r.Superficie, Archivo: r.Archivo, Antes: r.Antes, Ahora: r.Ahora},
		})
	}
	return out
}

// etiquetaDeContrato: la pregunta del panel. Una promesa es de la ficha, no de un contrato de datos.
func etiquetaDeContrato(r contratos.Registro) string {
	if r.Tipo == modules.TipoPromesa {
		return "¿La ficha «" + r.Ficha + "» ahora promete esto? «" + r.Superficie + "»"
	}
	return "¿El contrato de «" + r.Superficie + "» ahora espera esto?"
}

// ResponderContrato registra el sí o el no de la persona sobre un cambio de contrato y devuelve el mensaje para la IA.
func ResponderContrato(root, id, eleccion, dispositivo string, now time.Time) (contratos.Registro, string, error) {
	if eleccion != "si" && eleccion != "no" {
		return contratos.Registro{}, "", fmt.Errorf("un cambio de contrato se responde con «si» o «no» (no %q)", eleccion)
	}
	home, err := blueprints.Home()
	if err != nil {
		return contratos.Registro{}, "", err
	}
	return contratos.Responder(home, comprension.ClaveDelRepositorio(root), strings.TrimPrefix(id, prefijoContrato), eleccion == "si", dispositivo, now)
}
