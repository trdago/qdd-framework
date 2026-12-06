package consola

import (
	"fmt"
	"slices"
	"strings"
)

// Rule: Prohibido usar 'else'
// RFC 0006 §3.9: el orden de los pedidos. Un pedido puede esperar a otros (Despues): el panel lo muestra justo después
// de lo que espera y no lo deja ejecutar hasta que eso quede hecho (FND-080). Sin dependencias, el orden es el de la
// cola, como siempre.

// EstadoEspera es el estado que el panel ve en un pedido pendiente (o con falla) que espera a otro que no está hecho.
// No se guarda en la cola: se calcula al leerla.
const EstadoEspera = "espera"

// Orden dice a qué pedidos de la cola espera uno nuevo (Despues) y cuáles lo esperan a él (Antes), por id o por tecla.
type Orden struct {
	Despues []string
	Antes   []string
	// Tarea es la tarea del estado que el pedido extiende (sin ella, la tarea en curso): si sigue cambiando después
	// de un mensaje de la persona, el pedido sale del panel hasta que se pide de nuevo.
	Tarea string
	// Etapa: el pedido extiende solo esa celda de la tarea (el 🔑 de una aprobación, FND-348); solo ella lo retira.
	Etapa string
	// DeNuevo: lo pide aunque ya se haya hecho hace poco o esté abierto con otro texto (seguro, pedidos_seguro.go).
	DeNuevo bool
	// DePersona: solo la persona lo puede confirmar; el modo goal no lo lanza (el permiso de un token, RFC 0023).
	DePersona bool
	// Reemplaza: id o tecla de un pedido que falló o sigue pendiente; el nuevo toma su lugar en la cadena (MEJ-072).
	Reemplaza string
	// Reactiva: lo pide alguien a propósito (CLI o tool), así que el mismo que falló vuelve a pendiente (FND-317). Un
	// ciclo automático no la usa: con el modo goal repetiría un fallo sin fin.
	Reactiva bool
}

func (o Orden) vacio() bool {
	return len(o.Despues) == 0 && len(o.Antes) == 0
}

// enOrden devuelve la cola con cada pedido después de lo que espera. Recorre la cola en su orden y, antes de cada
// pedido, pone lo que espera (en el orden de la cola): lo que va antes sube justo antes de lo que lo espera. Una
// dependencia que no está en la cola no cuenta, y un ciclo (una cola editada a mano) no pierde pedidos.
func enOrden(cola []Pedido) []Pedido {
	porID := map[string]int{}
	for i, p := range cola {
		porID[p.ID] = i
	}
	out := make([]Pedido, 0, len(cola))
	puesto, visitando := map[string]bool{}, map[string]bool{}
	var poner func(i int)
	poner = func(i int) {
		p := cola[i]
		if puesto[p.ID] || visitando[p.ID] {
			return
		}
		visitando[p.ID] = true
		for _, d := range p.Despues {
			if j, ok := porID[d]; ok {
				poner(j)
			}
		}
		puesto[p.ID] = true
		out = append(out, p)
	}
	for i := range cola {
		poner(i)
	}
	return out
}

// esperaA devuelve las teclas (o #id) de lo que el pedido espera y todavía no está hecho.
func esperaA(p Pedido, cola []Pedido) []string {
	var faltan []string
	for _, d := range p.Despues {
		for _, q := range cola {
			if q.ID == d && q.Estado != EstadoHecho {
				faltan = append(faltan, nombreDe(q))
			}
		}
	}
	for _, d := range p.Descartados {
		faltan = append(faltan, d.Nombre+" ("+salidaDe(d)+")")
	}
	return faltan
}

func salidaDe(d Descartado) string {
	if d.Retirado {
		return "retirado"
	}
	return "descartado"
}

func nombreDe(p Pedido) string {
	if p.Tecla != "" {
		return p.Tecla
	}
	return "#" + p.ID
}

func errEspera(id string, faltan []string) error {
	return fmt.Errorf("el pedido %s espera a [%s]: ejecuta eso primero", id, strings.Join(faltan, "] ["))
}

// esperados son los ids que espera algún pedido abierto: un hecho esperado no se va de la cola, así lo que lo espera
// sabe que puede correr.
func esperados(cola []Pedido) map[string]bool {
	out := map[string]bool{}
	for _, p := range cola {
		if !p.Abierto() {
			continue
		}
		for _, d := range p.Despues {
			out[d] = true
		}
	}
	return out
}

// sinCumplidas quita de despues las teclas de pedidos que ya terminaron bien (FND-196): en modo goal un pedido se
// confirma en segundos y su tecla queda libre, así que quien lo espera llega tarde. Una tecla de un pedido abierto o un id
// siguen como están, y una tecla que nadie tuvo sigue siendo un error.
func sinCumplidas(cola []Pedido, hechos []hechoAnotado, despues []string) []string {
	var out []string
	for _, ref := range despues {
		if teclaCumplida(cola, hechos, strings.TrimSpace(ref)) {
			continue
		}
		out = append(out, ref)
	}
	return out
}

