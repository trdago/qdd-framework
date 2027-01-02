package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/estado"
	"github.com/qdd-framework/qdd/pkg/integration"
	"github.com/qdd-framework/qdd/pkg/modules"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// RFC 0006: 'qdd estado' lee, escribe y comprueba .qdd/project/estado.yaml y lo muestra en la consola (barra de estado y
// panel en vivo). Sus hooks reemplazan a los de la raíz: no escribe .qdd/working, no migra ni exige contexto, porque la
// barra de estado lo ejecuta a cada rato y no puede ensuciarla ni demorarla.

var (
	estadoFormato   string
	estadoAlcance   string
	estadoEtapas    string
	estadoDir       string
	estadoJSON      bool
	estadoResp      string
	estadoIntervalo time.Duration
	estadoCambio    estado.Cambio
	estadoBotones   string
	estadoAprobado  bool
	estadoMotivo    string
	estadoDescarta  bool
	estadoFin       bool
	estadoQuien     string
	estadoFuente    string
)

var estadoCmd = &cobra.Command{
	Use:        "estado",
	SuggestFor: []string{"status"},
	Short:      "Estado por tarea: la tabla de tareas × etapas del proyecto (RFC 0006)",
	Long: `Lee y escribe .qdd/project/estado.yaml (blueprint estado-por-tareas, antes estado-por-frente; destino «archivo»).

  qdd estado [--json]                imprime la tabla (markdown o mensajería, según la ficha; --json para un panel)
  qdd estado init                    crea el archivo con las etapas de la ficha
  qdd estado nueva "<nombre>" [--objetivo …] [--depende-de …]  crea una tarea; qdd le da el id y lo imprime
  qdd estado set <tarea> <etapa> <ok|espera|falla|na|sin-empezar> [--evidencia …] [--bloqueo … --de-quien … [--pide decidir|verificar|hacer]] [--verifica tipo:arg] [--falla …]
  qdd estado verificar [--si-toca]   revisa los ⏳ que se responden solos y pasa a ✅ los cumplidos
  qdd estado cerrar <tarea> --motivo "…" [--descartado]
  qdd estado activa <tarea> [--fin]  la tarea en curso: el panel la muestra «● running» (blueprint estado-por-tareas)
  qdd estado pulso [<tarea>] [--fuente agente|subagente|comando]  una señal de vida (sin tarea, la última activada)
  qdd estado check [--respuesta archivo.md] [--json]
  qdd estado statusline [--dir ruta] una línea para la barra de estado de la consola
  qdd estado watch                   panel en vivo (ponlo en un panel dividido de la terminal)`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error { return nil },
	PersistentPostRun: func(cmd *cobra.Command, args []string) {},
	Run:               runEstadoVer,
}

var estadoVerCmd = &cobra.Command{Use: "ver [tarea]", Short: "Imprime la tabla; con una tarea, solo esa con cada etapa", Args: cobra.MaximumNArgs(1), Run: runEstadoVer}

var estadoInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Crea .qdd/project/estado.yaml con las etapas de la ficha (o --etapas)",
	Run:   runEstadoInit,
}

var estadoSetCmd = &cobra.Command{
	Use:   "set <tarea> <etapa> <estado>",
	Short: "Actualiza una celda (crea la tarea solo con --nombre); valida antes de escribir",
	Args:  cobra.ExactArgs(3),
	Run:   runEstadoSet,
}

var estadoCerrarCmd = &cobra.Command{
	Use:   "cerrar <tarea>",
	Short: "Cierra (o descarta) una tarea con su motivo: una tarea nunca desaparece en silencio",
	Args:  cobra.ExactArgs(1),
	Run:   runEstadoCerrar,
}

var estadoActivaCmd = &cobra.Command{
	Use:   "activa <tarea>",
	Short: "Declara la tarea en curso (con --fin la apaga); se apaga sola a los 120 s sin pulsos",
	Args:  cobra.ExactArgs(1),
	Run:   runEstadoActiva,
}
var estadoPulsoCmd = &cobra.Command{
	Use:   "pulso [<tarea>]",
	Short: "Señal de vida de una tarea en curso (sin tarea, la última activada); para scripts, tests, deploys y workers",
	Args:  cobra.MaximumNArgs(1),
	Run:   runEstadoPulso,
}
var estadoCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Lector automático: escenarios EPF-C01…C07 (y EPF-A01 y EPF-C08 con --respuesta); sale con 1 si hay violaciones",
	Run:   runEstadoCheck,
}

