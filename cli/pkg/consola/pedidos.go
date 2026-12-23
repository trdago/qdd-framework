package consola

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/candado"
	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'
// RFC 0006 §3.9: comandos pedidos por la IA. Cuando un comando lo tiene que ejecutar la persona (la IA no tiene
// permiso, o el comando publica algo), la IA lo deja en la cola del proyecto y el panel lo ofrece como un botón.
// Solo corre después de «s  Sí» en el panel, que muestra el comando exacto y su carpeta (consola-claude-code).
// La cola vive en la carpeta central de QDD, no en el proyecto: es de esta máquina y no se versiona.
//
// Un pedido pasa por pendiente → ejecutando → hecho o fallo. Solo uno pendiente o con fallo se puede ejecutar: uno
// aceptado no vuelve a correr (FND-070). Cada pedido guarda su tecla desde que se pide (FND-071). Uno que espera a
// otros (Despues) se muestra después de ellos y no corre hasta que estén hechos (FND-080, orden.go).

const (
	TipoPedido = "pedido"

	// MaxPedidos es el tope de pedidos abiertos (no hechos): una tecla por pedido en el panel.
	MaxPedidos = 9
	// MaxMotivo es el tope del motivo que se lee en el panel: un resumen estilo chat (pedido del usuario, 2026-10-31).
	MaxMotivo = 60

	EstadoPendiente  = "pendiente"
	EstadoEjecutando = "ejecutando"
	EstadoHecho      = "hecho"
	EstadoFallo      = "fallo"
	// EstadoRetirado: la tarea que el pedido extiende siguió cambiando después de un mensaje de la persona; sale de
	// «▶ Para ti» hasta que la IA lo pide de nuevo (pedido del usuario, 2026-10-31).
	EstadoRetirado = "retirado"
	// EstadoArmado: la persona ya lo confirmó y el comando dijo «todavía no» (o espera a otro pedido): el proceso de qdd
	// que lo corre lo reintenta solo (armado.go, pedido del usuario, 2026-11-01).
	EstadoArmado = "armado"

	// VidaHecho es cuánto se sigue viendo, en gris, un pedido hecho.
	VidaHecho = 30 * time.Minute
	// TopeEjecucion es cuánto puede estar ejecutándose un pedido antes de darlo por cortado.
	TopeEjecucion = 15 * time.Minute
	// VidaRetirado es cuánto queda en la cola un pedido retirado, por si la IA lo pide de nuevo.
	VidaRetirado = 24 * time.Hour

	// CodigoTodaviaNo (EX_TEMPFAIL) es la salida de un comando cuya condición todavía no se cumple (falta un tag, un
	// merge): no cuenta como falla (FND-082). Lanzado desde el panel, el pedido queda armado y se reintenta solo.
	CodigoTodaviaNo = 75

	prefijoPedido = "pedido:"
	lineasSalida  = 4
)

// TeclasPedidos son las teclas de los pedidos en el panel: no usan las de otros botones (1…9 fichas, k modo goal, m mejoras, c revisar,
// u auditar, s y n confirmar, x descartar).
var TeclasPedidos = []string{"a", "b", "d", "e", "f", "g", "h", "i", "j"}

