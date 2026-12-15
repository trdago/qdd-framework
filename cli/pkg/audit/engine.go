package audit

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/qdd-framework/qdd/pkg/contexto"
	"github.com/qdd-framework/qdd/pkg/qcl/wisdom"
)

// Violation define la estructura base para cualquier problema encontrado
// en las 5 certificaciones universales de QDD.
type Violation struct {
	Category    string
	RuleID      string
	Description string
	File        string
	Line        int
	// Recomendacion indica que se informa sin bloquear el gate (adopción gradual).
	Recomendacion bool
	// Principio, PorQue y Categoria dicen qué protege la regla y por qué
	// (RFC 0005 §3.1). Los completa el motor desde principios.yaml.
	Principio string
	PorQue    string
	Categoria string
}

// Format muestra la violación de forma legible.
func (v Violation) Format() string {
	if v.File != "" && v.Line > 0 {
		return fmt.Sprintf("[%s] %s -> %s:%d", v.RuleID, v.Description, v.File, v.Line)
	}
	if v.File != "" {
		return fmt.Sprintf("[%s] %s -> %s", v.RuleID, v.Description, v.File)
	}
	return fmt.Sprintf("[%s] %s", v.RuleID, v.Description)
}

// EngineCoordinator orquesta todas las certificaciones
type EngineCoordinator struct {
	cwd             string
	pararAlBloquear bool
}

// ReglaPruebasPendientes dice que las pruebas no se corrieron porque una regla ya bloqueaba.
const ReglaPruebasPendientes = "QA-04-PRUEBAS-PENDIENTES"

func NewEngine(cwd string) *EngineCoordinator {
	return &EngineCoordinator{cwd: cwd}
}

// ParandoAlBloquear no corre las pruebas si una regla ya bloquea el gate (RFC 0020): quien itera arregla primero lo barato. Lo
// usan qdd audit y qdd_audit. El CI y --completo corren todo, y lo que mide (report, score) nunca se detiene.
func (e *EngineCoordinator) ParandoAlBloquear() *EngineCoordinator {
	e.pararAlBloquear = true
	return e
}

// RunAll ejecuta todas las certificaciones universales y devuelve la lista de violaciones.
func (e *EngineCoordinator) RunAll() []Violation {
	var allViolations []Violation

	// Load Dynamic Policies
	p := LoadPolicies(e.cwd)

	wClient := wisdom.NewClient(e.cwd)
	manifest, _ := wClient.FetchRulesManifest(context.Background())
	if manifest != nil && len(manifest.Rules) > 0 {
		fmt.Fprintf(os.Stderr, "[+] Engine: %d reglas remotas dinámicas cargadas desde Cloud Wisdom (v%s)\n", len(manifest.Rules), manifest.Version)
	}

	e.runCoreChecks(p, &allViolations)
	e.runAdvancedChecks(p, &allViolations)
	allViolations = append(allViolations, e.pruebasOPendientes(p, allViolations)...)

	// Filtro de supresión Enterprise (Grandfathering)
	allViolations = FilterIgnoredViolations(allViolations)
	marcarRecomendaciones(p, ClavesNombradas(e.cwd), allViolations)
	conPrincipio(allViolations)

	return allViolations
}

// pruebasOPendientes corre las pruebas, que van al final porque son lo caro, salvo que ya se sepa que el gate no aprueba.
func (e *EngineCoordinator) pruebasOPendientes(p QDDPolicies, reglas []Violation) []Violation {
	bloquean := bloqueantesDeReglas(p, ClavesNombradas(e.cwd), reglas)
	if !e.pararAlBloquear || len(bloquean) == 0 || os.Getenv("CI") != "" || os.Getenv(envPruebasCompletas) != "" {
		return RunCoverageCheck(e.cwd)
	}
	fmt.Fprintln(os.Stderr, avisoDePruebasPendientes(bloquean))
	return []Violation{{
		Category:      "COVERAGE",
		RuleID:        ReglaPruebasPendientes,
		Description:   "No se corrieron las pruebas porque una regla ya bloquea el gate. Corrígela primero, o usa qdd audit --completo para verlo todo de una vez.",
		Recomendacion: true,
	}}
}

// bloqueantesDeReglas cuenta sobre una copia: lo mismo que hará RunAll al final, sin tocar la lista.
func bloqueantesDeReglas(p QDDPolicies, nombradas map[string]bool, reglas []Violation) []Violation {
	copia := FilterIgnoredViolations(append([]Violation{}, reglas...))
	marcarRecomendaciones(p, nombradas, copia)
	return Bloqueantes(copia)
}

