package remoto

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/estado"
	"github.com/qdd-framework/qdd/pkg/remoto/registro"
)

// Rule: Prohibido usar 'else'
// RFC 0013 (rc.2): el bucle de qdd remoto correr. Publica la presence del PC; sin teléfonos no manda nada más (inv.
// 12). Con teléfonos responde sync con el estado completo y, cuando algo cambia, manda un delta con los paneles que
// cambiaron, juntando lo que pase en 300 ms (inv. 13). Da un latido por RPC cada minuto (aunque no haya teléfonos),
// con las tareas en curso y el consumo, y usa lo que responde (plan, límites, consola permitida).

const (
	Agrupar    = 300 * time.Millisecond
	CadaLatido = time.Minute
	CadaSondeo = 5 * time.Second
	// maxMensajesLatido y maxConsolaLatido son lo que el relay suma como mucho por latido.
	maxMensajesLatido = 10000
	maxConsolaLatido  = 2
)

// Transporte es el canal del relay (Canal, o uno falso en pruebas).
type Transporte interface {
	Broadcast(ctx context.Context, evento string, payload any) error
	Track(ctx context.Context, meta any) error
	Eventos() <-chan Evento
}

// RelayBucle es lo que el bucle usa del relay por RPC.
type RelayBucle interface {
	Latido(ctx context.Context, topico, firma string, enCurso, consolaMin, mensajes int) (Plan, error)
	Avisar(ctx context.Context, topico, firma, tipo, proyecto, clave string) error
}

// Telefono es un teléfono en el canal, según su presence.
type Telefono struct {
	Rol         string `json:"rol"`
	Dispositivo string `json:"dispositivo"`
	Mirando     string `json:"mirando"`
	// VersionApp y Capacidades son opcionales (contrato con qdd-movile, 2026-11-15): lo que la app sabe hacer.
	VersionApp  string   `json:"version_app,omitempty"`
	Capacidades []string `json:"capacidades,omitempty"`
}

// Bucle es qdd remoto correr. Sus campos de estado los toca solo la goroutine de Correr.
type Bucle struct {
	QDD   string
	Cred  Credenciales
	T     Transporte
	R     RelayBucle
	Bin   string    // el qdd que ejecuta las acciones
	Log   io.Writer // una línea por suceso
	Ahora func() time.Time
	// Consultar pregunta al directorio por el relay si la conexión no vuelve (directorio.go); sin ella, no consulta.
	Consultar      func(context.Context) (bool, error)
	CadaConsulta   time.Duration
	EsperaConsulta time.Duration
	caidoDesde     time.Time
	consultadoEn   time.Time
	consultas      chan resultadoConsulta

	Agrupar    time.Duration
	CadaLatido time.Duration
	CadaSondeo time.Duration

	desde     time.Time
	plan      Plan
	telefonos []Telefono
	// sinLogrado: el último estado armado no llevó lo logrado porque todos los teléfonos lo piden (logrado_pedido.go);
	// logrados guarda la última respuesta por proyecto, para no recalcularla dentro de EntreLogrados.
	sinLogrado     bool
	logrados       map[string]respuestaGuardada
	seq            uint64
	base           bool              // los teléfonos de ahora ya tienen un estado completo
	enviados       map[string]string // clave → JSON del panel que tienen los teléfonos
	estructura     map[string]string
	limites        string                       // huella de los límites de Claude que tienen los teléfonos
	flujos         map[string]string            // huella de cada flujo que tienen los teléfonos, por proyecto e id
	vistos         map[string]map[string]string // clave → pedidos y fichas que esperan, con su tipo (para el push)
	goalVisto      map[string]string            // clave → en qué estaba el modo goal (para el push)
	avisados       map[string]map[string]string // clave → lo que pidió un push y todavía espera, con su tipo (FND-289)
	guardaAvisados bool                         // solo el servicio (iniciar) guarda avisados en QDD_HOME
	avisadosCambio bool                         // hay algo nuevo que guardar
	mensajes       int
	consolaSeg     float64
	sinPush        bool
	errRegistro    string
	vigia          *vigia
	agrupando      *time.Timer
	latidos        chan resultadoLatido
	avisos         chan error
	extras         extrasBucle
	fotos          armador
	podadoEn       time.Time // la última vez que se borraron las fotos viejas del teléfono
	huellaBin      huella
	conHuella      bool

	// Sondear prueba el canal con el teléfono (sonda.go): al arrancar, tras PrimeraSonda, y luego cada CadaSonda. Sin
	// ella no hay sonda. AlSondear recibe cada resultado, con la reparación que se aplicó; ReinicioSonda es el último
	// reinicio que pidió una sonda (de sonda.json), para no reiniciar más de una vez cada EntreReinicios.
	Sondear       func(context.Context) ResultadoSonda
	AlSondear     func(ResultadoSonda)
	PrimeraSonda  time.Duration
	CadaSonda     time.Duration
	ReinicioSonda time.Time
	sondas        chan ResultadoSonda
	ultimaSonda   *ResultadoSonda

	// sinEntregaVisto: cuándo se anotó en el registro cada tipo y proyecto sin entrega (una vez por hora); sinEntregaLimpio:
	// push.json ya se borró desde el último aviso sin entrega (MEJ-027, REM-22).
	sinEntregaVisto  map[string]time.Time
	sinEntregaLimpio bool

	// AlPesar recibe cuántos bytes pesó cada estado completo que salió (qdd doctor, REM-21; FND-209).
	AlPesar func(bytes int)

	// AlPublicar recibe si un envío al teléfono salió, solo cuando cambia (qdd doctor, REM-09).
	AlPublicar       func(ok bool)
	publicacionVista bool
	publicacionOK    bool
	// AlConectar recibe cada vez que el canal en tiempo real se une o se cae (qdd doctor, REM-18).
	AlConectar    func(conectado bool, en time.Time)
	conexionVista bool
	conexionUnida bool
}