// Pedido es un comando que la IA deja para que la persona lo ejecute desde el panel.
type Pedido struct {
	ID      string     `json:"id"`
	Comando string     `json:"comando"`
	Motivo  string     `json:"motivo"`
	Carpeta string     `json:"carpeta"`
	Creado  time.Time  `json:"creado"`
	Tecla   string     `json:"tecla,omitempty"`
	Estado  string     `json:"estado,omitempty"` // vacío en una cola de qdd 2.6.0 = pendiente
	Inicio  *time.Time `json:"inicio,omitempty"`
	Fin     *time.Time `json:"fin,omitempty"`
	Codigo  int        `json:"codigo,omitempty"`
	Salida  string     `json:"salida,omitempty"`  // últimas líneas de la salida
	Despues []string   `json:"despues,omitempty"` // ids de los pedidos que tienen que quedar hechos antes
	// Descartados son los pedidos que este esperaba y se descartaron (FND-213): hasta que la IA lo pida de nuevo, o pida
	// de nuevo lo descartado, no se confirma ni corre.
	Descartados []Descartado `json:"descartados,omitempty"`
	Aviso       string       `json:"aviso,omitempty"` // «todavía no»: lo que dijo la última vez que salió con CodigoTodaviaNo
	AvisoEn     *time.Time   `json:"aviso_en,omitempty"`
	// PID es el qdd que lo ejecuta y Hijo, el comando; si los dos murieron sin anotar el resultado (un
	// /reload-plugins, una terminal cerrada), el pedido se cortó (FND-089).
	PID  int `json:"pid,omitempty"`
	Hijo int `json:"hijo,omitempty"`
	// Tarea es la tarea del estado que el pedido extiende, y Huella cómo estaba en el último mensaje de la persona: si
	// cambia después, la persona siguió trabajando en vez de ejecutarlo y el pedido se retira.
	Tarea  string `json:"tarea,omitempty"`
	Huella string `json:"huella,omitempty"`
	// Etapa: el pedido extiende solo esa celda de la tarea, y solo ella lo retira (el 🔑 de una aprobación, FND-348).
	Etapa string `json:"etapa,omitempty"`
	// Confirmado es cuándo la persona le dio «s  Sí». Uno confirmado que vuelve a pendiente (dejó de esperar, o salió
	// con «todavía no») no se retira: la persona no siguió trabajando en vez de ejecutarlo (FND-178).
	Confirmado *time.Time `json:"confirmado,omitempty"`
	// Armado (armado.go): desde cuándo espera con la intención de la persona, cuándo vuelve a intentarlo y cuántas
	// veces corrió.
	ArmadoEn *time.Time `json:"armado_en,omitempty"`
	Proximo  *time.Time `json:"proximo,omitempty"`
	Intentos int        `json:"intentos,omitempty"`
	// Pidio es la sesión de la IA que lo dejó en el panel: si se retira, a ella se le avisa (RFC 0017).
	Pidio string `json:"pidio,omitempty"`
	// Sesion es la sesión de Claude Code que lo confirmó y Avisado, que ya recibió su resultado (aviso.go).
	Sesion  string `json:"sesion,omitempty"`
	Avisado bool   `json:"avisado,omitempty"`
	// PR es el pull request que ofrece un pedido opcional de qdd (prs.go); 0 en uno de la IA.
	PR int `json:"pr,omitempty"`
	// Version es la versión de qdd que ofrece un pedido opcional (version_nueva.go); vacía en uno de la IA.
	Version string `json:"version,omitempty"`
	// DePersona: solo la persona lo confirma; el modo goal no lo lanza (el permiso de un token del baúl, RFC 0023).
	DePersona bool `json:"de_persona,omitempty"`

	// otros son los campos que este qdd no conoce: los escribió uno más nuevo y se devuelven tal cual (FND-188).
	otros map[string]json.RawMessage
}

// VarPedido es el id del pedido que corre el comando: con él, «qdd baul permitir» comprueba que la persona lo confirmó.
const VarPedido = "QDD_PEDIDO"

// PedidoConfirmado dice si el pedido id es de la persona (DePersona), con este comando, y la persona le dio «s  Sí».
func PedidoConfirmado(root, id, comando string, now time.Time) bool {
	for _, p := range PedidosA(root, now) {
		if p.ID != id {
			continue
		}
		return p.DePersona && p.Comando == comando && p.Confirmado != nil && p.Estado == EstadoEjecutando
	}
	return false
}

// Opcional: lo ofrece qdd por su cuenta, no la IA. No abre el panel, no es una espera ni lo lanza el modo goal.
func (p Pedido) Opcional() bool {
	return p.PR != 0 || p.Version != ""
}

// Abierto dice si el pedido todavía cuenta en la cola: no está hecho ni retirado.
func (p Pedido) Abierto() bool {
	return p.Estado != EstadoHecho && p.Estado != EstadoRetirado
}

// Ejecutable dice si la persona lo puede ejecutar: pendiente o con fallo (para reintentarlo).
func (p Pedido) Ejecutable() bool {
	return p.Estado == EstadoPendiente || p.Estado == EstadoFallo
}

// RutaLocal es un archivo local del proyecto, fuera del repositorio: <QDD_HOME>/claude/<carpeta>/<slug>-<hash>.json.
// Es uno por repositorio: un worktree usa el de su checkout principal (FND-081).
var RutaLocal = estado.RutaLocal

// RutaLocalSinRepositorio es la clave de qdd 2.7 y anteriores (un worktree tenía su propia cola).
var RutaLocalSinRepositorio = estado.RutaLocalSinRepositorio

// ColaDe dice en qué cola queda un pedido que corre en carpeta: la del repositorio (o proyecto) donde corre, aunque
// lo pida una sesión de otro proyecto (FND-081). Si es el mismo proyecto que root, o la carpeta no está en ninguno,
// es root.
func ColaDe(root, carpeta string) string {
	if strings.TrimSpace(carpeta) == "" {
		return root
	}
	p := estado.ProyectoDe(carpeta)
	if p == "" || estado.ClaveLocal(p) == estado.ClaveLocal(root) {
		return root
	}
	return estado.ClaveLocal(p)
}

