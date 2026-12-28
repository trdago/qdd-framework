package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/certificaciones"
	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/estado"
	"github.com/qdd-framework/qdd/pkg/findings"
	"github.com/qdd-framework/qdd/pkg/foto"
	"github.com/qdd-framework/qdd/pkg/herramientas"
	"github.com/qdd-framework/qdd/pkg/integration"
	"github.com/qdd-framework/qdd/pkg/qcl/benchmark"
	"github.com/qdd-framework/qdd/pkg/qcl/wisdom"
	"github.com/qdd-framework/qdd/pkg/terminal"
	"github.com/qdd-framework/qdd/pkg/uso"
	"github.com/qdd-framework/qdd/ui"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var autoFix bool

type CheckItem struct {
	Name    string
	Success bool
	Error   string
}

type CheckGroup struct {
	Name  string
	Items []*CheckItem
}

type Checklist struct {
	Groups []*CheckGroup
}

func (c *Checklist) HasFailures() bool {
	for _, g := range c.Groups {
		for _, item := range g.Items {
			if !item.Success {
				return true
			}
		}
	}
	return false
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Verifica que el entorno QDD esté completamente funcional (Checklist Determinista)",
	Long:  `Ejecuta pruebas deterministas para asegurar que la estructura y las integraciones del framework QDD están operando correctamente, evaluando de forma rígida cada aspecto del framework.`,
	Run: func(cmd *cobra.Command, args []string) {
		if doctorTodosFlag {
			correrDoctorTodos()
			return
		}
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Printf("[!] Error obteniendo directorio actual: %v\n", err)
			os.Exit(1)
		}
		cwd = integration.FindProjectRoot(cwd)

		checklist := runDeterministicChecks(cwd)
		if autoFix && checklist.HasFailures() {
			fmt.Println("[!] Doctor: Detectadas anomalías, ejecutando reparaciones selectivas...")
			runSelectiveFixes(cwd, checklist)
			fmt.Println()
			checklist = runDeterministicChecks(cwd) // Re-evaluar post-reparación
		}

		printChecklist(checklist)
		generateReport(cwd, checklist)

		if checklist.HasFailures() {
			fmt.Println("\n[-] QDD Doctor detectó anomalías estructurales.")
			if !autoFix {
				fmt.Println("    Ejecuta `qdd doctor --fix` para intentar repararlas automáticamente.")
			}
			os.Exit(1)
		}

		fmt.Println("\n[+] QDD Doctor: Todo el entorno se encuentra 100% operativo y sincronizado.")
	},
}

func init() {
	doctorCmd.Flags().BoolVarP(&autoFix, "fix", "f", false, "Intenta auto-reparar los archivos o configuraciones del core dañadas")
	rootCmd.AddCommand(doctorCmd)
}

func runDeterministicChecks(projectPath string) *Checklist {
	list := &Checklist{}
	list.Groups = append(list.Groups, buildGroup1Checks(projectPath))
	list.Groups = append(list.Groups, buildGroup2Checks(projectPath))
	list.Groups = append(list.Groups, buildGroup3Checks(projectPath))
	list.Groups = append(list.Groups, buildBlueprintChecks(projectPath))
	list.Groups = append(list.Groups, buildRegistrosChecks(projectPath))
	if g := buildConsolaChecks(projectPath); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildHerramientasChecks(projectPath); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildIncidentesChecks(); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildRemotoChecks(); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildMejorasChecks(projectPath); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildVerificacionesChecks(projectPath); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildPoliticasChecks(projectPath); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildGoalChecks(projectPath); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildBaulChecks(projectPath); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildMovilChecks(projectPath, time.Now()); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildFlujosChecks(projectPath); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildFlujosCompartidosChecks(projectPath, time.Now()); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildPuertasChecks(projectPath); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	if g := buildQuitarChecks(); len(g.Items) > 0 {
		list.Groups = append(list.Groups, g)
	}
	return list
}

