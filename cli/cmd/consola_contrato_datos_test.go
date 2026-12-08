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
	"github.com/qdd-framework/qdd/pkg/contratos"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// RFC 0032, DATA-02: el botón del panel corre «qdd consola contrato <id> <si|no>» e imprime el estado y el mensaje para
// la IA.
// contrato: fichas#68f50faa
// contrato: fichas#802b72fd
// contrato: fichas#a54fc6ae
func TestConsolaContrato_ElNoImprimeElMensajeParaLaIA(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".qdd"), 0o755)
	home, _ := blueprints.Home()
	c := modules.CambioDeContrato{Ficha: "cobros", Superficie: "exportar_csv", Archivo: "tests/test_csv.py", Antes: []string{"a"}, Ahora: []string{"b"}, Huella: "abc123def456"}
	if _, err := contratos.Sincronizar(home, comprension.ClaveDelRepositorio(root), root, []modules.CambioDeContrato{c}, time.Now()); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if codigo := contratoEnPanel(root, "contrato:abc123def456", "no", &out, &errs); codigo != 0 {
		t.Fatalf("salió %d: %s", codigo, errs.String())
	}
	var r struct {
		Estado  string `json:"estado"`
		Mensaje string `json:"mensaje"`
	}
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || r.Estado != contratos.Rechazado || r.Mensaje == "" {
		t.Fatalf("imprime el estado y el mensaje: %v %s", err, out.String())
	}
	if codigo := contratoEnPanel(root, "contrato:abc123def456", "si", &out, &errs); codigo == 0 {
		t.Fatal("una respuesta no se cambia con otro clic")
	}
}