// colaPath es el archivo de la cola del proyecto: <QDD_HOME>/claude/pedidos/<slug>-<hash>.json.
func colaPath(root string) (string, error) {
	return RutaLocal(root, "pedidos")
}

// Pedidos devuelve la cola del proyecto en orden (cada pedido después de lo que espera; si no, en el orden en que
// se pidió), ya normalizada a la hora now: los hechos de
// hace más de VidaHecho no aparecen y uno ejecutándose desde hace más de TopeEjecucion se da por cortado. Una cola
// ilegible se trata como vacía.
func Pedidos(root string) []Pedido {
	return PedidosA(root, time.Now())
}

// PedidosA es Pedidos a una hora dada.
func PedidosA(root string, now time.Time) []Pedido {
	return enOrden(normalizar(leerCola(root), now, cicloDe(root), huellas(root)))
}

// huellas devuelve cómo está cada tarea del estado del proyecto (un resumen de su fila, o de una celda si se nombra su
// etapa); "" si no se puede leer el estado o la tarea no está, y entonces no se sabe si cambió.
func huellas(root string) func(tarea, etapa string) string {
	var leido bool
	var e estado.Estado
	return func(tarea, etapa string) string {
		if !leido {
			e, _ = estado.Load(root)
			leido = true
		}
		for _, f := range e.Frentes {
			if f.ID != tarea {
				continue
			}
			b, err := json.Marshal(soloLaCelda(f, etapa))
			if err != nil {
				return ""
			}
			suma := sha256.Sum256(b)
			return hex.EncodeToString(suma[:8])
		}
		return ""
	}
}

// soloLaCelda es lo que cuenta para la huella: la fila entera, o solo la celda de esa etapa.
func soloLaCelda(f estado.Frente, etapa string) any {
	if etapa == "" {
		return f
	}
	return f.Celdas[etapa]
}

// AnotarHuellas guarda, en cada pedido que espera a la persona, cómo está su tarea en este mensaje. Antes, retira los
// que su tarea cambió desde el mensaje anterior (lo hace normalizar al leer la cola).
func AnotarHuellas(root string, now time.Time) error {
	cola := leerCola(root)
	conTarea := false
	for _, p := range cola {
		conTarea = conTarea || (p.Tarea != "" && p.Ejecutable())
	}
	if !conTarea {
		return nil
	}
	h := huellas(root)
	return conCola(root, now, func(cola []Pedido) ([]Pedido, error) {
		for i, p := range cola {
			if p.Tarea != "" && p.Ejecutable() {
				cola[i].Huella = h(p.Tarea, p.Etapa)
			}
		}
		return cola, nil
	})
}

// tareaEnCurso es la tarea que esta sesión tiene activa ahora (qdd estado activar), o "".
func tareaEnCurso(root string, now time.Time) string {
	return estado.TareaDeLaSesion(estado.LeerActividad(root), estado.SesionActual(), now)
}

// cicloDe es la hora del último mensaje de la persona (cero si no hay): lo hecho antes ya se vio.
func cicloDe(root string) time.Time {
	c, _ := UltimoCiclo(root)
	return c.En
}

func leerCola(root string) []Pedido {
	ruta, err := colaPath(root)
	if err != nil {
		return nil
	}
	b, err := os.ReadFile(ruta)
	if err != nil {
		return nil
	}
	var cola []Pedido
	if json.Unmarshal(b, &cola) != nil {
		return nil
	}
	return cola
}

// GraciaCorte: en sus primeros segundos un pedido no se da por cortado aunque no se vea su proceso; quien lo lanza y
// quien lo corre todavía se están pasando la posta (FND-187).
const GraciaCorte = 5 * time.Second

func recienLanzado(p Pedido, now time.Time) bool {
	return p.Inicio != nil && now.Sub(*p.Inicio) < GraciaCorte
}