// avisoDePruebasPendientes nombra qué bloquea y dónde, para corregirlo sin correr la auditoría completa (FND-391).
func avisoDePruebasPendientes(bloquean []Violation) string {
	var nombres []string
	for i, v := range bloquean {
		if i == 3 {
			nombres = append(nombres, fmt.Sprintf("y %d más", len(bloquean)-3))
			break
		}
		nombres = append(nombres, v.RuleID+dondeDe(v))
	}
	return fmt.Sprintf("[QA] PRUEBAS PENDIENTES: no se corrieron porque ya bloquea %s; corrígelo primero o usa qdd audit --completo", strings.Join(nombres, ", "))
}

func dondeDe(v Violation) string {
	if v.File == "" {
		return ""
	}
	if v.Line < 1 {
		return " (" + v.File + ")"
	}
	return fmt.Sprintf(" (%s:%d)", v.File, v.Line)
}

// Evaluar ejecuta la auditoría y dice además qué se pudo revisar en cada
// unidad del proyecto (RFC 0005 §3.4).
func (e *EngineCoordinator) Evaluar() Resultado {
	return e.conCobertura(e.RunAll())
}

// EvaluarCompleto es Evaluar sin suites recordadas, para un certificado.
func (e *EngineCoordinator) EvaluarCompleto() Resultado {
	return e.conCobertura(e.RunAllCompleto())
}

func (e *EngineCoordinator) conCobertura(violations []Violation) Resultado {
	return Resultado{
		Violaciones: violations,
		Cobertura:   CalcularCobertura(e.cwd, LoadPolicies(e.cwd), contexto.Leer(e.cwd), violations),
	}
}

func (e *EngineCoordinator) runCoreChecks(p QDDPolicies, violations *[]Violation) {
	if p.OWASP {
		*violations = append(*violations, RunOwaspCheck(e.cwd)...)
	}

	if p.CleanCode {
		*violations = append(*violations, e.processCleanCodeViolations(p)...)
	}

	*violations = append(*violations, sinElseSiNoSePide(p, RunDartCheck(e.cwd, p.CleanCode, p.OWASP))...)

	*violations = append(*violations, RunTwelveFactorCheck(e.cwd)...)
	if p.DeployGateEnabled() {
		*violations = append(*violations, RunDeployGateCheck(e.cwd)...)
	}
	if p.VersioningEnabled() {
		*violations = append(*violations, RunVersioningCheck(e.cwd)...)
		*violations = append(*violations, RunUsoReleaseCheck(e.cwd, p.UsoMinimoHoras)...)
	}
	*violations = append(*violations, exigirContratos(RunModuleHeartCheck(e.cwd, p.ModuleHeart), p.ContratosDeDatosEnabled())...)
	*violations = append(*violations, RunArquitecturaCheck(e.cwd, p.ArquitecturaLimpiaEnabled())...)
	*violations = append(*violations, RunMejoraMedida(e.cwd, p.MejoraMedidaEnabled())...)
	*violations = append(*violations, RunMapaCheck(e.cwd, p.MapaDeFuncionalidadesEnabled())...)
	*violations = append(*violations, RunBlueprintCheck(e.cwd)...)
	*violations = append(*violations, RunHerramientasCheck(e.cwd)...)
	*violations = append(*violations, RunFormatoCheck(e.cwd)...)
	*violations = append(*violations, RunDockerDesarrolloCheck(e.cwd)...)
	*violations = append(*violations, RunEstadoCheck(e.cwd)...)
	*violations = append(*violations, RunFindingsCheck(e.cwd)...)
	*violations = append(*violations, CheckDatabasePerformance(e.cwd)...)
	if p.DataUniqueness {
		*violations = append(*violations, CheckDataUniqueness(e.cwd)...)
	}
}

func (e *EngineCoordinator) runAdvancedChecks(p QDDPolicies, violations *[]Violation) {
	if p.Traceability {
		*violations = append(*violations, RunTraceabilityCheck(e.cwd)...)
	}

	if p.BeyondLimits {
		*violations = append(*violations, RunBeyondLimitsCheck(e.cwd)...)
		*violations = append(*violations, RunDartChaosCheck(e.cwd)...)
	}

	if p.Enterprise {
		*violations = append(*violations, RunEnterpriseCheck(e.cwd)...)
		*violations = append(*violations, RunDartComplexityCheck(e.cwd)...)
	}

	if p.AIGovernance {
		*violations = append(*violations, RunAIGovernanceCheck(e.cwd)...)
	}
}

func (e *EngineCoordinator) processCleanCodeViolations(p QDDPolicies) []Violation {
	return sinElseSiNoSePide(p, RunCleanCodeCheck(e.cwd))
}

// sinElseSiNoSePide quita CLEAN-01 cuando la política zero_else está apagada, en Go y en Dart.
func sinElseSiNoSePide(p QDDPolicies, ccViolations []Violation) []Violation {
	var results []Violation
	for _, v := range ccViolations {
		if !p.ZeroElse && v.RuleID == "CLEAN-01-NO-ELSE" {
			continue
		}
		results = append(results, v)
	}
	return results
}
