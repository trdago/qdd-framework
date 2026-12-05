package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/qdd-framework/qdd/pkg/consola"
)

// Rule: Prohibido usar 'else'
// Tool MCP qdd_consola_pedir (RFC 0006 §3.9): la IA deja en el panel un comando que debe ejecutar la persona. QDD no lo
// ejecuta: corre solo cuando la persona lo confirma en el panel.

func registerConsolaTools(s *server.MCPServer) {
	tool := mcp.NewTool("qdd_consola_pedir",
		mcp.WithDescription("Deja en el panel un comando que la persona ejecuta con un clic (sin permiso, bloqueado o que publica). Corre solo si confirma; nunca lo ejecutes tú. Falta algo (CI, tag) → exit 75. Si la tarea sigue cambiando sale del panel: pídelo de nuevo."),
		mcp.WithString("comando", mcp.Description("Exacto, como en su shell (&& y | valen).")),
		mcp.WithString("motivo", mcp.Description("≤ 60 car.: qué logra y para qué.")),
		mcp.WithString("carpeta", mcp.Description("Dónde corre (raíz por defecto).")),
		mcp.WithString("tarea", mcp.Description("Tarea que extiende (la en curso).")),
		mcp.WithString("despues", mcp.Description("Ids o teclas que van antes (coma).")),
		mcp.WithBoolean("de_nuevo"),
		mcp.WithBoolean("de_persona", mcp.Description("Espera su Sí aun en modo goal.")),
		mcp.WithString("antes", mcp.Description("Ids o teclas que esperan a este (coma).")),
		mcp.WithString("reemplaza", mcp.Description("El que falló: este toma su lugar.")),
		mcp.WithString("resuelto", mcp.Description("Tecla o id resuelto en el chat: se quita; hecho=true si lo hizo ella.")),
		mcp.WithBoolean("hecho"),
		mcp.WithString("preguntas", mcp.Description("Merge nuevo: relato y preguntas (qdd comprension).")),
	)
	RegisterToolWithTelemetry(s, tool, handleConsolaPedirTool)
}

// handleConsolaResueltoTool refleja en el panel lo que la persona resolvió en el chat (sincronía panel–chat).
func handleConsolaResueltoTool(root, pedido string, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if request.GetBool("hecho", false) {
		if err := consola.HechoPorLaPersona(root, pedido, "", time.Now()); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText("Pedido " + pedido + " hecho por la persona: el panel lo muestra hecho."), nil
	}
	if err := consola.Descartar(root, pedido); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText("Pedido " + pedido + " quitado del panel."), nil
}

func handleConsolaPedirTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	root := projectRootForMCP()
	if resuelto := strings.TrimSpace(stringArg(request, "resuelto")); resuelto != "" {
		return handleConsolaResueltoTool(root, resuelto, request)
	}
	if strings.TrimSpace(stringArg(request, "comando")) == "" || strings.TrimSpace(stringArg(request, "motivo")) == "" {
		return mcp.NewToolResultError("faltan comando y motivo (o resuelto, para quitar uno que la persona resolvió en el chat)"), nil
	}
	if falta := consola.MotivoSinPalabras(strings.TrimSpace(stringArg(request, "motivo"))); falta != "" {
		return mcp.NewToolResultError(falta), nil
	}
	if datos := stringArg(request, "preguntas"); datos != "" {
		if _, err := preguntasDelPedido(root, strings.TrimSpace(stringArg(request, "carpeta")), stringArg(request, "comando"), []byte(datos)); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
	}
	orden := consola.Orden{Despues: listaDeComas(stringArg(request, "despues")), Antes: listaDeComas(stringArg(request, "antes")), Tarea: strings.TrimSpace(stringArg(request, "tarea")), Reactiva: true, DeNuevo: request.GetBool("de_nuevo", false), DePersona: request.GetBool("de_persona", false), Reemplaza: strings.TrimSpace(stringArg(request, "reemplaza"))}
	p, err := consola.PedirEnOrden(root, stringArg(request, "comando"), stringArg(request, "motivo"), strings.TrimSpace(stringArg(request, "carpeta")), orden, time.Now())
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	cola := consola.ColaDe(root, p.Carpeta)
	return mcp.NewToolResultText(fmt.Sprintf("Quedó en %s con la tecla %s: «%s»%s → %s (en %s).\nNo lo ejecutes tú: dile a la persona que lo ejecute desde ese panel (tecla %s y «s  Sí»%s). Puedes ver si quedó hecho o falló con 'qdd consola pedidos'.", panelDe(root, cola), p.Tecla, p.Motivo, conEspera(consola.EsperaDe(cola, p.ID)), p.Comando, p.Carpeta, p.Tecla, aunqueGoal(p))), nil
}

// listaDeComas separa «a, b» en [a b], sin vacíos.
func listaDeComas(s string) []string {
	var out []string
	for _, x := range strings.Split(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}