// normalizar deja la cola como se ve a la hora now: un hecho sale en el ciclo siguiente (ya se vio; si falta avisarle
// a la sesión que lo confirmó, después del aviso) o pasado VidaHecho si nadie lo espera; uno ejecutándose desde hace más de TopeEjecucion se da por cortado; uno que espera a la persona
// se retira si su tarea cambió desde el último mensaje (huella da cómo está ahora). Lo que esperaba a un hecho que
// salió ya no espera: una dependencia que no está en la cola no cuenta.
func normalizar(cola []Pedido, now, ciclo time.Time, huella func(tarea, etapa string) string) []Pedido {
	out := make([]Pedido, 0, len(cola))
	usadas, esperado, reaccion := map[string]bool{}, esperados(cola), terminaronTras(cola, ciclo)
	for _, p := range cola {
		if p.Estado == "" {
			p.Estado = EstadoPendiente
		}
		if p.Estado == EstadoHecho && p.Fin != nil && now.Sub(*p.Fin) > VidaHecho && !esperado[p.ID] {
			continue
		}
		if p.Estado == EstadoHecho && p.Fin != nil && p.Fin.Before(ciclo) && !p.porAvisar() {
			continue
		}
		if p.Estado == EstadoRetirado && p.Fin != nil && now.Sub(*p.Fin) > VidaRetirado {
			continue
		}
		if ahora := huella(p.Tarea, p.Etapa); p.Ejecutable() && p.Confirmado == nil && p.Tarea != "" && p.Huella != "" && ahora != "" && ahora != p.Huella && !reaccion[p.Tarea] {
			retirado := now
			p.Estado, p.Fin, p.Huella = EstadoRetirado, &retirado, ""
		}
		if p.Estado == EstadoEjecutando && p.Inicio != nil && now.Sub(*p.Inicio) > TopeEjecucion {
			p.Estado, p.Codigo = EstadoFallo, -1
			p.Salida = strings.TrimSpace(p.Salida + "\nse cortó: no terminó en " + TopeEjecucion.String())
		}
		if p.Estado == EstadoEjecutando && p.PID > 0 && !recienLanzado(p, now) && !procesoVivo(p.PID) && !procesoVivo(p.Hijo) {
			p.Estado, p.Codigo, p.PID, p.Hijo = EstadoFallo, -1, 0, 0
			p.Salida = strings.TrimSpace(p.Salida + "\nse cortó: el proceso que lo ejecutaba terminó sin anotar el resultado (¿se recargó el panel?). Revisa qué alcanzó a hacer antes de reintentarlo.")
		}
		if p.Estado == EstadoArmado && p.PID > 0 && !procesoVivo(p.PID) {
			p = desarmado(p, "Dejó de esperar: el proceso de qdd que esperaba terminó (¿se reinició la máquina?). Confírmalo de nuevo.")
		}
		if p.Abierto() && p.Tecla != "" {
			usadas[p.Tecla] = true
		}
		out = append(out, p)
	}
	out = bloquearPorRetirados(out)
	// Una cola de qdd 2.6.0 no guardaba teclas: se reparten las libres, en orden.
	for i := range out {
		if out[i].Abierto() && out[i].Tecla == "" {
			out[i].Tecla = teclaLibre(usadas)
			usadas[out[i].Tecla] = true
		}
	}
	return out
}

// terminaronTras son las tareas con un pedido que terminó después del último mensaje de la persona: lo que la IA anote
// en ellas es lo que dio ese pedido, no que la persona prefiriera seguir trabajando, y no retira los demás (FND-345).
func terminaronTras(cola []Pedido, ciclo time.Time) map[string]bool {
	tareas := map[string]bool{}
	for _, p := range cola {
		if p.Tarea != "" && (p.Estado == EstadoHecho || p.Estado == EstadoFallo) && p.Fin != nil && p.Fin.After(ciclo) {
			tareas[p.Tarea] = true
		}
	}
	return tareas
}

// teclasAbiertas son las teclas de los pedidos abiertos de la cola.
func teclasAbiertas(cola []Pedido) map[string]bool {
	usadas := map[string]bool{}
	for _, p := range cola {
		if p.Abierto() {
			usadas[p.Tecla] = true
		}
	}
	return usadas
}

func teclaLibre(usadas map[string]bool) string {
	for _, t := range TeclasPedidos {
		if !usadas[t] {
			return t
		}
	}
	return ""
}

// conCola lee, cambia y guarda la cola con el archivo bloqueado: dos procesos (la IA pidiendo y el panel
// ejecutando) nunca se pisan, y un pedido no se acepta dos veces.
func conCola(root string, now time.Time, cambiar func([]Pedido) ([]Pedido, error)) error {
	ruta, err := colaPath(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0700); err != nil {
		return err
	}
	soltar, err := bloquear(ruta + ".lock")
	if err != nil {
		return err
	}
	defer soltar()
	cola, err := cambiar(normalizar(leerCola(root), now, cicloDe(root), huellas(root)))
	if err != nil {
		return err
	}
	anotarPedidosLogrados(root, cola)
	return guardarCola(ruta, cola)
}

// bloquear toma el bloqueo exclusivo de la cola de pedidos (pkg/candado).
func bloquear(lock string) (func(), error) {
	return candado.Tomar(lock, 2*time.Second, "la cola de pedidos")
}

// guardarCola escribe la cola de forma atómica (archivo temporal y rename), privada para el usuario.
func guardarCola(ruta string, cola []Pedido) error {
	b, err := json.MarshalIndent(cola, "", "  ")
	if err != nil {
		return err
	}
	return escribirSiCambio(ruta, b)
}