var estadoStatuslineCmd = &cobra.Command{
	Use:   "statusline",
	Short: "Resumen de una línea para la barra de estado; nunca falla (sin archivo no imprime nada)",
	Run:   runEstadoStatusline,
}

var estadoWatchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Panel en vivo con la tabla, lo que espera cada ⏳ y las fallas (q o Ctrl-C para salir)",
	Run:   runEstadoWatch,
}

func init() {
	estadoCmd.PersistentFlags().StringVar(&estadoDir, "dir", "", "carpeta del proyecto (por defecto, la actual)")
	for _, c := range []*cobra.Command{estadoCmd, estadoVerCmd} {
		c.Flags().StringVar(&estadoFormato, "formato", "", "markdown | mensajeria (por defecto, el de la ficha)")
		c.Flags().StringVar(&estadoAlcance, "alcance", "", "abiertos | todos (por defecto, el de la ficha)")
		c.Flags().BoolVar(&estadoJSON, "json", false, "salida JSON para quien dibuja el estado (p. ej. el mod de Claude Code)")
	}
	estadoInitCmd.Flags().StringVar(&estadoEtapas, "etapas", "", "etapas separadas por coma (si la ficha dice «propias»)")
	f := estadoSetCmd.Flags()
	f.StringVar(&estadoCambio.Nombre, "nombre", "", "nombre de la tarea (al crearla o para renombrarla)")
	f.StringVar(&estadoCambio.Evidencia, "evidencia", "", "evidencia del ✅: commit, versión, n/n pruebas, id de corrida o lo que confirmó la persona")
	f.StringVar(&estadoCambio.Bloqueo, "bloqueo", "", "qué espera el ⏳")
	f.StringVar(&estadoCambio.DeQuien, "de-quien", "", "de quién lo espera el ⏳")
	f.StringVar(&estadoCambio.Pide, "pide", "", "un ⏳ que le pregunta algo a la persona: decidir | verificar | hacer")
	f.StringVar(&estadoCambio.ParaQue, "para-que", "", "una pregunta a la persona: «Para qué», el objetivo, sin códigos ni el chat")
	f.StringVar(&estadoCambio.Espero, "espero", "", "una pregunta a la persona: «Qué espero de ti», qué hace o responde")
	f.StringVar(&estadoBotones, "opciones", "", "un ⏳ que pide decidir: sus botones, «A | B | C» (de 2 a 6)")
	f.StringVar(&estadoCambio.Falla, "falla", "", "la falla del ❌, nombrada")
	f.StringVar(&estadoCambio.RequiereAprobacion, "requiere-aprobacion", "", "quién debe aprobar antes de pasar a ✅")
	f.BoolVar(&estadoAprobado, "aprobado", false, "pide la aprobación a la persona: deja un pedido 🔑 con qdd estado aprobar (la IA nunca aprueba)")
	f.BoolVar(&estadoCambio.AunqueExista, "aunque-exista", false, "con --nombre: la crea aunque se parezca a una tarea abierta")
	estadoCerrarCmd.Flags().StringVar(&estadoMotivo, "motivo", "", "por qué se cierra (obligatorio)")
	estadoCerrarCmd.Flags().BoolVar(&estadoDescarta, "descartado", false, "se descarta en vez de cerrarse")
	estadoActivaCmd.Flags().BoolVar(&estadoFin, "fin", false, "apaga la tarea en vez de declararla en curso")
	estadoActivaCmd.Flags().StringVar(&estadoQuien, "quien", "", "quién la trabaja (opcional, p. ej. claude-code)")
	estadoPulsoCmd.Flags().StringVar(&estadoFuente, "fuente", estado.FuenteComando, "agente | subagente | comando")
	estadoCheckCmd.Flags().StringVar(&estadoResp, "respuesta", "", "archivo con la respuesta o el reporte (EPF-A01 y EPF-C08)")
	estadoCheckCmd.Flags().BoolVar(&estadoJSON, "json", false, "salida JSON")
	estadoWatchCmd.Flags().DurationVar(&estadoIntervalo, "intervalo", time.Second, "cada cuánto revisa si el archivo cambió")

	estadoCmd.AddCommand(estadoAprobarCmd)
	estadoCmd.AddCommand(estadoVerCmd, estadoInitCmd, estadoSetCmd, estadoCerrarCmd, estadoActivaCmd, estadoPulsoCmd, estadoCheckCmd, estadoStatuslineCmd, estadoWatchCmd)
	rootCmd.AddCommand(estadoCmd)
}