// grupoHerramientas revisa las herramientas del panel (RFC 0011), si el proyecto tiene alguna. No se reparan solas:
// cada falla dice qué hacer.
const grupoHerramientas = "7. Herramientas del panel (qdd herramienta)"

func buildHerramientasChecks(projectPath string) *CheckGroup {
	g := &CheckGroup{Name: grupoHerramientas}
	for _, d := range herramientas.Diagnosticar(projectPath) {
		g.Items = append(g.Items, &CheckItem{Name: d.Nombre, Success: d.OK, Error: d.Detalle})
	}
	return g
}

// nombreClaveLarga es el chequeo de FND-334: lo local con la clave de antes, sin tope de largo.
const nombreClaveLarga = "Clave local del proyecto (80 caracteres como máximo)"

// grupoConsola revisa el panel y la barra de QDD en Claude Code, solo si se activaron en esta máquina (RFC 0006 §3.6).
const grupoConsola = "6. Consola de Claude Code (qdd consola)"

// La cola de pedidos se revisa con la consola activa o si tiene pedidos fuera de lugar (FND-081).
func buildConsolaChecks(projectPath string) *CheckGroup {
	g := &CheckGroup{Name: grupoConsola}
	diagnostico := consolaActual().Diagnosticar()
	for _, d := range diagnostico {
		g.Items = append(g.Items, &CheckItem{Name: d.Nombre, Success: d.OK, Error: d.Detalle})
	}
	if cola := consola.DiagnosticarCola(projectPath); len(g.Items) > 0 || !cola.OK {
		g.Items = append(g.Items, &CheckItem{Name: cola.Nombre, Success: cola.OK, Error: cola.Detalle})
	}
	if largas := estado.ClavesLargas(projectPath); len(largas) > 0 {
		g.Items = append(g.Items, &CheckItem{Name: nombreClaveLarga, Success: false, Error: fmt.Sprintf("%d archivo(s) locales del proyecto siguen con la clave de más de %d caracteres, que el relay rechaza (FND-334). 'qdd doctor --fix' los renombra a la clave nueva", len(largas), estado.MaxClave)})
	}
	activa := len(diagnostico) > 0
	if item := checkUso(); activa || !item.Success {
		g.Items = append(g.Items, item)
	}
	if activa {
		g.Items = append(g.Items, checkModo(projectPath))
		g.Items = append(g.Items, checkFoto())
		g.Items = append(g.Items, checkEfectos())
		if item := checkSesionLate(projectPath, time.Now()); item != nil {
			g.Items = append(g.Items, item)
		}
	}
	if item := checkTranscripcion(tablaDeProcesos()); activa || !item.Success {
		g.Items = append(g.Items, item)
	}
	if item := checkMCPAlDia(projectPath); item != nil {
		g.Items = append(g.Items, item)
	}
	if item := checkTerminal(); item != nil {
		g.Items = append(g.Items, item)
	}
	if item := checkRendimiento(); activa || !item.Success {
		g.Items = append(g.Items, item)
	}
	return g
}

const nombreTerminal = "Terminal donde se dibuja el panel"

// terminalActual: la terminal de este proceso y si su salida es una ventana (no un CI, un script ni una IA).
var terminalActual = func() (terminal.Terminal, bool) {
	return terminal.Detectar(runtime.GOOS, os.Getenv), term.IsTerminal(int(os.Stdout.Fd()))
}

// checkTerminal falla solo con la persona mirando la consola antigua de Windows (FND-413): no se repara sola, dice
// qué terminal abrir.
func checkTerminal() *CheckItem {
	t, aLaVista := terminalActual()
	if !aLaVista || t.Aviso() == "" {
		return nil
	}
	return &CheckItem{Name: nombreTerminal, Error: t.Aviso()}
}

const nombreUso = "Uso real medido de qdd (VER-05)"