// Pedir agrega un comando a la cola. Sin carpeta, corre en la raíz del proyecto. El mismo comando en la misma
// carpeta, si sigue abierto, no se duplica: se devuelve el pedido que ya estaba.
func Pedir(root, comando, motivo, carpeta string, now time.Time) (Pedido, error) {
	return PedirEnOrden(root, comando, motivo, carpeta, Orden{}, now)
}

// PedirEnOrden es Pedir con su orden: a qué pedidos espera y cuáles lo esperan. Si el comando ya estaba abierto, le
// suma ese orden (así se reordena un pedido sin descartarlo). Un orden que no se puede cumplir no cambia la cola.
func PedirEnOrden(root, comando, motivo, carpeta string, orden Orden, now time.Time) (Pedido, error) {
	comando, motivo = strings.TrimSpace(comando), strings.TrimSpace(motivo)
	if comando == "" {
		return Pedido{}, errors.New("falta el comando que la persona debe ejecutar")
	}
	if motivo == "" {
		return Pedido{}, errors.New("falta el motivo: la persona lo lee en el panel antes de confirmar")
	}
	if n := len([]rune(motivo)); n > MaxMotivo {
		return Pedido{}, fmt.Errorf("el motivo mide %d caracteres (tope %d): déjalo en un resumen estilo chat, con el efecto primero y los códigos al final (p. ej. «Publicar arreglo: un token ya no se duplica (rc.69)»)", n, MaxMotivo)
	}
	dir, err := carpetaDe(root, carpeta)
	if err != nil {
		return Pedido{}, err
	}
	tarea := orden.Tarea
	if err := tareaQueExiste(root, tarea); err != nil {
		return Pedido{}, err
	}
	if tarea == "" {
		tarea = tareaEnCurso(root, now)
	}
	var nuevo Pedido
	err = conCola(ColaDe(root, dir), now, func(cola []Pedido) ([]Pedido, error) {
		cola, preferida := sinRetirados(cola, tarea)
		// El automático de un PR que la IA nombra sale antes de buscar uno igual: con el mismo comando, reactivarlo lo
		// dejaría automático, y el modo goal no lo ejecuta (FND-358).
		cola = sinAutomaticosQueNombra(cola, motivo, comando)
		orden.Despues = sinCumplidas(cola, hechosRecientes(ColaDe(root, dir), now), orden.Despues)
		usadas := map[string]bool{}
		efecto := efectoDe(comando, dir)
		for _, p := range cola {
			if p.Abierto() && p.Comando == comando && p.Carpeta == dir {
				cola = reactivado(conMarcaDePersona(conQuienPide(cola, p.ID), p.ID, orden.DePersona), p.ID, orden.Reactiva)
				return conOrden(sinBloqueo(cola, p.ID), p.ID, orden, &nuevo)
			}
			if p.Abierto() && !orden.DeNuevo && efectoDe(p.Comando, p.Carpeta) == efecto {
				return conOrden(sinBloqueo(conQuienPide(cola, p.ID), p.ID), p.ID, orden, &nuevo)
			}
			if p.Abierto() {
				usadas[p.Tecla] = true
			}
		}
		if ya := hechoReciente(ColaDe(root, dir), efecto, huellaPush(comando, dir), now); ya != nil && !orden.DeNuevo {
			return nil, ya
		}
		cola, viejo, err := sinReemplazado(cola, orden.Reemplaza)
		if err != nil {
			return nil, err
		}
		usadas = teclasAbiertas(cola)
		if len(usadas) >= MaxPedidos {
			var cedio bool
			if cola, cedio = cederUnPR(cola); cedio {
				usadas = teclasAbiertas(cola)
			}
		}
		if len(usadas) >= MaxPedidos {
			return nil, fmt.Errorf("ya hay %d comandos esperando en el panel: que la persona los ejecute o descarte antes de pedir otro", MaxPedidos)
		}
		tecla := teclaLibre(usadas)
		if preferida != "" && !usadas[preferida] {
			tecla = preferida
		}
		if viejo.Tecla != "" && !usadas[viejo.Tecla] {
			tecla = viejo.Tecla
		}
		p := Pedido{ID: siguienteID(append(cola, viejo)), Comando: comando, Motivo: motivo, Carpeta: dir, Creado: now, Tecla: tecla, Estado: EstadoPendiente, Tarea: tarea, Etapa: orden.Etapa, Pidio: sesionValida(estado.SesionActual()), DePersona: orden.DePersona, Despues: viejo.Despues}
		return conOrden(heredarEsperas(reenganchar(append(cola, p), p), viejo.ID, p.ID), p.ID, orden, &nuevo)
	})
	return nuevo, err
}