func estadoRaiz() string {
	dir := estadoDir
	if dir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "."
		}
		dir = cwd
	}
	if raiz := estado.BuscarRaiz(dir); raiz != "" {
		return raiz
	}
	return integration.FindProjectRoot(dir)
}

func estadoOpciones(root string) map[string]string {
	m, ok := fichaDelEstado(root)
	if !ok {
		return map[string]string{}
	}
	return estado.Opciones(m.ObjetivoTecnologico.Decisiones)
}

// fichaDelEstado busca la ficha por el blueprint que la generó (un proyecto migrado conserva el id de su módulo) y,
// si no, por los ids de esos blueprints.
func fichaDelEstado(root string) (modules.Module, bool) {
	if m, ok := blueprints.FichaDeBlueprint(root, estado.Blueprints...); ok {
		return m, true
	}
	for _, id := range estado.Blueprints {
		if m, ok := modules.Find(root, id); ok {
			return m, true
		}
	}
	return modules.Module{}, false
}

func salirCon(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "[!] "+format+"\n", a...)
	os.Exit(1)
}

func cargarEstado(root string) estado.Estado {
	e, err := estado.Load(root)
	if os.IsNotExist(err) {
		salirCon("%v", estado.ErrSinArchivo)
	}
	if err != nil {
		salirCon("%v", err)
	}
	return e
}

func runEstadoVer(cmd *cobra.Command, args []string) {
	root := estadoRaiz()
	e := cargarEstado(root)
	if len(args) == 1 {
		verUnaTarea(e, args[0])
		return
	}
	if estadoJSON {
		out, _ := json.Marshal(estado.Datos(e, time.Now()))
		fmt.Println(string(out))
		return
	}
	op := estadoOpciones(root)
	formato := primero(estadoFormato, op["formato"], "markdown")
	alcance := estado.Alcance(primero(estadoAlcance, op["alcance"], string(estado.AlcanceAbiertos)))
	if formato == "mensajeria" {
		fmt.Print(estado.Mensajeria(e, time.Now(), alcance))
		return
	}
	fmt.Print(estado.Markdown(e, time.Now(), alcance))
}

// verUnaTarea imprime solo esa tarea (MEJ-107); una que no existe sale con el error que sugiere la más parecida.
func verUnaTarea(e estado.Estado, ref string) {
	out, err := e.UnaTarea(ref)
	if err != nil {
		salirCon("%v", err)
	}
	fmt.Print(out)
}

func primero(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}

func runEstadoInit(cmd *cobra.Command, args []string) {
	root := estadoRaiz()
	etapas := estado.EtapasDe(estadoOpciones(root)["etapas"])
	if estadoEtapas != "" {
		etapas = etapasDeLaOpcion(estadoEtapas)
	}
	if len(etapas) == 0 {
		salirCon("faltan las etapas, las columnas del tablero: ninguna ficha (%s) las define. Elige las tuyas: %s", strings.Join(estado.Blueprints, " o "), estado.ComandoInit)
	}
	if err := estado.Init(root, etapas, time.Now()); err != nil {
		salirCon("%v", err)
	}
	fmt.Printf("[+] %s creado con las etapas: %s\n", estado.Ruta, strings.Join(etapas, " · "))
}

// etapasDeLaOpcion lee --etapas "A, B,C": sin espacios alrededor y sin etapas vacías.
func etapasDeLaOpcion(opcion string) []string {
	var etapas []string
	for _, s := range strings.Split(opcion, ",") {
		if t := strings.TrimSpace(s); t != "" {
			etapas = append(etapas, t)
		}
	}
	return etapas
}

func runEstadoSet(cmd *cobra.Command, args []string) {
	c := estadoCambio
	c.Frente, c.Etapa, c.Estado = args[0], args[1], args[2]
	c.PideAprobacion = estadoAprobado
	c.Opciones = estado.ListaDeOpciones(estadoBotones)
	if falta := estado.FaltaAlEscribir(c); falta != "" {
		salirCon("%s", falta)
	}
	if err := estado.Set(estadoRaiz(), c, time.Now()); err != nil {
		salirCon("%v", err)
	}
	fmt.Printf("[+] %s › %s = %s\n", c.Frente, c.Etapa, estado.NormalizarEstado(c.Estado))
	if !estadoAprobado {
		return
	}
	comando, err := pedirAprobacion(estadoRaiz(), c.Frente, c.Etapa, time.Now())
	if err != nil {
		salirCon("%v", err)
	}
	fmt.Printf("[i] La aprobación la da la persona: quedó en el panel «%s».\n", comando)
}