func teclaCumplida(cola []Pedido, hechos []hechoAnotado, ref string) bool {
	if _, err := resolver(cola, ref); err == nil {
		return false
	}
	for _, p := range cola {
		if p.Estado == EstadoHecho && p.Tecla == ref {
			return true
		}
	}
	for _, h := range hechos {
		if h.Tecla == ref {
			return true
		}
	}
	return false
}

// resolver convierte una referencia (id o tecla de un pedido abierto) en el id del pedido.
func resolver(cola []Pedido, ref string) (int, error) {
	ref = strings.TrimSpace(ref)
	for i, p := range cola {
		if p.ID == ref {
			return i, nil
		}
	}
	for i, p := range cola {
		if p.Abierto() && p.Tecla == ref {
			return i, nil
		}
	}
	return -1, fmt.Errorf("no hay un pedido '%s' en la cola (usa su id o su tecla: qdd consola pedidos)", ref)
}

// ordenar agrega a la cola las dependencias de orden del pedido en la posición i. Lo que va Antes tiene que poder
// esperar: no puede estar ejecutándose ni hecho. Si queda un ciclo, se rechaza.
func ordenar(cola []Pedido, i int, orden Orden) error {
	for _, ref := range orden.Despues {
		j, err := resolver(cola, ref)
		if err != nil {
			return err
		}
		if j == i {
			return fmt.Errorf("el pedido %s no puede esperarse a sí mismo", cola[i].ID)
		}
		cola[i].Despues = agregarUno(cola[i].Despues, cola[j].ID)
	}
	for _, ref := range orden.Antes {
		j, err := resolver(cola, ref)
		if err != nil {
			return err
		}
		if j == i {
			return fmt.Errorf("el pedido %s no puede ir antes de sí mismo", cola[i].ID)
		}
		// Uno armado sigue armado: su bucle mira cada CadaEspera lo que espera, y esperar uno más no cambia lo que la
		// persona confirmó (MEJ-072).
		if !cola[j].Ejecutable() && cola[j].Estado != EstadoArmado {
			return fmt.Errorf("no puede ir antes del pedido %s: %v", cola[j].ID, errNoEjecutable(cola[j].ID, cola[j].Estado))
		}
		cola[j].Despues = agregarUno(cola[j].Despues, cola[i].ID)
	}
	if ciclo(cola) {
		return fmt.Errorf("ese orden deja pedidos esperándose entre sí: revisa --despues y --antes")
	}
	return nil
}

func agregarUno(lista []string, id string) []string {
	for _, x := range lista {
		if x == id {
			return lista
		}
	}
	return append(append([]string{}, lista...), id)
}

// ciclo dice si algún pedido termina esperándose a sí mismo.
func ciclo(cola []Pedido) bool {
	porID := map[string]Pedido{}
	for _, p := range cola {
		porID[p.ID] = p
	}
	estado := map[string]int{} // 1 visitando, 2 listo
	var visitar func(id string) bool
	visitar = func(id string) bool {
		if estado[id] == 1 {
			return true
		}
		if estado[id] == 2 {
			return false
		}
		estado[id] = 1
		for _, d := range porID[id].Despues {
			if _, ok := porID[d]; ok && visitar(d) {
				return true
			}
		}
		estado[id] = 2
		return false
	}
	for _, p := range cola {
		if visitar(p.ID) {
			return true
		}
	}
	return false
}

// Descartado es un pedido que otro esperaba y se descartó (FND-213): con qué tecla y motivo lo vio la persona, y su
// comando y carpeta, para reconocerlo si la IA lo pide de nuevo.
type Descartado struct {
	Nombre  string `json:"nombre"`
	Motivo  string `json:"motivo"`
	Comando string `json:"comando"`
	Carpeta string `json:"carpeta"`
	// Retirado: salió porque su tarea siguió cambiando (FND-354), no porque alguien lo descartó.
	Retirado bool `json:"retirado,omitempty"`
}

// sinDependencia quita id de lo que esperan los demás.
func sinDependencia(cola []Pedido, id string) []Pedido {
	for i := range cola {
		resto := cola[i].Despues[:0:0]
		for _, d := range cola[i].Despues {
			if d != id {
				resto = append(resto, d)
			}
		}
		cola[i].Despues = resto
		if len(resto) == 0 {
			cola[i].Despues = nil
		}
	}
	return cola
}