// conQuienPide deja como Pidio del pedido abierto id a la sesión que lo pide ahora: a ella le llegan el 🔑 del baúl y el
// aviso si se retira, no a la que lo dejó primero y quizás ya cerró (FND-300). Pedido sin sesión (desde la terminal),
// se queda la que había.
func conQuienPide(cola []Pedido, id string) []Pedido {
	sesion := sesionValida(estado.SesionActual())
	if i := indiceID(cola, id); i >= 0 && sesion != "" {
		cola[i].Pidio = sesion
	}
	return cola
}

// sinRetirados quita los pedidos retirados de la tarea (el nuevo los reemplaza: es la misma tarea que se extiende) y
// devuelve la tecla del primero, para que vuelva con la misma.
func sinRetirados(cola []Pedido, tarea string) ([]Pedido, string) {
	if tarea == "" {
		return cola, ""
	}
	var queda []Pedido
	preferida := ""
	for _, p := range cola {
		if p.Estado == EstadoRetirado && p.Tarea == tarea {
			preferida = primero(preferida, p.Tecla)
			continue
		}
		queda = append(queda, p)
	}
	return queda, preferida
}

// conMarcaDePersona le devuelve la marca a un pedido que la perdió: el mismo comando pedido de nuevo por qdd como de la
// persona (un qdd anterior que reescribió la cola la borró, FND-188). Nunca se la quita.
func conMarcaDePersona(cola []Pedido, id string, dePersona bool) []Pedido {
	if !dePersona {
		return cola
	}
	i, err := resolver(cola, id)
	if err != nil {
		return cola
	}
	cola[i].DePersona = true
	return cola
}

// conOrden aplica el orden al pedido id y deja en elegido cómo quedó.
func conOrden(cola []Pedido, id string, orden Orden, elegido *Pedido) ([]Pedido, error) {
	i, _ := resolver(cola, id)
	if !orden.vacio() {
		if err := ordenar(cola, i, orden); err != nil {
			return nil, err
		}
	}
	*elegido = cola[i]
	return cola, nil
}

func carpetaDe(root, carpeta string) (string, error) {
	dir := strings.TrimSpace(carpeta)
	if dir == "" {
		dir = root
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("la carpeta '%s' no existe", dir)
	}
	return abs, nil
}

// siguienteID numera los pedidos 1, 2, 3…: el mayor de la cola más uno.
func siguienteID(cola []Pedido) string {
	mayor := 0
	for _, p := range cola {
		if n, err := strconv.Atoi(p.ID); err == nil && n > mayor {
			mayor = n
		}
	}
	return strconv.Itoa(mayor + 1)
}

// Descartar quita un pedido de la cola sin ejecutarlo, por su id o por su tecla. Uno que se está ejecutando no se
// descarta.
func Descartar(root, idOTecla string) error {
	return conCola(root, time.Now(), func(cola []Pedido) ([]Pedido, error) {
		id := idOTecla
		if i := indiceDe(cola, idOTecla); i >= 0 {
			id = cola[i].ID
		}
		resto := make([]Pedido, 0, len(cola))
		var descartado Pedido
		for _, p := range cola {
			if p.ID == id {
				descartado = p
			}
			if p.ID == id && p.Estado == EstadoEjecutando {
				return nil, fmt.Errorf("el pedido %s se está ejecutando: espera a que termine", id)
			}
			if p.ID == id && p.PR != 0 {
				anotarDescartado(root, p.PR)
			}
			if p.ID == id && p.Version != "" {
				anotarVersionDescartada(root, p.Version)
			}
			if p.ID != id {
				resto = append(resto, p)
			}
		}
		if len(resto) == len(cola) {
			return nil, fmt.Errorf("no hay un pedido '%s' en la cola", id)
		}
		return bloquearDependientes(resto, descartado), nil
	})
}

func accionesDePedidos(root string) []Accion {
	var acciones []Accion
	cola := Pedidos(root)
	for _, p := range cola {
		if p.Estado == EstadoRetirado {
			continue
		}
		a := Accion{
			ID: prefijoPedido + p.ID, Tipo: TipoPedido, Etiqueta: p.Motivo, Detalle: p.Comando, Carpeta: p.Carpeta,
			Estado: p.Estado, Resultado: p.Salida, Inicio: p.Inicio, Fin: p.Fin, Aviso: p.Aviso, AvisoEn: p.AvisoEn,
			Sesion: p.Sesion, PR: p.PR, VersionNueva: p.Version, DeTarea: p.Tarea, Confirmar: true, pedido: p.ID, pidio: p.Pidio,
			despues: p.Despues, tareaTurno: p.Tarea, DePersona: p.DePersona,
		}
		if p.porAvisar() {
			a.Avisar, a.Mensaje = true, mensajeAviso(p)
		}
		if faltan := esperaA(p, cola); p.Ejecutable() && len(faltan) > 0 {
			a.Estado, a.Espera = EstadoEspera, faltan
		}
		// Uno que espera a otro también se confirma: queda armado y corre cuando el otro termina.
		if p.Ejecutable() {
			a.Tecla = p.Tecla
		}
		// Uno que esperaba a un descartado no se confirma: esperaría algo que ya no va a correr (FND-213).
		if p.Ejecutable() && len(p.Descartados) > 0 {
			a.Tecla, a.Bloqueo = "", bloqueoDe(p)
		}
		if p.Estado == EstadoArmado {
			a.Espera, a.Proximo, a.Intentos = esperaA(p, cola), p.Proximo, p.Intentos
		}
		conComprension(root, &a, p)
		acciones = append(acciones, a)
	}
	return acciones
}