// checkUso dice cuánto se usó la versión que corre; un registro ilegible es una falla que --fix aparta.
func checkUso() *CheckItem {
	_, ilegibles := uso.Todas()
	if len(ilegibles) > 0 {
		return &CheckItem{Name: nombreUso, Error: "registro ilegible (no suma): " + strings.Join(ilegibles, ", ")}
	}
	total, _ := uso.Total(Version)
	return &CheckItem{Name: nombreUso, Success: true, Error: strings.TrimPrefix(Version, "v") + ": " + duracion(total) + " de uso real (qdd uso)"}
}

// checkModo muestra el modo de permisos de la IA del último mensaje (qdd consola ciclo); sin medir no es una falla.
func checkModo(projectPath string) *CheckItem {
	modo, visto := modoDeLaIA(projectPath)
	if modo == "" {
		return &CheckItem{Name: "Modo de permisos de la IA", Success: true, Error: "sin medir: el panel lo anota con cada mensaje"}
	}
	return &CheckItem{Name: "Modo de permisos de la IA", Success: true, Error: modo + " (visto a las " + visto + ")"}
}

// nombreFoto es el nombre del check de qdd foto en doctor.
const nombreFoto = "Imágenes a la consola (qdd foto)"

// checkFoto dice con qué se lee el portapapeles en este sistema; si falta la herramienta, qué instalar.
func checkFoto() *CheckItem {
	ok, texto := foto.Diagnostico(foto.EntornoReal(runtime.GOOS), exec.LookPath)
	return &CheckItem{Name: nombreFoto, Success: ok, Error: texto}
}

// repairConsola repara lo que falló: la cola se junta sin reactivar la consola, y la consola se reactiva solo si
// falló algo de ella.
func repairConsola(projectPath string, g *CheckGroup) {
	consolaFalla := false
	for _, item := range g.Items {
		if item.Success {
			continue
		}
		if item.Name == nombreFoto {
			fmt.Println("  [i] " + item.Error + " (qdd no instala paquetes del sistema)")
			continue
		}
		if item.Name == nombreEfectos {
			repararEfectos()
			continue
		}
		if item.Name == nombreTerminal {
			fmt.Println("  [i] " + item.Error + " (doctor no cambia tu terminal)")
			continue
		}
		if item.Name == nombreSesionLate {
			fmt.Println("  [i] " + item.Error + " (doctor no reinicia la sesión ni el panel)")
			continue
		}
		if item.Name == nombreUso {
			fmt.Println("  [~] Apartando los registros de uso ilegibles...")
			hecho, err := uso.ApartarIlegibles()
			imprimirReparado(hecho, err)
			registrarAutorreparacion("doctor: "+nombreUso, "un registro de uso que escribió QDD estaba ilegible", hecho)
			continue
		}
		if item.Name == nombreClaveLarga {
			fmt.Println("  [~] Renombrando lo local a la clave de 80 caracteres...")
			hecho, err := estado.MigrarClavesLargas(projectPath)
			imprimirReparado(hecho, err)
			registrarAutorreparacion("doctor: "+nombreClaveLarga, "lo local del proyecto seguía con la clave larga que el relay rechaza", hecho)
			continue
		}
		if item.Name == consola.DiagnosticarCola(projectPath).Nombre {
			fmt.Println("  [~] Juntando la cola de pedidos del panel...")
			hecho, err := consola.RepararCola(projectPath)
			imprimirReparado(hecho, err)
			registrarAutorreparacion("doctor: cola de pedidos del panel", "la cola de pedidos del panel estaba partida o ilegible", hecho)
			continue
		}
		consolaFalla = true
	}
	if !consolaFalla {
		return
	}
	fmt.Println("  [~] Reparando la consola de Claude Code...")
	imprimirReparado(consolaActual().Reparar())
}

func imprimirReparado(hecho []string, err error) {
	for _, h := range hecho {
		fmt.Printf("      %s\n", h)
	}
	if err != nil {
		fmt.Printf("      [!] %v\n", err)
	}
}

// grupoBlueprints nombra el grupo de doctor que revisa los blueprints de la
// organización (RFC 0004).
const grupoBlueprints = "4. Blueprints de la organización"