type resultadoLatido struct {
	plan       Plan
	err        error
	mensajes   int
	consolaMin int
	desfase    time.Duration // de este PC frente al relay, si conHora
	conHora    bool
}

// latidoConHora es el relay que además dice la hora (Relay); uno de prueba puede no tenerla.
type latidoConHora interface {
	LatidoConHora(ctx context.Context, topico, firma string, enCurso, consolaMin, mensajes int) (Plan, time.Duration, bool, error)
}

// PresenciaPC es la presence del PC: rol, versión de qdd y desde cuándo está encendido.
type PresenciaPC struct {
	Rol        string `json:"rol"`
	VersionQDD string `json:"version_qdd"`
	Desde      string `json:"desde"`
}

func (b *Bucle) ahora() time.Time {
	if b.Ahora == nil {
		return time.Now()
	}
	return b.Ahora()
}

func (b *Bucle) logf(formato string, args ...any) {
	if b.Log == nil {
		return
	}
	fmt.Fprintf(b.Log, "%s %s\n", time.Now().Format(time.RFC3339), Ocultar(fmt.Sprintf(formato, args...)))
}

func (b *Bucle) iniciar() {
	b.desde = b.ahora().UTC()
	b.plan = PlanGratis()
	b.enviados, b.vistos, b.goalVisto = map[string]string{}, map[string]map[string]string{}, map[string]string{}
	b.cargarAvisados()
	b.latidos, b.avisos = make(chan resultadoLatido, 1), make(chan error, 8)
	b.consultas = make(chan resultadoConsulta, 1)
	b.sondas = make(chan ResultadoSonda, 1)
	if b.PrimeraSonda <= 0 {
		b.PrimeraSonda = PrimeraSonda
	}
	if b.CadaSonda <= 0 {
		b.CadaSonda = CadaSonda
	}
	if b.CadaConsulta <= 0 {
		b.CadaConsulta = CadaConsulta
	}
	if b.EsperaConsulta <= 0 {
		b.EsperaConsulta = EsperaConsulta
	}
	if b.Agrupar <= 0 {
		b.Agrupar = Agrupar
	}
	if b.CadaLatido <= 0 {
		b.CadaLatido = CadaLatido
	}
	if b.CadaSondeo <= 0 {
		b.CadaSondeo = CadaSondeo
	}
	b.vigia = nuevaVigia()
	b.huellaBin, b.conHuella = huellaDe(consola.RutaVigilada(b.Bin))
	b.iniciarExtras()
}

// Correr es el bucle; vuelve con ErrCredenciales si el relay ya no reconoce la máquina (se quitó desde el teléfono) y
// con ErrActualizado si su qdd se reemplazó en el disco, o con ErrRelayCambio si el directorio dio otro relay.
func (b *Bucle) Correr(ctx context.Context) error {
	b.iniciar()
	go b.vigia.correr(ctx)
	b.track(ctx)
	b.latir(ctx)
	b.recalcular(ctx)
	latido := time.NewTicker(b.CadaLatido)
	defer latido.Stop()
	sondeo := time.NewTicker(b.CadaSondeo)
	defer sondeo.Stop()
	sonda := b.relojSonda()
	defer sonda.Stop()
	for {
		var agrupado <-chan time.Time
		if b.agrupando != nil {
			agrupado = b.agrupando.C
		}
		select {
		case <-ctx.Done():
			return nil
		case e := <-b.T.Eventos():
			b.alEvento(ctx, e)
		case r := <-b.latidos:
			if err := b.alLatido(r); err != nil {
				return err
			}
		case err := <-b.avisos:
			b.alAviso(err)
		case <-latido.C:
			b.latir(ctx)
		case <-sondeo.C:
			if b.seActualizo() {
				b.logf("%v", ErrActualizado)
				return ErrActualizado
			}
			b.quizasConsultar(ctx)
			b.descartarVencidas(ctx)
			b.podarFotos()
			b.marcar()
		case r := <-b.consultas:
			if r.err != nil {
				b.logf("directorio del relay: %v", r.err)
			}
			if r.cambio {
				b.logf("%v", ErrRelayCambio)
				return ErrRelayCambio
			}
		case <-b.vigia.Cambios():
			b.marcar()
		case <-agrupado:
			b.agrupando = nil
			b.recalcular(ctx)
		case <-sonda.C:
			b.correrSonda(ctx)
		case r := <-b.sondas:
			if err := b.alSonda(ctx, r); err != nil {
				return err
			}
			sonda.Reset(b.CadaSonda)
		case r := <-b.extras.resultados:
			b.alResultado(ctx, r)
		case <-b.extras.consolaTick:
			b.tickConsola(ctx)
		}
	}
}