// TeclaDe dice con qué tecla el panel ofrece un pedido ("" si no está en la cola o ya no se puede ejecutar).
func TeclaDe(root, id string) string {
	for _, a := range accionesDePedidos(root) {
		if a.pedido == id {
			return a.Tecla
		}
	}
	return ""
}

// EsperaDe dice a qué pedidos (por tecla) espera todavía un pedido; vacío si puede correr o no está en la cola.
func EsperaDe(root, id string) []string {
	for _, a := range accionesDePedidos(root) {
		if a.pedido == id {
			return a.Espera
		}
	}
	return nil
}

// errNoEjecutable explica por qué un pedido no se puede ejecutar ahora.
func errNoEjecutable(id, estado string) error {
	if estado == EstadoEjecutando {
		return fmt.Errorf("el pedido %s ya se está ejecutando", id)
	}
	if estado == EstadoArmado {
		return fmt.Errorf("el pedido %s ya está armado: corre solo cuando esté listo", id)
	}
	return fmt.Errorf("el pedido %s ya se ejecutó: no se acepta dos veces", id)
}

// ejecutarPedido lo marca como ejecutando con la cola bloqueada (así no corre dos veces), lo corre con la shell
// del sistema en su carpeta y guarda el resultado: hecho si sale con 0, fallo si no. Es el camino en el mismo proceso;
// el panel usa Lanzar (FND-089).
func ejecutarPedido(root string, a Accion, salida io.Writer) int {
	if err := marcarEjecutando(root, a.pedido, time.Now()); err != nil {
		fmt.Fprintf(salida, "[!] %v\n", err)
		return 1
	}
	return correrComando(root, a, salida, false)
}

// marcarEjecutando pasa el pedido a ejecutando con la cola bloqueada, a nombre de este proceso: solo uno pendiente o
// con fallo, y sin pedidos que esperar (FND-070, FND-080).
func marcarEjecutando(root, id string, now time.Time) error {
	return conCola(root, now, func(cola []Pedido) ([]Pedido, error) {
		for i, p := range cola {
			if p.ID != id {
				continue
			}
			if !p.Ejecutable() {
				return nil, errNoEjecutable(p.ID, p.Estado)
			}
			if faltan := esperaA(p, cola); len(faltan) > 0 {
				return nil, errEspera(p.ID, faltan)
			}
			cola[i].Estado, cola[i].Inicio, cola[i].Fin, cola[i].Salida = EstadoEjecutando, &now, nil, ""
			cola[i].PID, cola[i].Hijo = os.Getpid(), 0
			return cola, nil
		}
		return nil, fmt.Errorf("no hay un pedido '%s' en la cola", id)
	})
}

// correrComando corre el comando de un pedido ya marcado, anota su PID y guarda el resultado. armar: un «todavía no»
// lo deja armado (lo reintenta quien lo corre) en vez de pendiente.
func correrComando(root string, a Accion, salida io.Writer, armar bool) int {
	shell, flag := "sh", "-c"
	if runtime.GOOS == "windows" {
		shell, flag = "cmd", "/C"
	}
	var copia bytes.Buffer
	c := exec.Command(shell, flag, a.Detalle)
	c.Dir = a.Carpeta
	c.Env = append(entornoDelPedido(os.Environ(), runtime.GOOS, bashDelPedido()), VarPedido+"="+a.pedido)
	if s := sesionDelPedido(a); s != "" {
		c.Env = append(c.Env, "CLAUDE_CODE_SESSION_ID="+s)
	}
	c.Stdout = io.MultiWriter(salida, &copia)
	c.Stderr = io.MultiWriter(salida, &copia)
	err := c.Start()
	if err == nil {
		anotarHijo(root, a.pedido, c.Process.Pid)
		err = c.Wait()
	}
	codigo := codigoDe(err, a, io.MultiWriter(salida, &copia))
	terminar(root, a.pedido, codigo, ultimasLineas(salidaLegible(copia.Bytes()), lineasSalida), armar)
	return codigo
}