func buildBlueprintChecks(projectPath string) *CheckGroup {
	g := &CheckGroup{Name: grupoBlueprints}
	for _, d := range blueprints.Diagnosticar(projectPath) {
		g.Items = append(g.Items, &CheckItem{Name: d.Nombre, Success: d.OK, Error: d.Detalle})
	}
	return g
}

// repairBlueprints repara los blueprints una sola vez por ejecución, aunque
// fallen varios de sus diagnósticos.
func repairBlueprints(projectPath string, g *CheckGroup) {
	if !groupHasFailures(g) {
		return
	}
	fmt.Println("  [~] Reparando los blueprints de la organización...")
	for _, accion := range blueprints.Reparar(projectPath) {
		fmt.Printf("      %s\n", accion)
	}
}

func groupHasFailures(g *CheckGroup) bool {
	for _, item := range g.Items {
		if !item.Success {
			return true
		}
	}
	return false
}

// grupoRegistros revisa que los findings y las certificaciones del proyecto
// digan su estado, porque de eso salen los indicadores (FND-061).
const grupoRegistros = "5. Findings y certificaciones del proyecto"

const (
	itemFindingsSinEstado        = "Findings con estado (open | resolved | wontfix)"
	itemFindingsNoCanonicos      = "Estado de los findings escrito en su forma canónica"
	itemCertificacionesSinEstado = "Certificaciones del proyecto con estado"
	itemTareasFantasma           = "Tareas del estado sin duplicar ni creadas por un id equivocado (FND-109)"
)

func buildRegistrosChecks(projectPath string) *CheckGroup {
	sinEstado := archivosDeFindings(findings.PorDecidir(projectPath))
	noCanonicos := archivosDeFindings(findings.NoCanonicos(projectPath))
	var certs []string
	for _, c := range certificaciones.PorDecidir(projectPath) {
		certs = append(certs, c.Archivo)
	}
	return &CheckGroup{Name: grupoRegistros, Items: []*CheckItem{
		itemDeRegistros(itemFindingsSinEstado, sinEstado,
			"Decide su estado y escríbelo en el campo status (open, resolved o wontfix); doctor no lo infiere"),
		itemDeRegistros(itemFindingsNoCanonicos, noCanonicos,
			"Escríbelo en minúscula con un valor canónico; 'qdd doctor --fix' lo corrige"),
		itemDeRegistros(itemCertificacionesSinEstado, certs,
			"Declara su estado en el campo status (certified, failed o pending); doctor no lo infiere"),
		itemDeRegistros(itemTareasFantasma, tareasFantasma(projectPath),
			"Si sobra, pasa su avance a la buena y ciérrala con 'qdd estado cerrar <id> --descartado --motivo \"duplicada de …\"'; si es buena, dale nombre con 'qdd estado tarea <id> --nombre \"…\"'. Doctor no decide cuál es la buena"),
	}}
}

// tareasFantasma: lo que estado.Sospechosas ve en el estado del proyecto (nada si no hay estado legible).
func tareasFantasma(projectPath string) []string {
	e, err := estado.Load(projectPath)
	if err != nil {
		return nil
	}
	return estado.Sospechosas(e)
}

func archivosDeFindings(fs []findings.Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Archivo)
	}
	return out
}

func itemDeRegistros(nombre string, archivos []string, accion string) *CheckItem {
	item := &CheckItem{Name: nombre, Success: len(archivos) == 0}
	if item.Success {
		return item
	}
	item.Error = fmt.Sprintf("%s: %s", accion, strings.Join(archivos, ", "))
	return item
}

func repairFindingsNoCanonicos(projectPath, qddDir string) {
	fmt.Println("  [~] Escribiendo el estado de los findings en su forma canónica...")
	cambiados, err := findings.EscribirCanonicos(projectPath)
	for _, a := range cambiados {
		fmt.Printf("      %s\n", a)
	}
	if err != nil {
		fmt.Printf("      [!] %v\n", err)
	}
}