func (b *Bucle) track(ctx context.Context) {
	p := PresenciaPC{Rol: "pc", VersionQDD: b.QDD, Desde: b.desde.Format(time.RFC3339)}
	if err := b.T.Track(ctx, p); err != nil {
		b.logf("presence: %v", err)
		return
	}
	b.mensajes++
}

// marcar abre la ventana de 300 ms: lo que cambie dentro sale junto.
func (b *Bucle) marcar() {
	if b.agrupando != nil {
		return
	}
	b.agrupando = time.NewTimer(b.Agrupar)
}

func (b *Bucle) alEvento(ctx context.Context, e Evento) {
	if e.Perdidos > 0 {
		b.logf("se perdieron %d eventos del relay: el bucle estaba ocupado", e.Perdidos)
	}
	if e.Tipo == TipoConectado {
		b.logf("conectado al relay")
		b.anotarConexion()
		b.avisarConexion(true)
		b.track(ctx)
		return
	}
	if e.Tipo == TipoDesconectado {
		b.logf("desconectado del relay: %s", e.Motivo)
		b.anotarCaida(b.ahora())
		b.avisarConexion(false)
		b.base = false
		return
	}
	// Un evento de presencia lo reparte el relay al PC y a cada teléfono que queda (MEJ-028).
	if e.Tipo == TipoPresencia {
		b.alPresencia(ctx, e.Presencias)
		b.mensajes += b.suscritos()
		return
	}
	if e.Tipo != TipoBroadcast {
		return
	}
	b.mensajes += b.suscritos()
	if e.Evento == "sync" {
		b.mandarEstado(ctx, b.armar())
		b.reenviarSolicitudes(ctx)
		return
	}
	if e.Evento == "sincronizar" {
		b.alSincronizar(ctx)
		return
	}
	if e.Evento == EventoPedirLogrado {
		b.alPedirLogrado(ctx, e.Payload)
		return
	}
	if e.Evento == EventoPedirImagen {
		b.alPedirImagen(ctx, e.Payload)
		return
	}
	if e.Evento == "accion" {
		b.alAccion(ctx, e.Payload)
	}
	if e.Evento == "responder" {
		b.alResponder(ctx, e.Payload)
	}
	if e.Evento == "ejecutar" {
		b.alEjecutar(ctx, e.Payload)
	}
	if e.Evento == EventoFoto {
		b.alFoto(ctx, e.Payload)
	}
}

