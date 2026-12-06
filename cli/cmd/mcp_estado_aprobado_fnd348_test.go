package cmd

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'

// FND-348: aprobado=true sin requiere_aprobacion dejaba un 🔑 sin nada que aprobar («no espera aprobación»), escrito con
// la etapa como la mandó la IA y atado a la tarea en curso de la sesión, no a la que se aprueba.
func TestEstadoTool_PedirAprobacionDejaUnPedidoQueSePuedeAprobar_FND348(t *testing.T) {
	root := chdirToTempRepo(t)
	t.Setenv("QDD_HOME", t.TempDir())
	if err := estado.Init(root, []string{"Código", "Producción"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	res, _ := handleEstadoTool(context.Background(), toolRequest(map[string]interface{}{
		"accion": "set", "frente": "deploy", "nombre": "Deploy", "etapa": "produccion", "estado": "espera",
		"bloqueo": "¿Despliego v1.0.0?", "de_quien": "persona", "pide": "decidir", "aprobado": true,
		"para_que": "Publicar la versión nueva para quienes usan el servicio.", "espero": "Que digas si se despliega o espera.",
	}))
	if res.IsError {
		t.Fatalf("pedir la aprobación de un ⏳ se escribe: %q", resultText(t, res))
	}
	pedidos := consola.Pedidos(root)
	if len(pedidos) != 1 {
		t.Fatalf("queda el pedido 🔑: %+v", pedidos)
	}
	p := pedidos[0]
	if p.Tarea != "deploy" || p.Etapa != "Producción" || !strings.Contains(p.Comando, "'Producción'") {
		t.Fatalf("el 🔑 extiende la celda que aprueba, con su nombre: %+v", p)
	}
	if err := estado.Aprobar(root, "deploy", "Producción", time.Now()); err != nil {
		t.Fatalf("la celda espera esa aprobación: %v", err)
	}
}
