package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/qdd-framework/qdd/pkg/audit"
	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/estado"
	"github.com/qdd-framework/qdd/pkg/integration"
	"github.com/qdd-framework/qdd/pkg/modules"
)

func registerProjectContextTool(s *server.MCPServer) {
	tool := mcp.NewTool("qdd_project_context",
		mcp.WithDescription("PRIMERA llamada de toda tarea: propósito, forma de trabajo, cómo se prueba y la ficha de lo que tocas."),
		mcp.WithString("paths", mcp.Description("Archivos o carpetas a tocar, por coma o línea (relativos a la raíz). Sin rutas: el mapa.")),
		mcp.WithString("detalle", mcp.Description("«completo»: fichas enteras y mapa.")),
	)
	RegisterToolWithTelemetry(s, tool, handleProjectContextTool)
}

func handleProjectContextTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	root := projectRootForMCP()
	notice := migrationNotice(root)
	modo, visto := modoDeLaIA(root)
	text := modules.BuildContext(modules.ContextInput{
		Root:         root,
		Paths:        splitPaths(stringArg(request, "paths")),
		TestCommands: audit.TestCommandLabels(root),
		Estandares:   blueprints.Estandares(root),
		Modo:         modo,
		ModoVisto:    visto,
		SinPersona:   modules.SinPersona(os.Getenv),

		TareasPorRevisar: estado.LineasPorRevisar(root),
		Completo:         stringArg(request, "detalle") == "completo",
	})
	if notice != "" {
		text = notice + "\n" + text
	}
	return mcp.NewToolResultText(text), nil
}

func registerModuleSaveTool(s *server.MCPServer) {
	tool := mcp.NewTool("qdd_module_save",
		mcp.WithDescription("Crea o actualiza una ficha; se valida y SIEMPRE queda en borrador: la aprueba un humano. Básala en código y docs, cítalos en 'fuentes'; no inventes objetivos. Si existe, súmale con agregar."),
		mcp.WithString("agregar", mcp.Description("Líneas «id: X», «decision|invariante|comando|ruta|fuente: texto».")),
		mcp.WithString("ficha_yaml", mcp.Description("Entera: id, nombre, rutas[], objetivo_operativo{problema, usuarios, criterio_de_exito, caso_real}, objetivo_tecnologico{arquitectura, decisiones[], invariantes[]}, pruebas{comandos[]}, fuentes[].")),
	)
	RegisterToolWithTelemetry(s, tool, handleModuleSaveTool)
}

func handleModuleSaveTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	raw := stringArg(request, "ficha_yaml")
	agregar := stringArg(request, "agregar")
	if strings.TrimSpace(raw) == "" && strings.TrimSpace(agregar) != "" {
		return agregarAFicha(agregar), nil
	}
	if strings.TrimSpace(raw) == "" {
		return mcp.NewToolResultError("Falta 'ficha_yaml' (ficha nueva: plantilla .qdd/core/templates/module.yaml) o, para sumar a una existente, 'agregar' con «id: X» y «decision: …»"), nil
	}
	m, err := modules.Parse([]byte(raw))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	path, problems := modules.Save(projectRootForMCP(), m)
	if len(problems) > 0 {
		return mcp.NewToolResultError("Ficha rechazada. Corrige y vuelve a enviarla:\n- " + strings.Join(problems, "\n- ")), nil
	}
	return mcp.NewToolResultText(textoFichaGuardada(path, m.ID)), nil
}

// agregarAFicha suma a una ficha existente solo lo nuevo (RFC 0030): la IA no reescribe la ficha entera.
func agregarAFicha(texto string) *mcp.CallToolResult {
	id, a, problemas := modules.LeerAgregado(texto)
	if len(problemas) > 0 {
		return noSeAgrego(problemas)
	}
	m, problemas := modules.Agregar(projectRootForMCP(), id, a)
	if len(problemas) > 0 {
		return noSeAgrego(problemas)
	}
	return mcp.NewToolResultText(textoFichaGuardada(m.File, m.ID))
}

func noSeAgrego(problemas []string) *mcp.CallToolResult {
	return mcp.NewToolResultError("No se agregó nada:\n- " + strings.Join(problemas, "\n- "))
}

func textoFichaGuardada(path, id string) string {
	return fmt.Sprintf("Ficha guardada en %s como BORRADOR. Ya le llega a la persona en «▶ Para ti» del panel (y al teléfono) para que la revise y la apruebe (qdd modules approve %s): avísale en una línea; no la pidas con qdd_consola_pedir ni la dejes solo en el chat.", path, id)
}

// projectRootForMCP resuelve la raíz real del proyecto aunque el servidor MCP
// se haya lanzado desde una subcarpeta.
func projectRootForMCP() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return integration.FindProjectRoot(cwd)
}

func stringArg(request mcp.CallToolRequest, name string) string {
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return ""
	}
	value, _ := args[name].(string)
	return value
}

func splitPaths(raw string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '\n' }) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}