// Telefonos son los teléfonos de una presence (rol movil).
func Telefonos(presencias map[string][]json.RawMessage) []Telefono {
	var out []Telefono
	claves := make([]string, 0, len(presencias))
	for k := range presencias {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	for _, k := range claves {
		for _, m := range presencias[k] {
			if t, ok := telefonoDe(m); ok {
				out = append(out, t)
			}
		}
	}
	return out
}

// telefonoDe lee una presence de rol movil. Un campo opcional de un tipo inesperado (version_app 130 en vez de
// "130") no la borra del canal (MEJ-080): sin teléfonos, el PC no contesta nada.
func telefonoDe(m json.RawMessage) (Telefono, bool) {
	var t Telefono
	if json.Unmarshal(m, &t) == nil {
		return t, t.Rol == "movil"
	}
	var campos map[string]any
	if json.Unmarshal(m, &campos) != nil {
		return Telefono{}, false
	}
	texto := func(clave string) string {
		v, ok := campos[clave]
		if !ok || v == nil {
			return ""
		}
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprint(v)
	}
	t = Telefono{Rol: texto("rol"), Dispositivo: texto("dispositivo"), Mirando: texto("mirando"), VersionApp: texto("version_app")}
	lista, _ := campos["capacidades"].([]any)
	for _, c := range lista {
		if s, ok := c.(string); ok {
			t.Capacidades = append(t.Capacidades, s)
		}
	}
	return t, t.Rol == "movil"
}

func (b *Bucle) alPresencia(ctx context.Context, presencias map[string][]json.RawMessage) {
	antes := len(b.telefonos)
	b.telefonos = Telefonos(presencias)
	b.alCambiarEspectadores(ctx)
	if len(b.telefonos) == 0 {
		b.base, b.enviados, b.estructura, b.limites = false, map[string]string{}, nil, ""
		if antes > 0 {
			b.logf("sin teléfonos: solo presence")
		}
		return
	}
	if antes == 0 {
		b.logf("%d teléfono(s) en el canal", len(b.telefonos))
	}
	// Si cambia quién pide lo logrado (se suma un teléfono que no lo pide, o se va), va un estado completo: un delta lo
	// mandaría solo cuando cambie algo más.
	if !b.base || b.todosPidenLogrado() != b.sinLogrado {
		b.mandarEstado(ctx, b.armar())
	}
}

func (b *Bucle) armar() Estado {
	reg, err := registro.Leer()
	if err != nil {
		if err.Error() != b.errRegistro {
			b.logf("registro de proyectos: %v", err)
		}
		b.errRegistro = err.Error()
		e := Estado{Version: VersionProtocolo, QDD: b.QDD, Maquina: EstaMaquina(), En: b.ahora().UTC(), Capacidades: CapacidadesPC, Proyectos: []ProyectoEstado{}}
		b.conCifrado(&e)
		return e
	}
	b.errRegistro = ""
	b.vigia.vigilar(carpetasDe(reg))
	e := ArmarCon(b.QDD, reg, b.ahora(), b.plan.LimiteProyectos(), !b.todosPidenLogrado())
	ConEjecutar(&e, b.plan, b.ahora())
	b.conTarjetas(&e)
	b.aplicarLogradoBajoPedido(&e)
	e.Diagnostico = diagnosticoDe(b.ultimaSonda, b.ahora())
	b.conCifrado(&e)
	return e
}

// recalcular arma el estado, avisa por push lo nuevo y, si hay teléfonos con un estado base, les manda lo que cambió.
func (b *Bucle) recalcular(ctx context.Context) {
	e := b.armar()
	b.avisarNuevos(ctx, e)
	b.seguirSolicitudes(ctx, e)
	b.seguirPreguntas(ctx)
	b.seguirEjecuciones(ctx)
	if len(b.telefonos) == 0 || !b.base {
		return
	}
	b.mandarCambios(ctx, e)
}

func (b *Bucle) broadcast(ctx context.Context, evento string, payload any) bool {
	if err := b.T.Broadcast(ctx, evento, payload); err != nil {
		b.logf("no se pudo mandar %s: %v", evento, err)
		b.anotarPublicacion(false)
		return false
	}
	b.mensajes += b.suscritos()
	b.anotarPublicacion(true)
	return true
}

// suscritos es lo que Supabase factura por un mensaje que reparte el canal (MEJ-028): 1 envío más 1 por cada suscriptor
// que lo recibe. Lo mande el PC (lo reciben los teléfonos) o un teléfono (lo reciben el PC y los demás), son 1 + los
// teléfonos presentes; un teléfono apagado no está suscrito y no suma.
func (b *Bucle) suscritos() int {
	return 1 + len(b.telefonos)
}

// anotarPublicacion avisa solo cuando cambia: no escribe un archivo por mensaje.
// avisarConexion avisa solo los cambios: cada reintento fallido emite otro desconectado, y la caída empezó con el primero.
func (b *Bucle) avisarConexion(conectado bool) {
	if b.AlConectar == nil || (b.conexionVista && b.conexionUnida == conectado) {
		return
	}
	b.conexionVista, b.conexionUnida = true, conectado
	en := b.ahora()
	if !conectado {
		en = b.caidoDesde
	}
	b.AlConectar(conectado, en)
}

func (b *Bucle) anotarPublicacion(ok bool) {
	if b.AlPublicar == nil || (b.publicacionVista && b.publicacionOK == ok) {
		return
	}
	b.publicacionVista, b.publicacionOK = true, ok
	b.AlPublicar(ok)
}

// mandarEstado manda el estado completo con el siguiente seq: es la base de los deltas.
func (b *Bucle) mandarEstado(ctx context.Context, e Estado) {
	if len(b.telefonos) == 0 {
		return
	}
	b.seq++
	e.Seq = b.seq
	partes := []Estado{e}
	if b.todosArmanPartes() {
		partes = partirEstado(e, TopeParte)
	}
	for _, p := range partes {
		if !b.broadcast(ctx, "estado", p) {
			b.base = false
			return
		}
	}
	b.base = true
	b.enviados, b.estructura, b.limites = paneles(e), estructuraDe(e), e.Limites.Huella()
	b.flujos = nil
	b.pesar(partes)
	b.mandarFlujos(ctx, e)
}

// pesar mide el mensaje más grande del estado completo que salió: Realtime descarta sin aviso uno que pasa su tope
// (FND-209). En partes, cada una es un mensaje.
func (b *Bucle) pesar(partes []Estado) {
	if b.AlPesar == nil {
		return
	}
	mayor := 0
	for _, p := range partes {
		mayor = max(mayor, pesoJSON(p))
	}
	b.AlPesar(mayor)
}

// paneles es el JSON de cada panel, para saber cuál cambió.
func paneles(e Estado) map[string]string {
	out := map[string]string{}
	for _, p := range e.Proyectos {
		b, _ := json.Marshal(sinLoVolatil(p.Panel))
		out[p.Clave] = string(b)
	}
	return out
}

// sinLoVolatil es la copia del panel con la que se decide si vale un mensaje: lo que avanza solo con el reloj o con cada
// herramienta (hace, el pulso de una tarea en curso y los reintentos de un pedido armado) no gasta uno. Viaja igual, al
// día, con el siguiente cambio real. Que una tarea deje de estar en curso o cambie el estado de un pedido sí es real.
func sinLoVolatil(panel *consola.DatosConsola) *consola.DatosConsola {
	if panel == nil {
		return nil
	}
	p := *panel
	p.Acciones = slices.Clone(panel.Acciones)
	for i := range p.Acciones {
		a := &p.Acciones[i]
		a.Proximo, a.Intentos, a.Inicio, a.AvisoEn = nil, 0, nil, nil
	}
	if panel.Estado == nil {
		return &p
	}
	d := *panel.Estado
	d.Hace = ""
	d.Frentes = sinPulso(panel.Estado.Frentes)
	d.OcultasTuyas = sinPulso(panel.Estado.OcultasTuyas)
	p.Estado = &d
	return &p
}

// sinPulso copia las filas dejando de su actividad solo si corre: el pulso cambia a cada rato y no es un cambio.
func sinPulso(filas []estado.FrentePanel) []estado.FrentePanel {
	out := slices.Clone(filas)
	for i, f := range out {
		if f.Actividad != nil {
			out[i].Actividad = &estado.ActividadPanel{Running: f.Actividad.Running}
		}
	}
	return out
}

// estructuraDe es lo que un delta no puede decir de cada proyecto (nombre, ruta y error) y cuántos quedaron fuera
// del plan (clave "").
func estructuraDe(e Estado) map[string]string {
	out := map[string]string{"": fmt.Sprint(e.FueraDelPlan)}
	for _, p := range e.Proyectos {
		out[p.Clave] = p.Nombre + "\x00" + p.Ruta + "\x00" + p.Error + "\x00" + reglasDe(p)
	}
	return out
}

// reglasDe es reglas_atrasadas en una línea, para la estructura: renovarlas manda el estado completo.
func reglasDe(p ProyectoEstado) string {
	if p.ReglasAtrasadas == nil {
		return "-"
	}
	return strings.Join(*p.ReglasAtrasadas, ",")
}

// pideEstado: cambió algo que un delta no dice (un proyecto nuevo, un nombre, un error, los de fuera del plan). Que
// un proyecto salga sí lo dice (null).
func pideEstado(antes, ahora map[string]string) bool {
	for clave, v := range ahora {
		if antes[clave] != v {
			return true
		}
	}
	return false
}

// Delta es el evento delta: los paneles que cambiaron (null: el proyecto salió) y, solo si cambiaron, los límites de
// Claude de la máquina: sin el campo, el teléfono conserva el último valor.
type Delta struct {
	Version   int                              `json:"version"`
	Seq       uint64                           `json:"seq"`
	Limites   *consola.Limites                 `json:"limites,omitempty"`
	Proyectos map[string]*consola.DatosConsola `json:"proyectos"`
}

// limitesNuevos son los límites de Claude si cambió lo usado o cuándo se reinicia. Que solo cambie Actualizado no gasta
// un mensaje del plan, y que ya no estén no se dice: el teléfono se queda con el último y su hora.
func (b *Bucle) limitesNuevos(e Estado) *consola.Limites {
	if e.Limites == nil || e.Limites.Huella() == b.limites {
		return nil
	}
	return e.Limites
}

// mandarCambios manda un delta con los paneles que cambiaron, o el estado completo si cambió lo que un delta no dice.
func (b *Bucle) mandarCambios(ctx context.Context, e Estado) {
	if pideEstado(b.estructura, estructuraDe(e)) {
		b.mandarEstado(ctx, e)
		return
	}
	ahora := paneles(e)
	d := Delta{Version: VersionProtocolo, Limites: b.limitesNuevos(e), Proyectos: map[string]*consola.DatosConsola{}}
	for clave := range b.enviados {
		if _, ok := ahora[clave]; !ok {
			d.Proyectos[clave] = nil
		}
	}
	for _, p := range e.Proyectos {
		if b.enviados[p.Clave] != ahora[p.Clave] {
			d.Proyectos[p.Clave] = p.Panel
		}
	}
	if len(d.Proyectos) == 0 && d.Limites == nil {
		return
	}
	b.seq++
	d.Seq = b.seq
	if !b.broadcast(ctx, "delta", d) {
		b.base = false
		return
	}
	b.enviados, b.estructura = ahora, estructuraDe(e)
	if d.Limites != nil {
		b.limites = d.Limites.Huella()
	}
	b.mandarFlujos(ctx, e)
}

// esperan son los pedidos pendientes, las fichas en borrador y las preguntas y permisos pendientes de un panel: lo que
// espera a la persona.
func esperan(p ProyectoEstado) map[string]string {
	out := map[string]string{}
	if p.Panel == nil {
		return out
	}
	// Sin consola: no hay una sesión de Claude Code abierta (la app lo lee igual: ejecutar sin ia).
	sinConsola := p.Panel.Ejecutar != nil && !p.Panel.Ejecutar.IA
	for _, a := range p.Panel.Acciones {
		if aviso := avisoDe(a, sinConsola); aviso != "" {
			out[a.ID] = aviso
		}
	}
	return out
}

// avisoDe sigue el contrato que comparten la app, el relay y qdd (qdd-movile test/fixtures/esperas.json, copiado en
// testdata): qué acción espera a la persona y con qué push. "" si no espera.
func avisoDe(a consola.Accion, sinConsola bool) string {
	if a.Tipo == consola.TipoAprobar {
		return AvisoFicha
	}
	if a.Tipo == consola.TipoPedido && pedidoEspera(a) {
		return AvisoPedido
	}
	if a.Tipo != consola.TipoPregunta || (a.Estado != "" && a.Estado != consola.PreguntaPendiente) {
		return ""
	}
	if a.Origen != consola.OrigenEstado {
		return avisoDePregunta(a.Origen)
	}
	// Un ⏳ sin «¿…?» es una nota de la tarea; sin consola, uno que necesita una IA no se puede resolver (FND-012).
	if !preguntaEscrita(a) || (sinConsola && !a.SinSesion) {
		return ""
	}
	return AvisoPregunta
}

// pedidoEspera: pendiente (vacío en las colas de qdd 2.6.0), en espera de otro, o que falló y se puede reintentar; uno
// lanzado desde el teléfono no se reintenta (FND-210).
func pedidoEspera(a consola.Accion) bool {
	if a.Estado == consola.EstadoFallo {
		return a.Origen != consola.OrigenTelefono
	}
	return a.Estado == "" || a.Estado == consola.EstadoPendiente || a.Estado == consola.EstadoEspera
}

var rePreguntaEscrita = regexp.MustCompile(`¿[^?]+\?`)

func preguntaEscrita(a consola.Accion) bool {
	for _, q := range a.Preguntas {
		if rePreguntaEscrita.MatchString(q.Texto) {
			return true
		}
	}
	return false
}

// avisoDePregunta: un permiso de herramienta tiene su push; una pregunta de la IA o de un comando qdd, el suyo.
func avisoDePregunta(origen string) string {
	if origen == consola.OrigenPermiso {
		return AvisoPermiso
	}
	return AvisoPregunta
}

// resueltoDe es el push que quita de la bandeja el aviso de un tipo. El aviso agrupa todos los de ese tipo y proyecto,
// así que se manda solo cuando ya no queda ninguno (FND-028 de qdd-movile).
var resueltoDe = map[string]string{AvisoPedido: AvisoPedidoResuelto, AvisoFicha: AvisoFichaResuelta, AvisoPregunta: AvisoPreguntaResuelta, AvisoPermiso: AvisoPermisoResuelto}

// tiposQueEsperan son los push que piden algo a la persona, en el orden en que se avisan.
var tiposQueEsperan = []string{AvisoPedido, AvisoFicha, AvisoPregunta, AvisoPermiso}

// avisarNuevos pide un push cuando aparece un pedido o una ficha nueva en un panel, y otro cuando ya no queda ninguno de
// ese tipo. La primera vez que se ve un proyecto es la base: lo que ya esperaba no se avisa. Sin panel no se sabe qué
// espera, así que no cambia nada: ni se resuelve ni vuelve a ser nuevo.
func (b *Bucle) avisarNuevos(ctx context.Context, e Estado) {
	for _, p := range e.Proyectos {
		b.avisarGoal(ctx, p)
		if p.Panel == nil {
			continue
		}
		ahora := esperan(p)
		antes, conocido := b.vistos[p.Clave]
		b.vistos[p.Clave] = ahora
		resueltos := b.avisadosResueltos(p.Clave, ahora)
		if !conocido {
			// Base: lo que ya esperaba no se avisa, pero lo avisado antes de un reinicio y ya respondido sí se resuelve.
			b.avisarResueltos(ctx, p, resueltos)
			continue
		}
		nuevos, hay, habia := map[string]bool{}, map[string]bool{}, map[string]bool{}
		for id, tipo := range ahora {
			hay[tipo] = true
			if _, ya := antes[id]; !ya {
				nuevos[tipo] = true
				b.anotarAvisado(p.Clave, id, tipo)
			}
		}
		for _, tipo := range antes {
			habia[tipo] = true
		}
		for _, tipo := range tiposQueEsperan {
			if nuevos[tipo] {
				b.avisar(ctx, tipo, p.Nombre, p.Clave)
			}
			if (habia[tipo] && !hay[tipo]) || resueltos[tipo] {
				b.avisar(ctx, resueltoDe[tipo], p.Nombre, p.Clave)
			}
		}
	}
	b.guardarAvisados()
}

func (b *Bucle) avisarResueltos(ctx context.Context, p ProyectoEstado, resueltos map[string]bool) {
	for _, tipo := range tiposQueEsperan {
		if resueltos[tipo] {
			b.avisar(ctx, resueltoDe[tipo], p.Nombre, p.Clave)
		}
	}
}

// archivoAvisados guarda lo avisado entre reinicios: si qdd remoto se actualiza entre el aviso y la respuesta, el
// resuelto igual sale (FND-289, caso que señaló qdd-movile).
const archivoAvisados = "avisados.json"

// cargarAvisados lee lo avisado antes de arrancar y deja guardar los cambios. Ilegible o sin archivo, empieza vacío.
func (b *Bucle) cargarAvisados() {
	b.guardaAvisados = true
	b.avisados = map[string]map[string]string{}
	if err := leerPrivado(archivoAvisados, &b.avisados); err != nil || b.avisados == nil {
		b.avisados = map[string]map[string]string{}
	}
}

func (b *Bucle) guardarAvisados() {
	if !b.guardaAvisados || !b.avisadosCambio {
		return
	}
	b.avisadosCambio = false
	if err := guardarPrivado(archivoAvisados, b.avisados); err != nil {
		b.logf("no se pudo guardar %s: %v", archivoAvisados, err)
	}
}

func (b *Bucle) anotarAvisado(clave, id, tipo string) {
	if b.avisados == nil {
		b.avisados = map[string]map[string]string{}
	}
	if b.avisados[clave] == nil {
		b.avisados[clave] = map[string]string{}
	}
	b.avisados[clave][id] = tipo
	b.avisadosCambio = true
}

// avisadosResueltos: los tipos cuyo push ya no tiene nada que lo sostenga, aunque sigan otras del mismo tipo que
// esperaban desde antes y nunca se avisaron (FND-289: los ⏳ del tablero con «¿…?» casi nunca faltan, y el aviso de
// una pregunta respondida no se quitaba del teléfono). Los respondidos salen de la lista.
func (b *Bucle) avisadosResueltos(clave string, ahora map[string]string) map[string]bool {
	resueltos, siguen := map[string]bool{}, map[string]bool{}
	for id, tipo := range b.avisados[clave] {
		if ahora[id] == tipo {
			siguen[tipo] = true
			continue
		}
		resueltos[tipo] = true
		delete(b.avisados[clave], id)
		b.avisadosCambio = true
	}
	for tipo := range siguen {
		delete(resueltos, tipo)
	}
	return resueltos
}

// avisarGoal pide un push cuando el modo goal de un proyecto se detiene o termina. La primera vez es la base.
func (b *Bucle) avisarGoal(ctx context.Context, p ProyectoEstado) {
	ahora, tipo := momentoGoal(p)
	antes, conocido := b.goalVisto[p.Clave]
	b.goalVisto[p.Clave] = ahora
	if !conocido || antes == ahora || tipo == "" {
		return
	}
	b.avisar(ctx, tipo, p.Nombre, p.Clave)
}

// momentoGoal es en qué está el modo y el push que merece llegar ahí.
func momentoGoal(p ProyectoEstado) (string, string) {
	if p.Panel == nil || p.Panel.Goal == nil || !p.Panel.Goal.Activo {
		return "", ""
	}
	g := p.Panel.Goal
	momento := g.Estado + "/" + g.Motivo
	if g.Estado == consola.GoalPausado {
		return momento, AvisoGoalPausado
	}
	if g.Estado == consola.GoalTerminado {
		return momento, AvisoGoalTerminado
	}
	return momento, ""
}

// avisar pide el push sin bloquear el bucle: es de mejor esfuerzo (inv. 17: solo tipo y proyecto). Cada pedido queda
// en el registro: sin él no se sabía si el PC mandó un pregunta_resuelto que la app no recibió (FND-247).
func (b *Bucle) avisar(ctx context.Context, tipo, nombre, clave string) {
	b.logf("push %s de %s", tipo, nombre)
	go func() {
		c, cancelar := context.WithTimeout(ctx, 15*time.Second)
		defer cancelar()
		err := b.R.Avisar(c, b.Cred.Topico, b.Cred.Firma, tipo, nombre, clave)
		var rechazada ErrRechazada
		if esResuelto(tipo) && errors.As(err, &rechazada) {
			return // un relay viejo no lo conoce, y la app igual limpia la bandeja al abrirse
		}
		select {
		case b.avisos <- err:
		default:
		}
	}()
}

func esResuelto(tipo string) bool {
	return slices.Contains([]string{AvisoPedidoResuelto, AvisoFichaResuelta, AvisoPreguntaResuelta, AvisoPermisoResuelto}, tipo)
}

func (b *Bucle) alAviso(err error) {
	if err == nil {
		b.sinPush = false
		b.limpiarSinEntrega()
		return
	}
	var sinEntrega ErrSinEntrega
	if errors.As(err, &sinEntrega) {
		b.anotarSinEntrega(sinEntrega)
		return
	}
	if errors.Is(err, ErrNoDisponible) && b.sinPush {
		return
	}
	if errors.Is(err, ErrNoDisponible) {
		b.sinPush = true
		b.logf("push no disponible en el relay (la Edge Function avisar no está desplegada)")
		return
	}
	b.logf("push: %v", err)
}

// anotarSinEntrega deja el aviso que no llegó para doctor (REM-22) y lo anota en el registro una vez por hora por tipo y
// proyecto. Solo avisa: no se reintenta (MEJ-027).
func (b *Bucle) anotarSinEntrega(e ErrSinEntrega) {
	ahora := b.ahora()
	if err := GuardarSinEntrega(e, ahora); err != nil {
		b.logf("no se anotó el push sin entrega: %v", err)
	}
	b.sinEntregaLimpio = false
	clave := e.Tipo + "|" + e.Clave
	if anterior, ok := b.sinEntregaVisto[clave]; ok && ahora.Sub(anterior) < entreRegistrosSinEntrega {
		return
	}
	if b.sinEntregaVisto == nil {
		b.sinEntregaVisto = map[string]time.Time{}
	}
	b.sinEntregaVisto[clave] = ahora
	b.logf("%v", e)
}

// limpiarSinEntrega borra lo anotado cuando un aviso sí llega; una vez por arranque y después de cada anotado.
func (b *Bucle) limpiarSinEntrega() {
	if b.sinEntregaLimpio {
		return
	}
	b.sinEntregaLimpio = true
	if err := LimpiarSinEntrega(); err != nil {
		b.logf("no se limpió el push sin entrega: %v", err)
	}
}

// latir da el latido en segundo plano con lo consumido desde el anterior.
func (b *Bucle) latir(ctx context.Context) {
	mensajes := min(b.mensajes, maxMensajesLatido)
	consolaMin := min(int(b.consolaSeg/60), maxConsolaLatido)
	b.mensajes -= mensajes
	b.consolaSeg -= float64(consolaMin) * 60
	enCurso := EnCurso(b.ahora())
	go func() {
		c, cancelar := context.WithTimeout(ctx, 20*time.Second)
		defer cancelar()
		r := resultadoLatido{mensajes: mensajes, consolaMin: consolaMin}
		lh, ok := b.R.(latidoConHora)
		if ok {
			r.plan, r.desfase, r.conHora, r.err = lh.LatidoConHora(c, b.Cred.Topico, b.Cred.Firma, enCurso, consolaMin, mensajes)
		}
		if !ok {
			r.plan, r.err = b.R.Latido(c, b.Cred.Topico, b.Cred.Firma, enCurso, consolaMin, mensajes)
		}
		select {
		case b.latidos <- r:
		case <-ctx.Done():
		}
	}()
}

// alLatido usa lo que respondió el relay; si no lo recibió, devuelve lo consumido para el próximo.
func (b *Bucle) alLatido(r resultadoLatido) error {
	if errors.Is(r.err, ErrCredenciales) {
		b.logf("%v", r.err)
		return ErrCredenciales
	}
	if r.err != nil {
		b.mensajes += r.mensajes
		b.consolaSeg += float64(r.consolaMin) * 60
		b.logf("latido: %v", r.err)
		return nil
	}
	limiteAntes, proAntes := b.plan.LimiteProyectos(), b.plan.Pro()
	b.plan = r.plan
	b.guardarPlan()
	if err := GuardarLatidoConHora(b.ahora(), r.desfase, r.conHora); err != nil {
		b.logf("latido guardado: %v", err)
	}
	b.alCambiarPlan()
	if b.plan.Pro() != proAntes {
		b.marcar()
	}
	if b.plan.LimiteProyectos() != limiteAntes {
		b.marcar()
	}
	return nil
}

// guardarPlan deja el plan en plan.json si cambió: qdd consola panel y qdd remoto estado lo leen de ahí.
func (b *Bucle) guardarPlan() {
	j, _ := json.Marshal(b.plan)
	if string(j) == b.extras.plan {
		return
	}
	if err := GuardarPlan(b.plan, b.ahora()); err != nil {
		b.logf("plan: %v", err)
		return
	}
	b.extras.plan = string(j)
}

// EnCurso cuenta lo que corre ahora en todos los proyectos del registro: tareas «● running» y pedidos ejecutando. Con
// eso el relay avisa si el PC deja de latir con trabajo en curso.
func EnCurso(now time.Time) int {
	reg, err := registro.Leer()
	if err != nil {
		return 0
	}
	n := 0
	for _, p := range reg.Proyectos {
		n += len(estado.EnCurso(estado.LeerActividad(p.Ruta), now))
		for _, pd := range consola.PedidosA(p.Ruta, now) {
			if pd.Estado == consola.EstadoEjecutando {
				n++
			}
		}
	}
	return n
}
