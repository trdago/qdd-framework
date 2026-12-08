package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/consola"
)

// Rule: Prohibido usar 'else'
// Otra oportunidad (la persona, 2026-12-07): el botón del panel corre «qdd consola comprension <pedido> otra» e
// imprime la vista con el mensaje que el panel le pasa a la IA.
func TestConsolaComprension_OtraImprimeLaVistaYElMensaje(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".qdd"), 0o755)
	p, err := consola.PedirEnOrden(root, consola.ComandoMergearPR(69), "Integrar la función nueva al tronco", "", consola.Orden{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	q := func(texto string) comprension.Pregunta {
		return comprension.Pregunta{Texto: texto, Alternativas: []string{"Bien", "Mal uno", "Mal dos", "Mal tres"}, PorQue: "Porque sí.", Evidencia: "mod-a#aaaaaaaa"}
	}
	r := comprension.Registro{Proyecto: comprension.ClaveDelRepositorio(root), Banco: comprension.Banco{PR: 69,
		Puntos: []comprension.Punto{{Tipo: comprension.TipoNegocio, Principal: q("¿Qué?"), Reserva: q("¿Y?")}}},
		Respuestas: []comprension.Respuesta{{Punto: 0, Elegida: 1, Dispositivo: comprension.DispositivoPanel}, {Punto: 0, Reserva: true, Elegida: 2, Dispositivo: comprension.DispositivoPanel}}}
	home, _ := blueprints.Home()
	if err := comprension.Guardar(home, r); err != nil {
		t.Fatal(err)
	}

	var out, errs bytes.Buffer
	if codigo := comprensionEnPanel(root, "pedido:"+p.ID, consola.ResponderOtra, &out, &errs); codigo != 0 {
		t.Fatalf("salió %d: %s", codigo, errs.String())
	}
	var v struct {
		Paso       string `json:"paso"`
		OtraPedida bool   `json:"otra_pedida"`
		Mensaje    string `json:"mensaje"`
	}
	if err := json.Unmarshal(out.Bytes(), &v); err != nil || v.Paso != comprension.PasoSinEntender || !v.OtraPedida || v.Mensaje == "" {
		t.Fatalf("imprime la vista con otra_pedida y el mensaje para la IA: %v %s", err, out.String())
	}
}
