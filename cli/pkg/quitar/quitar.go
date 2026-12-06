package quitar

import (
	"errors"
	"os"
	"slices"
)

// Rule: Prohibido usar 'else'
// RFC 0026, fase 2: qdd remove quita lo instalado. Lo que tiene su comando se quita con él (desactivar el panel, quitar
// el servicio de qdd remoto); los archivos que QDD dejó sin comando (respaldos .qdd.bak, caché, binarios) se borran
// por las rutas exactas del plan. Los datos de la persona nunca pasan por aquí.

// Herramientas quitan lo que tiene su propio comando; las pruebas dan unas falsas.
type Herramientas struct {
	DesactivarPanel func() ([]string, error)
	QuitarServicio  func() error
}

// Resultado es lo que pasó con una pieza.
type Resultado struct {
	Pieza string
	Hecho []string
	Err   error
}

// piezasDelPanel son las piezas que quita una sola desactivación del panel.
var piezasDelPanel = []string{"Panel de Claude Code", "Barra de Claude Code", "Panel de OpenCode", "Panel en los IDE"}

// QuitarInstalado quita cada pieza instalada del plan y sigue aunque una falle. Los datos los salta.
func QuitarInstalado(plan []Pieza, h Herramientas) []Resultado {
	var out []Resultado
	panelListo := false
	for _, p := range plan {
		if p.Dato {
			continue
		}
		if slices.Contains(piezasDelPanel, p.Nombre) {
			if panelListo {
				continue
			}
			panelListo = true
			hecho, err := h.DesactivarPanel()
			out = append(out, Resultado{Pieza: "Panel de QDD", Hecho: hecho, Err: err})
			continue
		}
		if p.Nombre == "Servicio de qdd remoto" {
			err := h.QuitarServicio()
			out = append(out, Resultado{Pieza: p.Nombre, Hecho: hechoSi(err, "Servicio detenido y borrado."), Err: err})
			continue
		}
		out = append(out, borrar(p))
	}
	return out
}

// borrar quita las rutas exactas de una pieza sin comando propio.
func borrar(p Pieza) Resultado {
	for _, r := range p.Rutas {
		if err := os.RemoveAll(r); err != nil {
			return Resultado{Pieza: p.Nombre, Err: err}
		}
	}
	return Resultado{Pieza: p.Nombre, Hecho: []string{p.Nombre + " borrado."}}
}

func hechoSi(err error, hecho string) []string {
	if err != nil {
		return nil
	}
	return []string{hecho}
}

// HerramientasDeDatos quitan los datos que tienen su propio comando; las pruebas dan unas falsas.
type HerramientasDeDatos struct {
	// QuitarBaul borra cada acceso con qdd baul quitar: su valor sale del llavero o de 1Password.
	QuitarBaul func() error
	// Desemparejar saca el PC del relay y borra las credenciales del teléfono, como qdd remoto desactivar.
	Desemparejar func() error
}

// QuitarDato borra un dato de la persona: primero con su comando, si lo tiene, y después sus rutas. Si el comando
// falla, las rutas quedan para volver a intentarlo.
func QuitarDato(p Pieza, h HerramientasDeDatos) Resultado {
	if !p.Dato {
		return Resultado{Pieza: p.Nombre, Err: errors.New("no es un dato de la persona: sale con qdd remove")}
	}
	antes, conComando := map[string]func() error{"Baúl": h.QuitarBaul, "Credenciales del teléfono": h.Desemparejar}[p.Nombre]
	if conComando && antes == nil {
		return Resultado{Pieza: p.Nombre, Err: errors.New("falta su comando: borrar solo la carpeta dejaría sus valores afuera")}
	}
	if conComando {
		if err := antes(); err != nil {
			return Resultado{Pieza: p.Nombre, Err: err}
		}
	}
	return borrar(p)
}