// Los grupos 1 a 3 del doctor: lo que qdd init deja en el proyecto, junto con las puertas (FND-325).
const (
	grupoEstructura = "1. Estructura de Archivos y Carpetas Base"
	grupoIA         = "2. Infraestructura de IA y MCP"
	grupoDashboard  = "3. Dashboard y Entorno Nativo"
)

func buildGroup1Checks(projectPath string) *CheckGroup {
	g1 := &CheckGroup{Name: grupoEstructura}
	qddDir := filepath.Join(projectPath, ".qdd")
	g1.Items = append(g1.Items, checkDir(qddDir, "Directorio raíz .qdd/"))
	g1.Items = append(g1.Items, checkDir(filepath.Join(qddDir, "core"), "Directorio base .qdd/core/"))
	g1.Items = append(g1.Items, checkDir(filepath.Join(qddDir, "project"), "Directorio de proyecto .qdd/project/"))
	g1.Items = append(g1.Items, checkFile(filepath.Join(qddDir, "config.yaml"), "Configuración base config.yaml"))
	g1.Items = append(g1.Items, checkFile(filepath.Join(qddDir, "state.json"), "Estado de proyecto state.json"))
	return g1
}

func buildGroup2Checks(projectPath string) *CheckGroup {
	g2 := &CheckGroup{Name: grupoIA}
	g2.Items = append(g2.Items, checkFile(filepath.Join(projectPath, ".cursor", "mcp.json"), "Integración Cursor (.cursor/mcp.json)"))
	g2.Items = append(g2.Items, checkFile(filepath.Join(projectPath, ".clauderc"), "Integración Claude (.clauderc)"))
	g2.Items = append(g2.Items, checkFile(filepath.Join(projectPath, ".antigravityrules"), "Integración Antigravity (.antigravityrules)"))
	g2.Items = append(g2.Items, itemsMCP(projectPath)...)
	g2.Items = append(g2.Items, checkBloquesDeReglas(projectPath))
	g2.Items = append(g2.Items, checkReglasUnaVez(projectPath))

	wisdomCheck := &CheckItem{Name: "Conexión a Cloud Wisdom (Oráculo AI)", Success: true, Error: "Offline (Graceful Degradation)"}
	wClient := wisdom.NewClient(projectPath)
	manifest, err := wClient.FetchRulesManifest(context.Background())
	if err == nil && manifest != nil {
		wisdomCheck.Error = "Conectado"
	}
	g2.Items = append(g2.Items, wisdomCheck)
	return g2
}

func buildGroup3Checks(projectPath string) *CheckGroup {
	g3 := &CheckGroup{Name: grupoDashboard}
	g3.Items = append(g3.Items, buildDashboardCheck())
	g3.Items = append(g3.Items, buildHistoryCheck(projectPath))
	return g3
}

func buildDashboardCheck() *CheckItem {
	dashCheck := &CheckItem{Name: "Assets estáticos del Dashboard (Vue) embebidos", Success: false, Error: "No se encontró el subdirectorio 'dist' en el binario"}
	distFs, err := fs.Sub(ui.StaticFiles, "dist")

	if err == nil {
		dashCheck.Error = "index.html ausente en la compilación embebida"
		_, errHtml := fs.Stat(distFs, "index.html")
		if errHtml == nil {
			dashCheck.Success = true
			dashCheck.Error = "Embebido correctamente"
		}
	}
	return dashCheck
}

func buildHistoryCheck(projectPath string) *CheckItem {
	historyCheck := &CheckItem{Name: "Contrato de Historial (cognitive_history.json)", Success: false, Error: "Archivo ausente"}
	historyPath := filepath.Join(projectPath, ".qdd", "project", "metrics", "cognitive_history.json")
	if fileExists(historyPath) {
		historyCheck.Error = "Archivo ausente o inválido"
		content, err := os.ReadFile(historyPath)
		if err == nil {
			var arr []interface{}
			historyCheck.Error = "Corrupción de JSON: no es un array válido"
			if err := json.Unmarshal(content, &arr); err == nil {
				historyCheck.Success = true
				historyCheck.Error = "Esquema JSON válido"
			}
			// Eventos del MCP de antes de FND-059 entre los certificados: --fix los pasa a mcp_eventos.json.
			if mezclado, _ := benchmark.Mezclado(projectPath); historyCheck.Success && mezclado {
				historyCheck.Success = false
				historyCheck.Error = "Trae eventos del MCP entre los certificados (FND-059): qdd doctor --fix los pasa a mcp_eventos.json"
			}
		}
	}
	return historyCheck
}

