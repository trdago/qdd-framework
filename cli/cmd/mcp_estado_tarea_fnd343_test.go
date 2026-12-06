package cmd

import (
	"context"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'

// FND-343 (MEJ-110): dos consolas llamaron qdd_estado accion=activar con tarea=<id>, como el CLI, y la tool respondía
// que no había tarea porque solo leía «frente». «tarea» vale como «frente» cuando este falta.
func TestEstadoTool_TareaValeComoFrente_FND343(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := chdirToTempRepo(t)
	if err := estado.Init(root, []string{"Código"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	handleEstadoTool(context.Background(), toolRequest(map[string]interface{}{
		"accion": "set", "frente": "x", "nombre": "X", "etapa": "Código", "estado": "falla", "falla": "rompe",
	}))
	res, _ := handleEstadoTool(context.Background(), toolRequest(map[string]interface{}{"accion": "activar", "tarea": "x"}))
	if res.IsError || len(estado.EnCurso(estado.LeerActividad(root), time.Now())) != 1 {
		t.Fatalf("activar con tarea=x: %q", resultText(t, res))
	}
	res, _ = handleEstadoTool(context.Background(), toolRequest(map[string]interface{}{"accion": "set", "tarea": "x", "etapa": "Código", "estado": "ok", "evidencia": "go test 1/1"}))
	if res.IsError {
		t.Fatalf("set con tarea=x: %q", resultText(t, res))
	}
	res, _ = handleEstadoTool(context.Background(), toolRequest(map[string]interface{}{"accion": "terminar", "tarea": "x"}))
	if res.IsError || len(estado.EnCurso(estado.LeerActividad(root), time.Now())) != 0 {
		t.Fatalf("terminar con tarea=x: %q", resultText(t, res))
	}
}
