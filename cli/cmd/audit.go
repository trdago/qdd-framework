package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/qdd-framework/qdd/pkg/audit"
	"github.com/qdd-framework/qdd/pkg/puertas"
	"github.com/spf13/cobra"
)

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Revisa el proyecto contra las reglas de QDD (pruebas, OWASP, código limpio...)",
	Long: `Evalúa el código contra las reglas de gobernanza del QDD Framework.
Si algún problema bloquea el gate, termina con código distinto de cero (falla en CI).
En adopción gradual (lo que deja 'qdd init' en un proyecto nuevo) las prácticas de
madurez —E2E, ADR, Conventional Commits— se informan como recomendaciones sin bloquear.
Una suite que declara sus rutas no se repite si ya pasó con esos mismos archivos; --completo las
corre todas, igual que el CI.
No genera ni guarda el Certificado Histórico (eso es tarea de 'qdd certify').`,
	Run: runAudit,
}

func init() {
	auditCmd.Flags().Bool("completo", false, "Corre todas las suites, aunque ya hayan pasado con estos mismos archivos o una regla ya bloquee")
	auditCmd.Flags().String("cambios-desde", "", "Para el CI de un PR: salta las suites con rutas que no cambiaron desde esa rama (lo estructural y las suites sin rutas corren siempre)")
	auditCmd.Flags().Bool("panel", false, "Cierra con 4 líneas para el panel: el veredicto, qué bloquea, las recomendaciones y lo no evaluado")
	auditCmd.Flags().Bool("verificar-rutas", false, "Solo comprueba las rutas: corre cada suite en una copia con únicamente los archivos que declara")
	rootCmd.AddCommand(auditCmd)
}

func runAudit(cmd *cobra.Command, args []string) {
	if soloRutas, _ := cmd.Flags().GetBool("verificar-rutas"); soloRutas {
		pedirCambiosDesde(cmd)
		runVerificarRutas()
		return
	}
	fmt.Println("[+] Iniciando Auditoría Técnica de QDD...")
	if completo, _ := cmd.Flags().GetBool("completo"); completo {
		audit.PedirPruebasCompletas()
	}
	pedirCambiosDesde(cmd)

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("[✗] Error obteniendo directorio actual: %v\n", err)
		os.Exit(1)
	}

	marcar := marcaDelAudit(cwd)
	engine := audit.NewEngine(cwd).ParandoAlBloquear()
	fmt.Println("[+] Ejecutando motor de auditoría...")
	resultado := engine.Evaluar()

	fmt.Print(formatAuditResult(resultado))
	if panel, _ := cmd.Flags().GetBool("panel"); panel {
		fmt.Println("\n" + strings.Join(resumenParaPanel(resultado), "\n"))
	}
	if len(audit.Bloqueantes(resultado.Violaciones)) > 0 {
		os.Exit(1)
	}
	marcar()
}

// marcaDelAudit toma la huella del árbol antes de auditar (lo que el audit genere no queda aprobado) y devuelve qué
// hacer si aprueba: dejarla como marca para la puerta audit. Sin puertas en la política no hace nada.
func marcaDelAudit(cwd string) func() {
	politica, _ := os.ReadFile(filepath.Join(cwd, ".qdd", "policies.yaml"))
	if !puertas.PoliticaDe(politica).Activa {
		return func() {}
	}
	huella, err := puertas.Huella(cwd)
	if err != nil {
		return func() {}
	}
	return func() {
		if err := puertas.GuardarMarca(cwd, huella); err != nil {
			fmt.Printf("[i] No quedó la marca para las puertas: %v\n", err)
		}
	}
}

func runVerificarRutas() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("[✗] Error obteniendo directorio actual: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("[+] Comprobando las rutas de cada suite en una copia aislada...")
	if audit.InformeDeRutas(os.Stdout, audit.VerificarRutas(cwd)) {
		os.Exit(1)
	}
}

// formatAuditResult separa lo que bloquea el gate de las recomendaciones, para
// que un proyecto sano no parezca roto (FND-040), y muestra el puntaje junto a
// su cobertura: qué principios se pudieron revisar (RFC 0005 §3.4). Lo usan
// audit, certify y MCP.
func formatAuditResult(r audit.Resultado) string {
	violations := r.Violaciones
	bloqueantes := audit.Bloqueantes(violations)
	out := ""
	if len(bloqueantes) > 0 {
		out += fmt.Sprintf("[✗] %d problema(s) bloquean el gate:\n", len(bloqueantes))
		out += listarViolaciones(bloqueantes)
	}
	if len(bloqueantes) == 0 {
		out += "[✓] Auditoría aprobada: ningún problema bloquea el gate.\n"
	}
	out += formatRecomendaciones(audit.Recomendaciones(violations))
	out += formatCobertura(r.Cobertura)
	out += lineaDePuntaje(r)
	if len(bloqueantes) > 0 {
		out += "\nRepara los problemas que bloquean para poder certificar.\n"
	}
	return out
}

// lineaDePuntaje muestra el puntaje con su cobertura. Si el audit se detuvo antes de las pruebas no hay puntaje medido
// (FND-406): un número sin sus fallos no coincide con el del dashboard, que mide completo.
func lineaDePuntaje(r audit.Resultado) string {
	sinPruebas := slices.ContainsFunc(r.Violaciones, func(v audit.Violation) bool { return v.RuleID == audit.ReglaPruebasPendientes })
	if sinPruebas {
		return "[i] Puntaje QDD: sin medir (las pruebas no corrieron porque una regla ya bloquea; qdd audit --completo lo mide)\n"
	}
	return fmt.Sprintf("[i] Puntaje QDD: %d/100 (%s)\n", audit.Score(r.Violaciones), resumenDeCobertura(r.Cobertura))
}