func checkDir(path, name string) *CheckItem {
	info, err := os.Stat(path)
	item := &CheckItem{Name: name, Success: false, Error: "Directorio ausente o inválido"}
	if os.IsNotExist(err) || !info.IsDir() {
		return item
	}
	item.Success = true
	item.Error = ""
	return item
}

// itemBloquesDeReglas revisa que las reglas de las IAs del proyecto sean las de este qdd (FND-126).
const itemBloquesDeReglas = "Reglas para las IAs al día (AGENTS.md y otros)"

func checkBloquesDeReglas(projectPath string) *CheckItem {
	viejos := integration.BloquesViejos(projectPath)
	if len(viejos) == 0 {
		return &CheckItem{Name: itemBloquesDeReglas, Success: true}
	}
	return &CheckItem{Name: itemBloquesDeReglas, Error: "Bloque de una versión anterior en " + strings.Join(viejos, ", ") + ": qdd doctor --fix lo renueva (conserva lo demás) y queda como cambio en git para commitear"}
}

// itemReglasUnaVez revisa que las reglas lleguen una sola vez: las IAs cargan también los AGENTS.md de las carpetas
// padre, y una copia del bloque ahí se suma a la del proyecto en cada sesión (MEJ-062).
const itemReglasUnaVez = "Reglas para las IAs una sola vez (sin copias en carpetas padre)"

func checkReglasUnaVez(projectPath string) *CheckItem {
	copias := integration.BloquesEnPadres(projectPath)
	if len(copias) == 0 {
		return &CheckItem{Name: itemReglasUnaVez, Success: true}
	}
	return &CheckItem{Name: itemReglasUnaVez, Error: "Copia del bloque de QDD en " + strings.Join(copias, ", ") + ": la IA la carga además de la del proyecto. qdd doctor --fix la saca de ahí (conserva lo demás y deja un respaldo .qdd-respaldo-<fecha> al lado)"}
}

func repairReglasUnaVez(projectPath, qddDir string) {
	fmt.Println("  [~] Quitando las copias del bloque de QDD de las carpetas padre...")
	quitados, err := integration.QuitarBloquesDePadres(projectPath, time.Now())
	for _, q := range quitados {
		fmt.Printf("      %s (respaldo al lado)\n", q)
	}
	if err != nil {
		fmt.Printf("  [!] %v\n", err)
	}
}

func checkFile(path, name string) *CheckItem {
	item := &CheckItem{Name: name, Success: false, Error: "Archivo no encontrado"}
	if !fileExists(path) {
		return item
	}
	item.Success = true
	item.Error = ""
	return item
}

func printChecklist(c *Checklist) {
	fmt.Println("=== QDD Framework Doctor: Deterministic Health Check ===")
	for _, g := range c.Groups {
		fmt.Printf("\n[%s]\n", g.Name)
		for _, item := range g.Items {
			printChecklistItem(item)
		}
	}
}

func printChecklistItem(item *CheckItem) {
	if !item.Success {
		fmt.Printf("  ❌ %s (%s)\n", item.Name, item.Error)
		return
	}
	extra := ""
	if item.Error != "" && item.Error != "Embebido correctamente" && item.Error != "Conectado" {
		extra = fmt.Sprintf(" (%s)", item.Error)
	}
	fmt.Printf("  ✅ %s%s\n", item.Name, extra)
}

// reportesDoctor son los reportes que se guardan por proyecto: los más viejos se borran.
const reportesDoctor = 20

