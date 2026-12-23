package cmd

import (
	"context"
	"github.com/qdd-framework/qdd/pkg/modules"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func chdirToTempRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "internal", "crm"), 0755); err != nil {
		t.Fatal(err)
	}
	orig, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(orig) })
	return root
}

func toolRequest(args map[string]interface{}) mcp.CallToolRequest {
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	return req
}

func resultText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func TestModuleSaveTool_RejectsIncompleteRecord(t *testing.T) {
	chdirToTempRepo(t)
	res, err := handleModuleSaveTool(context.Background(), toolRequest(map[string]interface{}{
		"ficha_yaml": "id: crm\nnombre: CRM\nrutas: [internal/crm]\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError || !strings.Contains(resultText(t, res), "criterio_de_exito") {
		t.Fatalf("se esperaba rechazo con el detalle de lo que falta: %q", resultText(t, res))
	}
}

func TestModuleSaveAndProjectContextTools(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no disponible")
	}
	root := chdirToTempRepo(t)
	ficha := `id: crm
nombre: CRM de licitaciones
estado: aprobado
rutas: [internal/crm]
objetivo_operativo:
  problema: Gestionar el embudo de licitaciones del cliente
  criterio_de_exito: Ninguna licitación vencida aparece como recomendada
objetivo_tecnologico:
  arquitectura: Servicio Go con PostgreSQL
  invariantes: ["deadline > NOW() para toda recomendación"]
pruebas:
  comandos: ["go test ./internal/crm/..."]
`
	res, err := handleModuleSaveTool(context.Background(), toolRequest(map[string]interface{}{"ficha_yaml": ficha}))
	if err != nil || res.IsError {
		t.Fatalf("ficha válida rechazada: %v %q", err, resultText(t, res))
	}
	saved, err := os.ReadFile(filepath.Join(root, ".qdd", "project", "modules", "crm.yaml"))
	if err != nil || !strings.Contains(string(saved), "estado: borrador") {
		t.Fatalf("la ficha debe quedar en borrador aunque la IA pida 'aprobado': %s %v", saved, err)
	}
	// FND-201 (MEJ-059, #243): la respuesta dice dónde la ve la persona, para que la IA no la pida solo en el chat.
	if guardada := resultText(t, res); !strings.Contains(guardada, "▶ Para ti") || !strings.Contains(guardada, "qdd_consola_pedir") {
		t.Fatalf("la respuesta dice que la ficha ya llega a «▶ Para ti» y que no va con qdd_consola_pedir: %q", guardada)
	}

	res, err = handleProjectContextTool(context.Background(), toolRequest(map[string]interface{}{"paths": "internal/crm/service.go"}))
	if err != nil {
		t.Fatal(err)
	}
	text := resultText(t, res)
	for _, want := range []string{"Forma de trabajo", "CRM de licitaciones", "deadline > NOW()", "Ficha en borrador"} {
		if !strings.Contains(text, want) {
			t.Errorf("qdd_project_context no incluye %q:\n%s", want, text)
		}
	}
}

// RFC 0030: para sumar una decisión basta id y lo nuevo; la IA ya no reescribe la ficha entera.
func TestModuleSaveTool_AgregaPorPartes(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no disponible")
	}
	root := chdirToTempRepo(t)
	ficha := "id: crm\nnombre: CRM\nrutas: [internal/crm]\nobjetivo_operativo: {problema: embudo, criterio_de_exito: nada vencido}\n" +
		"objetivo_tecnologico: {arquitectura: Go, decisiones: [usa PostgreSQL]}\npruebas: {comandos: [go test ./internal/crm/...]}\n"
	if res, _ := handleModuleSaveTool(context.Background(), toolRequest(map[string]interface{}{"ficha_yaml": ficha})); res.IsError {
		t.Fatal(resultText(t, res))
	}
	res, err := handleModuleSaveTool(context.Background(), toolRequest(map[string]interface{}{
		"agregar": "id: crm\ndecision: el CSV va en UTF-8\ndecision: fechas en ISO 8601\ninvariante: el total cuadra",
	}))
	if err != nil || res.IsError {
		t.Fatalf("agregar por partes falló: %v %q", err, resultText(t, res))
	}
	guardada, _ := os.ReadFile(filepath.Join(root, ".qdd", "project", "modules", "crm.yaml"))
	for _, want := range []string{"usa PostgreSQL", "el CSV va en UTF-8", "fechas en ISO 8601", "el total cuadra", "estado: borrador"} {
		if !strings.Contains(string(guardada), want) {
			t.Errorf("falta %q:\n%s", want, guardada)
		}
	}
	if !strings.Contains(resultText(t, res), "▶ Para ti") {
		t.Fatalf("la respuesta dice dónde la aprueba la persona: %q", resultText(t, res))
	}
	if res, _ := handleModuleSaveTool(context.Background(), toolRequest(map[string]interface{}{})); !res.IsError || !strings.Contains(resultText(t, res), "agregar") {
		t.Fatalf("sin nada, el error dice que también se puede agregar por partes: %q", resultText(t, res))
	}
}

// Plan 1 de tiempo (2026-12-07): cambiar el texto de una decisión ya no obliga a reescribir la ficha entera.
func TestModuleSaveTool_CambiaUnaDecisionPorSuId(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no disponible")
	}
	root := chdirToTempRepo(t)
	ficha := "id: crm\nnombre: CRM\nrutas: [internal/crm]\nobjetivo_operativo: {problema: embudo, criterio_de_exito: nada vencido}\n" +
		"objetivo_tecnologico: {arquitectura: Go, decisiones: [usa PostgreSQL, fechas en ISO 8601]}\npruebas: {comandos: [go test ./internal/crm/...]}\n"
	if res, _ := handleModuleSaveTool(context.Background(), toolRequest(map[string]interface{}{"ficha_yaml": ficha})); res.IsError {
		t.Fatal(resultText(t, res))
	}
	id := modules.IDInvariante("usa PostgreSQL")[:4]
	res, err := handleModuleSaveTool(context.Background(), toolRequest(map[string]interface{}{"agregar": "id: crm\ncambia " + id + ": usa PostgreSQL 16"}))
	if err != nil || res.IsError {
		t.Fatalf("cambiar por id falló: %v %q", err, resultText(t, res))
	}
	guardada, _ := os.ReadFile(filepath.Join(root, ".qdd", "project", "modules", "crm.yaml"))
	if !strings.Contains(string(guardada), "usa PostgreSQL 16") || !strings.Contains(string(guardada), "fechas en ISO 8601") {
		t.Fatalf("cambia esa decisión y conserva la otra:\n%s", guardada)
	}
}