// bloquearDependientes: lo que esperaba a un pedido descartado no queda libre (FND-213). Un despliegue que esperaba un
// push descartado correría desde el código viejo. Queda bloqueado, con el motivo a la vista, hasta que la IA lo pida de
// nuevo o pida de nuevo lo descartado; uno ya confirmado (armado) deja de esperar.
func bloquearDependientes(cola []Pedido, d Pedido) []Pedido {
	marca := Descartado{Nombre: nombreDe(d), Motivo: d.Motivo, Comando: d.Comando, Carpeta: d.Carpeta}
	if d.Estado == EstadoRetirado {
		// Su tecla ya puede ser de otro pedido: se nombra por su id, que no se repite (FND-354).
		marca.Nombre, marca.Retirado = "#"+d.ID, true
	}
	for i := range cola {
		if !slices.Contains(cola[i].Despues, d.ID) || !cola[i].Abierto() {
			continue
		}
		cola[i].Descartados = append(cola[i].Descartados, marca)
		if cola[i].Estado == EstadoArmado {
			cola[i] = desarmado(cola[i], "Dejó de esperar: "+bloqueoDe(cola[i])+".")
		}
	}
	return sinDependencia(cola, d.ID)
}

// bloqueoDe dice por qué un pedido no se confirma: lo que esperaba se descartó.
func bloqueoDe(p Pedido) string {
	var nombres []string
	retirados := true
	for _, d := range p.Descartados {
		nombres = append(nombres, d.Nombre+" «"+d.Motivo+"»")
		retirados = retirados && d.Retirado
	}
	salio := "que se descartó"
	if retirados {
		salio = "que se retiró porque su tarea siguió cambiando"
	}
	return "esperaba a " + strings.Join(nombres, ", ") + ", " + salio + ": la IA tiene que pedirlo de nuevo o descartarlo"
}

// bloquearPorRetirados: lo que esperaba a un pedido retirado queda bloqueado como si se hubiera descartado (FND-354).
// Antes lo seguía esperando, nombrado por una tecla que ya podía ser de otro pedido; pedido de nuevo, se reengancha.
func bloquearPorRetirados(cola []Pedido) []Pedido {
	esperado := esperados(cola)
	for _, p := range slices.Clone(cola) {
		if p.Estado != EstadoRetirado || !esperado[p.ID] {
			continue
		}
		cola = bloquearDependientes(cola, p)
	}
	return cola
}

// sinBloqueo: la IA pidió de nuevo un pedido bloqueado, sabiendo que lo que esperaba se descartó; vuelve a poder correr.
func sinBloqueo(cola []Pedido, id string) []Pedido {
	for i := range cola {
		if cola[i].ID == id {
			cola[i].Descartados = nil
		}
	}
	return cola
}

// sinReemplazado saca de la cola el pedido que el nuevo reemplaza (MEJ-072) y lo devuelve, para que el nuevo herede
// su tecla y lo que esperaba. Solo uno que falló o sigue pendiente: uno armado o en curso ya tiene el «s  Sí» de la
// persona.
func sinReemplazado(cola []Pedido, ref string) ([]Pedido, Pedido, error) {
	if strings.TrimSpace(ref) == "" {
		return cola, Pedido{}, nil
	}
	i, err := resolver(cola, ref)
	if err != nil {
		return nil, Pedido{}, err
	}
	viejo := cola[i]
	if !viejo.Ejecutable() {
		return nil, Pedido{}, fmt.Errorf("no se puede reemplazar: %v", errNoEjecutable(viejo.ID, viejo.Estado))
	}
	return append(append([]Pedido{}, cola[:i]...), cola[i+1:]...), viejo, nil
}

// heredarEsperas: lo que esperaba al pedido viejo pasa a esperar al nuevo.
func heredarEsperas(cola []Pedido, viejo, nuevo string) []Pedido {
	for i := range cola {
		for j, d := range cola[i].Despues {
			if d == viejo {
				cola[i].Despues[j] = nuevo
			}
		}
	}
	return cola
}

// reenganchar: la IA pidió de nuevo lo que se había descartado (el mismo comando en la misma carpeta); los que lo
// esperaban vuelven a esperar al nuevo.
func reenganchar(cola []Pedido, nuevo Pedido) []Pedido {
	for i := range cola {
		resto := cola[i].Descartados[:0:0]
		for _, d := range cola[i].Descartados {
			if d.Comando == nuevo.Comando && d.Carpeta == nuevo.Carpeta && cola[i].ID != nuevo.ID {
				cola[i].Despues = append(cola[i].Despues, nuevo.ID)
				continue
			}
			resto = append(resto, d)
		}
		cola[i].Descartados = resto
		if len(resto) == 0 {
			cola[i].Descartados = nil
		}
	}
	return cola
}

// reactivado: pedido de nuevo, el que falló vuelve a pendiente sin su resultado ni su «s  Sí» (FND-317).
func reactivado(cola []Pedido, id string, reactiva bool) []Pedido {
	i := indiceID(cola, id)
	if !reactiva || i < 0 || cola[i].Estado != EstadoFallo {
		return cola
	}
	p := &cola[i]
	p.Estado, p.Codigo, p.Salida, p.Inicio, p.Fin = EstadoPendiente, 0, "", nil, nil
	p.Confirmado, p.Sesion, p.Avisado, p.Huella = nil, "", false, ""
	p.ArmadoEn, p.Proximo, p.Intentos, p.Aviso, p.AvisoEn = nil, nil, 0, "", nil
	return cola
}