// carpetaReportesDoctor está fuera del proyecto (FND-338): un reporte por corrida dentro del repositorio ensuciaba git
// status y cambiaba la huella del último audit, y nadie los leía.
func carpetaReportesDoctor(projectPath string) string {
	home, err := blueprints.Home()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "doctor", comprension.ClaveDelRepositorio(projectPath))
}

// podarReportesDoctor deja los últimos reportesDoctor: sus nombres llevan la fecha, así que el orden es el de los nombres.
func podarReportesDoctor(carpeta string) {
	reportes, _ := filepath.Glob(filepath.Join(carpeta, "report_*.md"))
	sort.Strings(reportes)
	for len(reportes) > reportesDoctor {
		_ = os.Remove(reportes[0])
		reportes = reportes[1:]
	}
}

func generateReport(projectPath string, c *Checklist) {
	evidenceDir := carpetaReportesDoctor(projectPath)
	if evidenceDir == "" {
		return
	}
	if err := os.MkdirAll(evidenceDir, 0o700); err != nil {
		return
	}
	defer podarReportesDoctor(evidenceDir)

	timestamp := time.Now().Format("2006-01-02_15-04-05")
	reportPath := filepath.Join(evidenceDir, fmt.Sprintf("report_%s.md", timestamp))

	content := "# QDD Doctor Report\n\n"
	content += fmt.Sprintf("Date: %s\n\n", time.Now().Format(time.RFC3339))

	for _, g := range c.Groups {
		content += generateGroupReport(g)
	}

	stateStr := "HEALTHY"
	if c.HasFailures() {
		stateStr = "CRITICAL_FAILURES"
	}
	content += fmt.Sprintf("\n**Estado Global:** %s\n", stateStr)

	_ = os.WriteFile(reportPath, []byte(content), 0o600)
}

func generateGroupReport(g *CheckGroup) string {
	content := fmt.Sprintf("## %s\n\n", g.Name)
	content += "| Validación | Estado | Detalle |\n"
	content += "|---|---|---|\n"
	for _, item := range g.Items {
		status := "✅ OK"
		detail := "-"
		if !item.Success {
			status = "❌ FAIL"
			detail = item.Error
		}
		if item.Success && item.Error != "" {
			detail = item.Error
		}
		content += fmt.Sprintf("| %s | %s | %s |\n", item.Name, status, detail)
	}
	content += "\n"
	return content
}

func runSelectiveFixes(projectPath string, checklist *Checklist) {
	qddDir := filepath.Join(projectPath, ".qdd")

	for _, g := range checklist.Groups {
		if g.Name == grupoBlueprints {
			repairBlueprints(projectPath, g)
			continue
		}
		if g.Name == grupoConsola {
			repairConsola(projectPath, g)
			continue
		}
		if g.Name == grupoHerramientas {
			continue
		}
		if g.Name == grupoRemoto {
			repairRemoto(g)
			continue
		}
		if g.Name == grupoFlujos {
			repairFlujos(projectPath, g)
			continue
		}
		if g.Name == grupoFlujosCompartidos {
			repairFlujosCompartidos(projectPath, g, time.Now())
			continue
		}
		if g.Name == grupoMovil {
			repairMovil(projectPath, g, time.Now())
			continue
		}
		if g.Name == grupoMejoras {
			repairMejoras(projectPath, g)
			continue
		}
		if g.Name == grupoGoal {
			repairGoal(projectPath, g)
			continue
		}
		if g.Name == grupoPoliticas {
			repairPoliticas(projectPath, g)
			continue
		}
		if g.Name == grupoPuertas {
			repairPuertas(projectPath, g)
			continue
		}
		if g.Name == grupoBaul {
			repairBaul(g)
			continue
		}
		if g.Name == grupoIncidentes {
			if groupHasFailures(g) {
				repairIncidentes()
			}
			continue
		}
		for _, item := range g.Items {
			if !item.Success {
				dispatchRepairCommand(item.Name, projectPath, qddDir)
			}
		}
	}
}

