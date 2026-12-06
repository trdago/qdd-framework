package bugreport

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// contrato: bugreport#45193dd3
func TestFile_CreatesOpenFindingAndEvidence(t *testing.T) {
	cwd := t.TempDir()

	filed, err := File(cwd, Report{
		Command:  "node",
		Args:     []string{"server.js"},
		ExitCode: 1,
		Output:   "TypeError: cannot read property 'x' of undefined",
	})
	if err != nil {
		t.Fatalf("File returned unexpected error: %v", err)
	}

	if filed.Finding.Status != "open" {
		t.Errorf("Status = %q, want open (FND-061: la forma canónica, en minúscula)", filed.Finding.Status)
	}
	if filed.Finding.DetectadoPor != "qdd" {
		t.Errorf("DetectadoPor = %q, want qdd", filed.Finding.DetectadoPor)
	}
	if filed.Finding.ID != "FND-001" {
		t.Errorf("ID = %q, want FND-001 for the first finding in an empty project", filed.Finding.ID)
	}

	assertFileContains(t, filed.FindingPath, "status: open")
	assertFileContains(t, filed.EvidencePath, "TypeError: cannot read property")
}

func TestFile_TestPendingIsFlaggedInMetadata(t *testing.T) {
	cwd := t.TempDir()

	filed, err := File(cwd, Report{Command: "myapp", ExitCode: 2, Output: "panic"})
	if err != nil {
		t.Fatalf("File returned unexpected error: %v", err)
	}

	pending, ok := filed.Finding.Metadata["test_pending"].(bool)
	if !ok || !pending {
		t.Errorf("expected metadata.test_pending=true so a human/AI knows a regression test is still owed, got: %v", filed.Finding.Metadata["test_pending"])
	}
}

func seedExistingFindings(t *testing.T, findingsDir string, names []string) {
	t.Helper()
	if err := os.MkdirAll(findingsDir, 0755); err != nil {
		t.Fatalf("failed to create findings dir: %v", err)
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(findingsDir, name), []byte("id: x"), 0644); err != nil {
			t.Fatalf("failed to seed %q: %v", name, err)
		}
	}
}

func TestFile_NextIDContinuesExistingSequence(t *testing.T) {
	cwd := t.TempDir()
	findingsDir := filepath.Join(cwd, ".qdd", "project", "findings")
	seedExistingFindings(t, findingsDir, []string{"FND-001.yaml", "FND-002-SOME-SLUG.yaml", "FND-017-OTHER.yaml"})

	filed, err := File(cwd, Report{Command: "svc", ExitCode: 1, Output: "boom"})
	if err != nil {
		t.Fatalf("File returned unexpected error: %v", err)
	}

	if filed.Finding.ID != "FND-018" {
		t.Errorf("ID = %q, want FND-018 (continuing after the highest existing FND-017)", filed.Finding.ID)
	}
}

func TestFile_WrittenYAMLIsValid(t *testing.T) {
	cwd := t.TempDir()

	filed, err := File(cwd, Report{Command: "svc", Args: []string{"--flag"}, ExitCode: 3, Output: "trace"})
	if err != nil {
		t.Fatalf("File returned unexpected error: %v", err)
	}

	data, err := os.ReadFile(filed.FindingPath)
	if err != nil {
		t.Fatalf("failed to read finding file: %v", err)
	}
	var parsed Finding
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("finding YAML is not valid: %v", err)
	}
	if parsed.ID != filed.Finding.ID {
		t.Errorf("parsed ID = %q, want %q", parsed.ID, filed.Finding.ID)
	}
}

func assertFileContains(t *testing.T, path, substr string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %q: %v", path, err)
	}
	if !strings.Contains(string(data), substr) {
		t.Errorf("expected %q to contain %q, got:\n%s", path, substr, data)
	}
}

// FND-061: qdd bug escribía RESOLVED en mayúscula, una forma que el resto de
// QDD tenía que adivinar.
// contrato: bugreport#45193dd3
func TestMarkResolved_EscribeEstadoCanonico(t *testing.T) {
	cwd := t.TempDir()
	filed, err := File(cwd, Report{Command: "myapp", ExitCode: 2, Output: "panic"})
	if err != nil {
		t.Fatal(err)
	}
	if err := MarkResolved(filed.FindingPath, "se corrigió", true); err != nil {
		t.Fatal(err)
	}
	assertFileContains(t, filed.FindingPath, "status: resolved")
}

// Registrar uno nuevo no cambia el estado de los anteriores: el resuelto sigue
// resuelto y el nuevo nace abierto.
// contrato: bugreport#45193dd3
func TestFile_NuevoAbiertoSinTocarLosAnteriores(t *testing.T) {
	cwd := t.TempDir()
	primero, err := File(cwd, Report{Command: "svc", ExitCode: 1, Output: "boom"})
	if err != nil {
		t.Fatal(err)
	}
	if err := MarkResolved(primero.FindingPath, "arreglado", true); err != nil {
		t.Fatal(err)
	}
	segundo, err := File(cwd, Report{Command: "svc", ExitCode: 1, Output: "boom otra vez"})
	if err != nil {
		t.Fatal(err)
	}
	assertFileContains(t, primero.FindingPath, "status: resolved")
	assertFileContains(t, segundo.FindingPath, "status: open")
}

// MarkResolved agrega el resumen y el estado; el archivo de evidencia queda
// igual y el finding sigue apuntando a él.
// contrato: bugreport#63466c6d
func TestMarkResolved_NoBorraLaEvidencia(t *testing.T) {
	cwd := t.TempDir()
	filed, err := File(cwd, Report{Command: "svc", Args: []string{"--x"}, ExitCode: 7, Output: "panic: nil map"})
	if err != nil {
		t.Fatal(err)
	}
	antes, err := os.ReadFile(filed.EvidencePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := MarkResolved(filed.FindingPath, "se corrigió", true); err != nil {
		t.Fatal(err)
	}
	despues, err := os.ReadFile(filed.EvidencePath)
	if err != nil {
		t.Fatalf("la evidencia desapareció al marcar resuelto: %v", err)
	}
	if string(antes) != string(despues) {
		t.Errorf("la evidencia cambió al marcar resuelto:\nantes %q\ndespués %q", antes, despues)
	}
	assertFileContains(t, filed.FindingPath, "evidence_path: "+filed.EvidencePath)
	assertFileContains(t, filed.FindingPath, "exit_code: 7")
}

// FND-342 (MEJ-076, MEJ-131): el runner que genera qdd bug salía sin gofmt (un tab sobrante) y la regla FMT-01 del
// propio gate lo bloqueaba en cada hallazgo nuevo, también en proyectos sin código Go.
func TestRunner_SaleConFormatoGo_FND342(t *testing.T) {
	dir := t.TempDir()
	writeGoldenSetGoTest(dir, "FND-007")
	datos, err := os.ReadFile(filepath.Join(dir, "FND-007_runner_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	formateado, err := format.Source(datos)
	if err != nil {
		t.Fatalf("el runner no es Go válido: %v", err)
	}
	if string(formateado) != string(datos) {
		t.Fatalf("el runner no sale con gofmt:\n%s", datos)
	}
}
