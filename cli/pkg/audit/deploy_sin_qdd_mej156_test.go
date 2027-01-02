package audit

import (
	"path/filepath"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-156 (reportado desde otra instalación, 2026-12-26): de 25 pipelines revisados, ninguno corría qdd audit y nada lo
// avisaba: un commit hecho fuera de la sesión de IA llegaba al despliegue sin pasar por QDD.

const despliegaConPruebas = `
on: push
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - run: npm ci && npm test
      - run: aws s3 sync dist/ s3://bucket
`

func sinQddEn(t *testing.T, files map[string]string) []Violation {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		writeFile(t, filepath.Join(dir, rel), content)
	}
	return RunDeploySinQddCheck(dir)
}

func reglaDe(v []Violation, id string) (Violation, bool) {
	for _, x := range v {
		if x.RuleID == id {
			return x, true
		}
	}
	return Violation{}, false
}

// contrato: gate-despliegue#1709b543
func TestDeployGate_UnDespliegueSinQddAuditSeRecomienda_MEJ156(t *testing.T) {
	v := sinQddEn(t, map[string]string{".github/workflows/deploy.yml": despliegaConPruebas})
	x, ok := reglaDe(v, "CI-03-DEPLOY-SIN-QDD-AUDIT")
	if !ok || !x.Recomendacion || x.File != ".github/workflows/deploy.yml" {
		t.Fatalf("un pipeline que despliega sin qdd audit se avisa sin bloquear: %+v", v)
	}
	if !strings.Contains(x.Description, "audit --cambios-desde") {
		t.Fatalf("y dice qué paso agregar: %s", x.Description)
	}
	if len(v) != 1 {
		t.Fatalf("es un solo aviso: %v", v)
	}
}

func TestDeployGate_ConQddAuditEnOtroPipelineElAvisoDesaparece_MEJ156(t *testing.T) {
	v := sinQddEn(t, map[string]string{
		".github/workflows/deploy.yml": despliegaConPruebas,
		".github/workflows/quality.yml": `
on: pull_request
jobs:
  audit:
    runs-on: ubuntu-latest
    steps:
      - run: npx qdd-framework@latest audit --cambios-desde origin/main
      - run: qdd audit
`,
	})
	if hasRule(v, "CI-03-DEPLOY-SIN-QDD-AUDIT") {
		t.Fatalf("si algún pipeline corre qdd audit, no se avisa: %+v", v)
	}
}

func TestDeployGate_AzureQueDespliegaSinQddAuditSeRecomienda_MEJ156(t *testing.T) {
	v := sinQddEn(t, map[string]string{"azure-pipelines.yml": `
steps:
  - script: npm ci && npm test && npm run lint
    displayName: Quality Gate QDD
  - task: AzureWebApp@1
`})
	if _, ok := reglaDe(v, "CI-03-DEPLOY-SIN-QDD-AUDIT"); !ok {
		t.Fatalf("un paso que solo se llama QDD no cuenta como qdd audit: %+v", v)
	}
}

func TestDeployGate_SinDespliegueNoSeAvisa_MEJ156(t *testing.T) {
	v := sinQddEn(t, map[string]string{".github/workflows/ci.yml": `
on: push
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: npm test
`})
	if len(v) != 0 {
		t.Fatalf("un proyecto que no despliega desde el CI no recibe el aviso: %+v", v)
	}
}

func TestDeployGate_UnSoloAvisoPorProyecto_MEJ156(t *testing.T) {
	v := sinQddEn(t, map[string]string{
		".github/workflows/a.yml": despliegaConPruebas,
		".github/workflows/b.yml": despliegaConPruebas,
	})
	n := 0
	for _, x := range v {
		if x.RuleID == "CI-03-DEPLOY-SIN-QDD-AUDIT" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("un aviso por proyecto, no uno por pipeline: %d", n)
	}
}

func TestDeployGate_ElGateTraeLoQueBloqueaYLaRecomendacion_MEJ156(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".github/workflows/deploy.yml"), `
on: push
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - run: aws s3 sync dist/ s3://bucket
`)
	v := RunDeployGateCheck(dir)
	if !hasRule(v, "CI-01-UNGATED-DEPLOY") || !hasRule(v, ReglaDeploySinQdd) || len(Bloqueantes(v)) != 1 {
		t.Fatalf("el gate trae el bloqueo y la recomendación, y solo el primero bloquea: %+v", v)
	}
}
