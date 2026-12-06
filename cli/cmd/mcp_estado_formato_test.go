package cmd

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'
// Formato de las preguntas de «Para ti» (2026-12-06): qdd_estado rechaza una pregunta a la persona sin «Para qué» ni
// «Qué espero de ti», y con ellas las guarda en la celda.
func TestEstadoTool_PreguntaALaPersonaConSusSecciones(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := chdirToTempRepo(t)
	if err := estado.Init(root, []string{"Código"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	pregunta := map[string]interface{}{"accion": "set", "frente": "x", "nombre": "X", "etapa": "Código", "estado": "espera",
		"de_quien": "persona", "pide": "decidir", "bloqueo": "¿Cuántos mensajes marca el contador ese día?"}
	res, _ := handleEstadoTool(context.Background(), toolRequest(pregunta))
	if !res.IsError || !strings.Contains(resultText(t, res), "Para qué") {
		t.Fatalf("sin secciones se aceptó: %q", resultText(t, res))
	}
	pregunta["para_que"] = "Comprobar que qdd cuenta los mensajes igual que el proveedor."
	pregunta["espero"] = "Que me escribas el número que ves en el contador."
	res, _ = handleEstadoTool(context.Background(), toolRequest(pregunta))
	if res.IsError {
		t.Fatalf("con secciones: %q", resultText(t, res))
	}
	e, _ := estado.Load(root)
	if c := e.Frentes[0].Celdas["Código"]; c.ParaQue == "" || c.Espero == "" {
		t.Fatalf("la celda no guardó las secciones: %+v", c)
	}
}