func runEstadoCerrar(cmd *cobra.Command, args []string) {
	if err := estado.Cerrar(estadoRaiz(), args[0], estadoMotivo, estadoDescarta, time.Now()); err != nil {
		salirCon("%v", err)
	}
	fmt.Printf("[+] %s cerrado: %s\n", args[0], estadoMotivo)
}

// textoSinPersona: en claude -p nadie mira el panel; declarar la tarea solo sumaría vueltas a la sesión (MEJ-133).
const textoSinPersona = "sin persona (claude -p): nadie mira el panel, así que no hace falta declarar la tarea; sigue con el trabajo"

func runEstadoActiva(cmd *cobra.Command, args []string) {
	if modules.SinPersona(os.Getenv) {
		fmt.Println("[i] " + textoSinPersona)
		return
	}
	root := estadoRaiz()
	if estadoFin {
		if err := estado.Terminar(root, args[0]); err != nil {
			salirCon("%v", err)
		}
		fmt.Printf("[+] %s ya no está en curso\n", args[0])
		return
	}
	if err := estado.Activar(root, args[0], estadoQuien, time.Now()); err != nil {
		salirCon("%v", err)
	}
	fmt.Printf("[+] %s en curso: el panel la muestra «● running»; se apaga sola a los %d s sin pulsos\n", args[0], int(estado.VidaActividad.Seconds()))
}

// runEstadoPulso no imprime nada si no hay tarea en curso: lo llaman el mod en cada herramienta y los scripts. Un pulso
// que no se puede anotar lo dice y sale con 0: un script con set -e no se corta por su señal de vida (FND-275).
func runEstadoPulso(cmd *cobra.Command, args []string) {
	id := ""
	if len(args) == 1 {
		id = args[0]
	}
	root := estadoRaiz()
	// Un pulso es el agente trabajando: es uso real de qdd aunque no haya tarea en curso.
	registrarUso(root)
	if _, err := estado.Pulsar(root, id, estadoFuente, time.Now()); err != nil {
		fmt.Fprintf(os.Stderr, "[!] pulso no anotado: %v\n", err)
	}
}

func runEstadoCheck(cmd *cobra.Command, args []string) {
	root := estadoRaiz()
	e := cargarEstado(root)
	vs := estado.Check(e, estado.Anterior(root))
	if estadoResp != "" {
		data, err := os.ReadFile(estadoResp)
		if err != nil {
			salirCon("no se pudo leer la respuesta: %v", err)
		}
		vs = append(vs, estado.CheckRespuesta(e, string(data), time.Now())...)
	}
	sinPregunta := consola.EsperasSinPregunta(root, time.Now())
	trasPedido := consola.EsperasTrasPedido(root, time.Now())
	trasRetiro := consola.EsperasTrasRetiro(root, time.Now())
	desfasadas := estado.Desfasadas(e)
	commits := estado.CommitsDesdeSuCelda(root, e)
	if estadoJSON {
		revision := []string{}
		if estadoResp == "" {
			revision = []string{"EPF-C08"}
		}
		out, _ := json.MarshalIndent(map[string]any{"violaciones": vs, "revision_humana": revision, "esperas_sin_pregunta": append([]consola.EsperaSinPregunta{}, sinPregunta...), "esperas_tras_pedido": append([]consola.EsperaSinPregunta{}, trasPedido...), "esperas_tras_retiro": append([]consola.EsperaSinPregunta{}, trasRetiro...), "tareas_desfasadas": desfasadas, "commits_desde_su_celda": commits}, "", "  ")
		fmt.Println(string(out))
		salirSiHay(vs)
		return
	}
	for _, v := range vs {
		fmt.Println(v.String())
	}
	if len(vs) == 0 {
		fmt.Printf("[✓] %s cumple EPF-C01…C07", estado.Ruta)
		if estadoResp != "" {
			fmt.Println(", EPF-A01 y EPF-C08 (el texto afirma lo mismo que la tabla).")
			salirSiHay(vs)
			return
		}
		fmt.Println(". EPF-C08 (texto y tabla no se contradicen) se revisa con --respuesta <reporte>.")
	}
	avisarEsperasSinPregunta(os.Stdout, sinPregunta)
	avisarEsperasTrasPedido(os.Stdout, trasPedido)
	avisarEsperasTrasRetiro(os.Stdout, trasRetiro)
	avisarDesfasadas(os.Stdout, desfasadas)
	avisarCommitsEnTareas(os.Stdout, commits)
	salirSiHay(vs)
}

