package cmd

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'
// FND-409 (qdd-movile, 2026-12-25): qdd_estado rechaza un ⏳ que enumera opciones en el texto y guarda las que vienen
// aparte («A | B | C»), que llegan como botones.
func TestEstadoTool_OpcionesVanAparte_FND409(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := chdirToTempRepo(t)
	if err := estado.Init(root, []string{"Código"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	pregunta := map[string]interface{}{"accion": "set", "frente": "x", "nombre": "X", "etapa": "Código", "estado": "espera",
		"de_quien": "persona", "pide": "decidir", "bloqueo": "¿Cómo bajamos los 2 audios? (1) con yt-dlp (2) a mano",
		"para_que": "Terminar el audio del video.", "espero": "Que elijas cómo se bajan."}
	res, _ := handleEstadoTool(context.Background(), toolRequest(pregunta))
	if !res.IsError || !strings.Contains(resultText(t, res), "opciones") {
		t.Fatalf("con las opciones en el texto se aceptó: %q", resultText(t, res))
	}
	pregunta["bloqueo"] = "¿Cómo bajamos los 2 audios?"
	pregunta["opciones"] = "Con yt-dlp | A mano"
	res, _ = handleEstadoTool(context.Background(), toolRequest(pregunta))
	if res.IsError {
		t.Fatalf("con opciones aparte: %q", resultText(t, res))
	}
	e, _ := estado.Load(root)
	if got := strings.Join(e.Frentes[0].Celdas["Código"].Opciones, "|"); got != "Con yt-dlp|A mano" {
		t.Fatalf("la celda guardó %q", got)
	}
}

func TestEstadoSet_FlagOpciones_FND409(t *testing.T) {
	if f := estadoSetCmd.Flags().Lookup("opciones"); f == nil {
		t.Fatal("qdd estado set no tiene --opciones")
	}
}
