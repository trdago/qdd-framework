package consola

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/comprension"
)

// Rule: Prohibido usar 'else'
// Preguntas antes de integrar (RFC 0028, fase 2): un pedido que integra un PR con preguntas preparadas no se confirma
// hasta que la persona lee el relato y las responde. El bloqueo está en aceptar, por donde pasan el panel, el modo goal
// y el teléfono, y en mergear-pr, por si el pedido ya estaba armado.

// ResponderLeido es la «respuesta» con la que la persona dice que leyó el relato.
const ResponderLeido = "leido"

// ResponderOtra es el botón «↻ Otra oportunidad» de un punto sin entender.
const ResponderOtra = "otra"

// PRDeMerge es el PR que integra un comando de pedido (el primero que nombra), o 0.
func PRDeMerge(comando string) int {
	m := reMergeaEnComando.FindStringSubmatch(comando)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// registroDeMerge es el registro de las preguntas del PR que integra el comando; false si no integra uno o no tiene.
func registroDeMerge(root, comando string) (comprension.Registro, bool) {
	n := PRDeMerge(comando)
	if n == 0 {
		return comprension.Registro{}, false
	}
	home, err := blueprints.Home()
	if err != nil {
		return comprension.Registro{}, false
	}
	r, err := comprension.Cargar(home, comprension.ClaveDelRepositorio(root), n)
	return r, err == nil
}

// faltaEntender dice por qué un pedido no se puede integrar todavía ("" si puede).
func faltaEntender(root, comando string) string {
	r, ok := registroDeMerge(root, comando)
	if !ok || r.Entendido() {
		return ""
	}
	return bloqueoComprension(r)
}

func bloqueoComprension(r comprension.Registro) string {
	p := r.Paso()
	if p.Tipo == comprension.PasoSinEntender && r.OtraPedida != nil {
		return fmt.Sprintf("Antes de integrar #%d: la IA te explica el punto %d y prepara preguntas nuevas", r.Banco.PR, p.Punto+1)
	}
	if p.Tipo == comprension.PasoSinEntender {
		return fmt.Sprintf("Antes de integrar #%d: el punto %d quedó sin entender; «↻ Otra oportunidad» le pide a la IA que te lo explique con preguntas nuevas", r.Banco.PR, p.Punto+1)
	}
	if len(r.Banco.Puntos) == 1 {
		return fmt.Sprintf("Antes de integrar #%d: responde su tarjeta (%s)", r.Banco.PR, r.Constancia())
	}
	return fmt.Sprintf("Antes de integrar #%d: responde sus %d preguntas (%s)", r.Banco.PR, len(r.Banco.Puntos), r.Constancia())
}

// ResponderComprension aplica lo que la persona eligió en el panel o en el teléfono para el pedido id («pedido:N»):
// ResponderLeido o el índice de una alternativa. Devuelve lo que se muestra después.
func ResponderComprension(root, id, eleccion, dispositivo string, now time.Time) (comprension.Vista, error) {
	p, ok := pedidoPorID(root, strings.TrimPrefix(id, prefijoPedido))
	if !ok {
		return comprension.Vista{}, fmt.Errorf("no hay un pedido '%s' en la cola", id)
	}
	r, ok := registroDeMerge(root, p.Comando)
	if !ok {
		return comprension.Vista{}, fmt.Errorf("el pedido %s no integra un PR con preguntas preparadas", id)
	}
	if err := aplicarEleccion(&r, eleccion, dispositivo, now); err != nil {
		return comprension.Vista{}, err
	}
	home, err := blueprints.Home()
	if err != nil {
		return comprension.Vista{}, err
	}
	return r.Vista(), comprension.Guardar(home, r)
}

// OtraOportunidad: la persona, con un punto sin entender, toca «↻ Otra oportunidad» en el panel o el teléfono. Queda
// anotado y devuelve la vista y el mensaje que el panel le pasa a la IA (la persona, 2026-12-07).
func OtraOportunidad(root, id, dispositivo string, now time.Time) (comprension.Vista, string, error) {
	p, ok := pedidoPorID(root, strings.TrimPrefix(id, prefijoPedido))
	if !ok {
		return comprension.Vista{}, "", fmt.Errorf("no hay un pedido '%s' en la cola", id)
	}
	r, ok := registroDeMerge(root, p.Comando)
	if !ok {
		return comprension.Vista{}, "", fmt.Errorf("el pedido %s no integra un PR con preguntas preparadas", id)
	}
	mensaje, err := comprension.PedirOtraOportunidad(&r, dispositivo, now)
	if err != nil {
		return comprension.Vista{}, "", err
	}
	home, err := blueprints.Home()
	if err != nil {
		return comprension.Vista{}, "", err
	}
	return r.Vista(), mensaje, comprension.Guardar(home, r)
}

func aplicarEleccion(r *comprension.Registro, eleccion, dispositivo string, now time.Time) error {
	if eleccion == ResponderLeido {
		return comprension.LeerRelato(r, dispositivo, now)
	}
	n, err := strconv.Atoi(eleccion)
	if err != nil {
		return errors.New("se elige «leido» o el número de una alternativa")
	}
	_, err = comprension.Responder(r, n, dispositivo, now)
	return err
}

func pedidoPorID(root, id string) (Pedido, bool) {
	for _, p := range Pedidos(root) {
		if p.ID == id {
			return p, true
		}
	}
	return Pedido{}, false
}

// conComprension agrega al pedido del panel lo que la persona tiene que leer y responder, y le quita la tecla mientras
// falte.
func conComprension(root string, a *Accion, p Pedido) {
	r, ok := registroDeMerge(root, p.Comando)
	if !ok {
		return
	}
	v := r.Vista()
	a.Comprension = &v
	if !p.Ejecutable() || r.Entendido() {
		return
	}
	a.Tecla, a.Bloqueo = "", bloqueoComprension(r)
}

// cuerpoDelMerge es el mensaje del commit de merge: el relato y la constancia viajan con el código (RFC 0028).
func cuerpoDelMerge(r comprension.Registro) string {
	return comprension.RelatoMarkdown(r.Banco.Relato) + "\n" + r.Constancia() + "\n"
}