func dispatchRepairCommand(itemName, projectPath, qddDir string) {
	repairRegistry := map[string]func(string, string){
		"Directorio raíz .qdd/":                          repairDirs,
		"Directorio base .qdd/core/":                     repairDirs,
		"Directorio de proyecto .qdd/project/":           repairDirs,
		"Configuración base config.yaml":                 repairConfig,
		"Estado de proyecto state.json":                  repairState,
		"Integración Cursor (.cursor/mcp.json)":          repairMCP,
		"Integración Claude (.clauderc)":                 repairMCP,
		"Integración Antigravity (.antigravityrules)":    repairMCP,
		itemBloquesDeReglas:                              repairMCP,
		itemMCPClaude:                                    repairMCP,
		itemMCPOpenCode:                                  repairMCP,
		itemReglasUnaVez:                                 repairReglasUnaVez,
		"Assets estáticos del Dashboard (Vue) embebidos": repairAssets,
		"Contrato de Historial (cognitive_history.json)": repairHistory,
		itemFindingsNoCanonicos:                          repairFindingsNoCanonicos,
	}

	if handler, ok := repairRegistry[itemName]; ok {
		handler(projectPath, qddDir)
	}
}

func repairDirs(projectPath, qddDir string) {
	fmt.Println("  [~] Reconstruyendo directorios base...")
	_ = createQDDDirectories(qddDir)
}

func repairConfig(projectPath, qddDir string) {
	fmt.Println("  [~] Restaurando configuración base...")
	meta := detectProjectMetadata(projectPath)
	_ = createConfigFile(qddDir, meta)
}

func repairState(projectPath, qddDir string) {
	fmt.Println("  [~] Restaurando estado de proyecto...")
	_ = createStateFile(qddDir)
}

func repairMCP(projectPath, qddDir string) {
	fmt.Println("  [~] Sincronizando perfiles de IA (MCP)...")
	manager := integration.NewIntegrationManager()
	_ = manager.SyncAll(projectPath)
}

func repairAssets(projectPath, qddDir string) {
	fmt.Println("  [~] Desempaquetando assets nativos...")
	_ = unpackCoreAssets(qddDir)
}

func repairHistory(projectPath, qddDir string) {
	if mezclado, err := benchmark.Mezclado(projectPath); err == nil && mezclado {
		fmt.Println("  [~] Pasando los eventos del MCP a mcp_eventos.json (FND-059)...")
		_ = benchmark.SepararEventosMCP(projectPath)
		return
	}
	fmt.Println("  [~] Reparando contratos JSON del Dashboard...")
	repairDashboardContracts(projectPath)
}

// repairDashboardContracts deja un historial vacío. Uno ilegible se aparta antes como .ilegible: --fix no descarta
// información (FND-262).
func repairDashboardContracts(projectPath string) {
	historyPath := filepath.Join(projectPath, ".qdd", "project", "metrics", "cognitive_history.json")
	_ = os.MkdirAll(filepath.Dir(historyPath), 0755)
	if fileExists(historyPath) && os.Rename(historyPath, historyPath+".ilegible") != nil {
		return
	}
	_ = os.WriteFile(historyPath, []byte("[]"), 0644)
}

// RunDoctorCheck ejecuta las pruebas deterministas del framework y deja un reporte.
func RunDoctorCheck(projectPath string, autoFix bool) (bool, int) {
	checklist := revisarConDoctor(projectPath, autoFix)
	if checklist.HasFailures() {
		return false, countFailures(checklist)
	}
	return true, 0
}

// revisarConDoctor corre el checklist, repara con autoFix y deja el reporte; devuelve cómo quedó.
func revisarConDoctor(projectPath string, autoFix bool) *Checklist {
	checklist := runDeterministicChecks(projectPath)
	if autoFix && checklist.HasFailures() {
		runSelectiveFixes(projectPath, checklist)
		checklist = runDeterministicChecks(projectPath)
	}
	generateReport(projectPath, checklist)
	return checklist
}

func countFailures(checklist *Checklist) int {
	failures := 0
	for _, g := range checklist.Groups {
		for _, item := range g.Items {
			if !item.Success {
				failures++
			}
		}
	}
	return failures
}