// avisarCommitsEnTareas avisa, sin bloquear, de las tareas con commits en las rutas de su ficha desde su última celda
// (RFC 0017 §2): un commit que no cambia lo que falta también cuenta, por eso no bloquea.
func avisarCommitsEnTareas(salida io.Writer, c estado.CommitsEnTareas) {
	if len(c.Tareas) == 0 && !c.SoloFoco {
		return
	}
	if len(c.Tareas) > 0 {
		fmt.Fprintf(salida, "[i] Tareas con commits nuevos en su módulo: %d. Si cambian lo que falta, actualiza sus celdas con qdd estado set:\n", len(c.Tareas))
	}
	for _, t := range c.Tareas {
		fmt.Fprintf(salida, "    %s\n", t.Linea())
	}
	if c.SoloFoco {
		fmt.Fprintln(salida, "[i] Commits por tarea: se revisaron solo las del objetivo en foco (git log tardó más de lo previsto).")
	}
}

// avisarDesfasadas avisa, sin bloquear, de las tareas cuya tabla ya no dice lo que pasa (MEJ-010).
func avisarDesfasadas(salida io.Writer, d estado.TareasDesfasadas) {
	if len(d.Listas) > 0 {
		fmt.Fprintf(salida, "[i] Tareas con todo listo que siguen abiertas: %d. Si no falta nada, ciérralas con qdd estado cerrar <id>; si falta algo, agrégalo a la tabla: %s\n", len(d.Listas), strings.Join(d.Listas, ", "))
	}
	if len(d.CerradasConEspera) > 0 {
		fmt.Fprintf(salida, "[i] Tareas cerradas o descartadas que conservan un ⏳: %d. Ya no cuenta como espera; si aún falta algo, ábrelo con qdd estado nueva: %s\n", len(d.CerradasConEspera), strings.Join(d.CerradasConEspera, ", "))
	}
}

// avisarEsperasSinPregunta avisa, sin bloquear, de los ⏳ de la persona que no le llegan como pregunta.
func avisarEsperasSinPregunta(salida io.Writer, esperas []consola.EsperaSinPregunta) {
	if len(esperas) == 0 {
		return
	}
	fmt.Fprintf(salida, "[i] ⏳ de la persona que no le llegan como pregunta: %d. Si le pides algo, escríbelo como ¿…? o nombra su pedido con [tecla]; si es una nota de avance, déjala:\n", len(esperas))
	for _, e := range esperas {
		fmt.Fprintf(salida, "    %s\n", e.Linea())
	}
}

// avisarEsperasTrasPedido avisa, sin bloquear, de los ⏳ de la persona que esperan un pedido que ya terminó (FND-176).
func avisarEsperasTrasPedido(salida io.Writer, esperas []consola.EsperaSinPregunta) {
	if len(esperas) == 0 {
		return
	}
	fmt.Fprintf(salida, "[i] ⏳ de la persona cuyo pedido ya terminó: %d. El teléfono ya no los pregunta; refleja lo que pasó con qdd_estado set:\n", len(esperas))
	for _, e := range esperas {
		fmt.Fprintf(salida, "    %s\n", e.Linea())
	}
}

// avisarEsperasTrasRetiro avisa, sin bloquear, de los ⏳ de la persona que nombran un pedido retirado (MEJ-085).
func avisarEsperasTrasRetiro(salida io.Writer, esperas []consola.EsperaSinPregunta) {
	if len(esperas) == 0 {
		return
	}
	fmt.Fprintf(salida, "[i] ⏳ de la persona cuyo pedido se retiró (su tarea siguió cambiando): %d. El teléfono ya no los pregunta; si todavía va, pídelo de nuevo; si no, actualiza el ⏳ con qdd_estado set:\n", len(esperas))
	for _, e := range esperas {
		fmt.Fprintf(salida, "    %s\n", e.Linea())
	}
}

func salirSiHay(vs []estado.Violacion) {
	if len(vs) > 0 {
		os.Exit(1)
	}
}

// runEstadoStatusline nunca falla ni escribe en stderr, y no tarda más de 50 ms: si algo sale mal, la barra no
// muestra el segmento.
func runEstadoStatusline(cmd *cobra.Command, args []string) {
	dir := estadoDir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	linea := make(chan string, 1)
	go func() {
		defer func() { _ = recover() }()
		linea <- estado.StatuslineDir(dir, time.Now())
	}()
	select {
	case l := <-linea:
		if l != "" {
			fmt.Print(l)
		}
	case <-time.After(50 * time.Millisecond):
	}
}