// sesionDelPedido: la sesión con la que corre el comando. Un pedido corre aparte, fuera de Claude Code, y sin ella lo
// que pide permiso (el baúl) no tiene a quién preguntarle (FND-242): la que lo pidió o, si no hay, la que lo confirmó.
func sesionDelPedido(a Accion) string {
	if a.pidio != "" {
		return a.pidio
	}
	return sesionValida(a.Sesion)
}

// bashDelPedido solo se busca en Windows (FND-197).
func bashDelPedido() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	return bashDeEsteEquipo()
}

// anotarHijo deja en la cola el PID del comando que corre: si qdd muere, el comando puede seguir vivo.
func anotarHijo(root, id string, pid int) {
	conCola(root, time.Now(), func(cola []Pedido) ([]Pedido, error) {
		for i := range cola {
			if cola[i].ID == id && cola[i].Estado == EstadoEjecutando {
				cola[i].Hijo = pid
			}
		}
		return cola, nil
	})
}

// PlazoCola es cuánto insiste un pedido confirmado con la cola ocupada: para empezar (FND-324) y para anotar su resultado,
// que no se vuelve a saber (FND-323).
const PlazoCola = time.Minute

// insistirEnCola es conCola, que se vuelve a intentar mientras falle y no pase PlazoCola.
func insistirEnCola(root string, now time.Time, cambiar func([]Pedido) ([]Pedido, error)) {
	limite := time.Now().Add(PlazoCola)
	for conCola(root, now, cambiar) != nil && time.Now().Before(limite) {
		time.Sleep(50 * time.Millisecond)
	}
}

func terminar(root, id string, codigo int, texto string, armar bool) {
	fin := time.Now()
	insistirEnCola(root, fin, func(cola []Pedido) ([]Pedido, error) {
		for i := range cola {
			if cola[i].ID != id {
				continue
			}
			pid, armadoEn := cola[i].PID, cola[i].ArmadoEn
			// Si una lectura lo dio por cortado (y quizás ya se avisó), el resultado real lo reemplaza y se avisa (FND-187).
			if cola[i].Estado != EstadoEjecutando && cola[i].Estado != EstadoArmado {
				cola[i].Avisado = false
			}
			cola[i].Estado, cola[i].Fin, cola[i].Codigo, cola[i].Salida, cola[i].Aviso, cola[i].AvisoEn = EstadoHecho, &fin, codigo, texto, "", nil
			cola[i].PID, cola[i].Hijo, cola[i].Proximo, cola[i].ArmadoEn = 0, 0, nil, nil
			// El tope del armado cuenta desde la primera vez que se armó, no desde el último «todavía no» (FND-297).
			// Una tarjeta sin responder no se resuelve esperando: vuelve a pendiente, donde el panel la muestra (FND-365).
			falta := ""
			if codigo == CodigoTodaviaNo && armar {
				falta = faltaEntender(root, cola[i].Comando)
			}
			if falta != "" {
				cola[i] = desarmado(cola[i], "Dejó de esperar: "+falta+".")
				cola[i].Fin = nil
				continue
			}
			if codigo == CodigoTodaviaNo && armar {
				cola[i].ArmadoEn = armadoEn
				cola[i] = armadoTras(cola[i], pid, texto, fin)
				continue
			}
			if codigo == CodigoTodaviaNo {
				cola[i].Estado, cola[i].Fin, cola[i].Aviso, cola[i].AvisoEn = EstadoPendiente, nil, texto, &fin
				continue
			}
			if codigo != 0 {
				cola[i].Estado = EstadoFallo
				continue
			}
			anotarHecho(root, cola[i], fin)
		}
		return cola, nil
	})
}

func ultimasLineas(s string, n int) string {
	lineas := strings.Split(strings.TrimSpace(s), "\n")
	if len(lineas) > n {
		lineas = lineas[len(lineas)-n:]
	}
	return strings.Join(lineas, "\n")
}

func codigoDe(err error, a Accion, salida io.Writer) int {
	var salio *exec.ExitError
	if errors.As(err, &salio) {
		return salio.ExitCode()
	}
	if err != nil {
		fmt.Fprintf(salida, "[!] no se pudo ejecutar %s: %v\n", a.Detalle, err)
		return 1
	}
	return 0
}

// tareaQueExiste (FND-109): la tarea que el pedido extiende es del estado; un id equivocado se rechaza con la más
// parecida. Sin tarea o sin estado legible no hay nada que revisar.
func tareaQueExiste(root, tarea string) error {
	if tarea == "" {
		return nil
	}
	e, err := estado.Load(root)
	if err != nil {
		return nil
	}
	return e.ValidarTarea(tarea)
}
