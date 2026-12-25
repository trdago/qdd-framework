package audit

// AdopcionGradual es el modo con que `qdd init` deja a los proyectos nuevos:
// las reglas de madurez del proceso se informan como recomendaciones y no
// bloquean. Los problemas reales (pruebas que fallan, OWASP, despliegues sin
// pruebas, código sucio) bloquean igual. Para exigirlo todo: `adopcion: estricta`
// en .qdd/policies.yaml (o quitar la clave).
const AdopcionGradual = "gradual"

// reglasDeMadurez son prácticas que un proyecto adopta con el tiempo; su
// ausencia no indica que el código esté mal.
var reglasDeMadurez = map[string]bool{
	"QA-02-E2E-TESTS":             true,
	"TRC-01-CONVENTIONAL-COMMITS": true,
	"CERT-030-MANDATORY-ADR":      true,
	"12F-01-CODEBASE":             true,
}

// porOmision son las reglas de proceso que trae una política encendida sin nombrarla (2026-12-08). En adopción gradual
// se recomiendan mientras el proyecto no la nombre; nombrada en true, exigen (FND-386). Lo que es un problema del
// código (DATA-01, DATA-02, ARQ-01, ARQ-02) no está aquí: bloquea igual.
var porOmision = map[string]string{
	"HEART-02-STALE-RECORD":        "module_heart",
	"HEART-03-ZONE-WITHOUT-RECORD": "module_heart",
	"ARQ-03-MODULO-SIN-CAPAS":      "arquitectura_limpia",
	"DATA-03-CONTRATO-SIN-ANOTAR":  "contratos_de_datos",
	"MED-01-SIN-DECLARAR":          "mejora_medida",
	"MED-02-MEJORA-SIN-MEDIR":      "mejora_medida",
}

// SoloRecomiendaSinNombrar dice si la política trae reglas que, en adopción gradual, se recomiendan mientras
// policies.yaml no la nombre (porOmision): escribirla en true las haría exigir (FND-405).
func SoloRecomiendaSinNombrar(politica string) bool {
	for _, p := range porOmision {
		if p == politica {
			return true
		}
	}
	return false
}

func marcarRecomendaciones(p QDDPolicies, nombradas map[string]bool, violations []Violation) {
	if p.Adopcion != AdopcionGradual {
		return
	}
	for i := range violations {
		politica, traida := porOmision[violations[i].RuleID]
		sinPedir := traida && !nombradas[politica]
		violations[i].Recomendacion = violations[i].Recomendacion || reglasDeMadurez[violations[i].RuleID] || sinPedir
	}
}

// Bloqueantes devuelve las violaciones que impiden aprobar el gate.
func Bloqueantes(violations []Violation) []Violation {
	var out []Violation
	for _, v := range violations {
		if !v.Recomendacion {
			out = append(out, v)
		}
	}
	return out
}

// Recomendaciones devuelve las violaciones que se informan sin bloquear.
func Recomendaciones(violations []Violation) []Violation {
	var out []Violation
	for _, v := range violations {
		if v.Recomendacion {
			out = append(out, v)
		}
	}
	return out
}

// Score es el único puntaje de calidad de QDD: lo usan audit, certify,
// evolution, report, el dashboard y el MCP. Una violación bloqueante resta 10
// y una recomendación 2, con piso en 0.
// topeDeRecomendaciones: lo más que restan las recomendaciones juntas. Con el gate aprobado el puntaje no baja de 80:
// 51 recomendaciones de una adopción gradual lo dejaban en 0/100 (FND-390).
const topeDeRecomendaciones = 20

func Score(violations []Violation) int {
	bloqueantes := len(Bloqueantes(violations))
	score := 100 - bloqueantes*10 - min((len(violations)-bloqueantes)*2, topeDeRecomendaciones)
	if score < 0 {
		return 0
	}
	return score
}

// GradoSinMedir se muestra mientras no hay una certificación con la escala
// actual: QDD nunca inventa un puntaje (FND-051).
const GradoSinMedir = "Sin medir"

// Grado es la única escala cualitativa del puntaje. La usan el dashboard,
// qdd_score y report (FND-057).
func Grado(score int) string {
	if score < 50 {
		return "D (CRITICAL)"
	}
	if score < 70 {
		return "C"
	}
	if score < 80 {
		return "B"
	}
	if score < 90 {
		return "A"
	}
	return "World-Class"
}
