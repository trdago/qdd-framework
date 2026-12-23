package cmd

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Sin persona (claude -p) no hay panel que muestre la tarea en curso: declararla no hace nada y lo dice (MEJ-133).
func TestEstadoTool_SinPersonaActivarNoHaceNada_MEJ133(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	t.Setenv("CLAUDE_CODE_SESSION_ID", "esta")
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "sdk-cli")
	root := chdirToTempRepo(t)
	if err := estado.Init(root, []string{"Código"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	res, _ := handleEstadoTool(context.Background(), toolRequest(map[string]interface{}{"accion": "activar", "frente": "x"}))
	if res.IsError || !strings.Contains(resultText(t, res), "sin persona") {
		t.Fatalf("activar sin persona responde que no hace falta: %q", resultText(t, res))
	}
	if en := estado.EnCurso(estado.LeerActividad(root), time.Now()); len(en) != 0 {
		t.Fatalf("sin persona no queda ninguna tarea en curso: %v", en)
	}
}

func TestEstadoTool_SinPersonaElSetNoRecuerdaDeclararLaTarea_MEJ133(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	t.Setenv("CLAUDE_CODE_SESSION_ID", "esta")
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "sdk-cli")
	root := chdirToTempRepo(t)
	if err := estado.Init(root, []string{"Código"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	res, _ := handleEstadoTool(context.Background(), toolRequest(map[string]interface{}{
		"accion": "set", "frente": "x", "nombre": "X", "etapa": "Código", "estado": "ok", "evidencia": "pruebas verdes"}))
	if res.IsError || strings.Contains(resultText(t, res), "accion=activar") {
		t.Fatalf("sin persona, el set no pide declarar la tarea: %q", resultText(t, res))
	}
}

func TestEstadoActiva_SinPersonaNoEnciendeNada_MEJ133(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "sdk-cli")
	root := chdirToTempRepo(t)
	if err := estado.Init(root, []string{"Código"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	salida := salidaDe(t, func() { runEstadoActiva(nil, []string{"x"}) })
	if !strings.Contains(salida, "sin persona") {
		t.Fatalf("qdd estado activa sin persona lo dice: %q", salida)
	}
	if en := estado.EnCurso(estado.LeerActividad(root), time.Now()); len(en) != 0 {
		t.Fatalf("sin persona no queda ninguna tarea en curso: %v", en)
	}
}