func resumenDeCobertura(c audit.Cobertura) string {
	return fmt.Sprintf("cobertura: %d de %d principios evaluados en todo el proyecto; %d parcial, %d no evaluado, %d desactivado",
		c.Evaluados, c.Aplicables, c.Parciales, c.NoEvaluados, c.Desactivados)
}

var ordenDeCategoria = map[string]int{"seguridad": 0, "correccion": 1, "auditabilidad": 2, "madurez": 3}

// formatCobertura dice una vez por motivo lo que no se revisó, primero lo de seguridad y corrección: cada auditoría se lee
// entera, también por una IA en cada commit. Un principio sin violaciones que no se evaluó no está aprobado: no se sabe.
func formatCobertura(c audit.Cobertura) string {
	var pendientes []audit.CoberturaPrincipio
	for _, cp := range c.Principios {
		if cp.Estado != audit.Evaluado {
			pendientes = append(pendientes, cp)
		}
	}
	if len(pendientes) == 0 {
		return ""
	}
	sort.SliceStable(pendientes, func(i, j int) bool {
		return ordenDeCategoria[pendientes[i].Principio.Categoria] < ordenDeCategoria[pendientes[j].Principio.Categoria]
	})
	out := "[i] Lo que la auditoría no revisó (no está aprobado: no se sabe):\n"
	for _, g := range gruposDeCobertura(pendientes) {
		out += fmt.Sprintf("    %s, en %s: %s\n", g.motivo, unidades(g.rutas), strings.Join(g.principios, ", "))
	}
	if desactivados := principiosDesactivados(pendientes); len(desactivados) > 0 {
		out += "    desactivado en .qdd/policies.yaml: " + strings.Join(desactivados, ", ") + "\n"
	}
	return out
}

// grupoDeCobertura es un motivo por el que no se revisó algo, dónde y qué principios.
type grupoDeCobertura struct {
	motivo     string
	rutas      []string
	principios []string
}

func gruposDeCobertura(pendientes []audit.CoberturaPrincipio) []*grupoDeCobertura {
	var grupos []*grupoDeCobertura
	porMotivo := map[string]*grupoDeCobertura{}
	for _, cp := range pendientes {
		for _, u := range cp.NoEvaluadas {
			g := porMotivo[u.Motivo]
			if g == nil {
				g = &grupoDeCobertura{motivo: u.Motivo}
				porMotivo[u.Motivo] = g
				grupos = append(grupos, g)
			}
			g.rutas = agregarUnaVez(g.rutas, u.Ruta)
			g.principios = agregarUnaVez(g.principios, cp.Principio.ID)
		}
	}
	return grupos
}

func agregarUnaVez(xs []string, x string) []string {
	if slices.Contains(xs, x) {
		return xs
	}
	return append(xs, x)
}

func principiosDesactivados(pendientes []audit.CoberturaPrincipio) []string {
	var ids []string
	for _, cp := range pendientes {
		if cp.Estado == audit.Desactivado {
			ids = append(ids, cp.Principio.ID)
		}
	}
	return ids
}

// coberturaDeCategoria resume una categoría para el certificado: certify no
// emite "certificado OWASP", dice cuántos principios de seguridad revisó.
func coberturaDeCategoria(c audit.Cobertura, categoria string) string {
	evaluados, aplicables := 0, 0
	for _, cp := range c.Principios {
		if cp.Principio.Categoria != categoria || cp.Estado == audit.Desactivado {
			continue
		}
		aplicables++
		if cp.Estado == audit.Evaluado {
			evaluados++
		}
	}
	return fmt.Sprintf("%d de %d principios evaluados en todo el proyecto", evaluados, aplicables)
}

func unidades(rutas []string) string {
	if len(rutas) == 1 {
		return rutas[0]
	}
	return fmt.Sprintf("%d unidades (%s)", len(rutas), enumerar(rutas))
}

// enumerar muestra hasta tres elementos y cuántos más hay.
func enumerar(xs []string) string {
	if len(xs) <= 3 {
		return strings.Join(xs, ", ")
	}
	return fmt.Sprintf("%s y %d más", strings.Join(xs[:3], ", "), len(xs)-3)
}

func formatRecomendaciones(recomendaciones []audit.Violation) string {
	if len(recomendaciones) == 0 {
		return ""
	}
	out := fmt.Sprintf("[i] %d recomendación(es) para madurar el proyecto (no bloquean; para exigirlas: adopcion: estricta en .qdd/policies.yaml):\n", len(recomendaciones))
	return out + listarViolaciones(recomendaciones)
}

func listarViolaciones(violations []audit.Violation) string {
	out := ""
	for _, v := range violations {
		out += fmt.Sprintf("    - [%s] %s\n", v.Category, v.Format())
	}
	return out
}

// pedirCambiosDesde: con --cambios-desde, el motor salta las suites cuyas rutas no cambiaron desde esa rama.
func pedirCambiosDesde(cmd *cobra.Command) {
	base, _ := cmd.Flags().GetString("cambios-desde")
	if base == "" {
		return
	}
	audit.PedirCambiosDesde(base)
}
