package consola

import (
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/contratos"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// RFC 0032, DATA-02: un cambio a un contrato de datos espera a la persona en «▶ Para ti», con el antes y el ahora; su
// sí o su no lo registra qdd y el no le dice a la IA qué hacer.

// contrato: fichas#68f50faa
func TestContratos_UnCambioPendienteSeVeEnElPanelYLaPersonaLoRechaza(t *testing.T) {
	root := proyectoConCola(t)
	home, _ := blueprints.Home()
	c := modules.CambioDeContrato{Ficha: "cobros", Superficie: "exportar_csv", Archivo: "tests/test_csv.py",
		Antes: []string{"assert filas[0] == ['id', 'total']"}, Ahora: []string{"assert filas[0] == ['id', 'total', 'moneda']"}, Huella: "abc123def456"}
	if _, err := contratos.Sincronizar(home, comprension.ClaveDelRepositorio(root), "/w/uno", []modules.CambioDeContrato{c}, enCola); err != nil {
		t.Fatal(err)
	}
	var a *Accion
	for _, x := range Acciones(root, false) {
		if x.Tipo == TipoContrato {
			a = &x
		}
	}
	if a == nil || a.ID != "contrato:abc123def456" || a.Carpeta != "/w/uno" || a.Contrato == nil || a.Contrato.Ahora[0] != c.Ahora[0] || !strings.Contains(a.Etiqueta, "exportar_csv") || a.Tecla != "" {
		t.Fatalf("la acción del panel trae el antes y el ahora, sin tecla: %+v", a)
	}

	r, mensaje, err := ResponderContrato(root, a.ID, "no", contratos.DispositivoPanel, enCola)
	if err != nil || r.Estado != contratos.Rechazado || !strings.Contains(mensaje, "como estaban") {
		t.Fatalf("r %+v, mensaje %q, err %v", r, mensaje, err)
	}
	for _, x := range Acciones(root, false) {
		if x.Tipo == TipoContrato {
			t.Fatalf("respondido, sale del panel: %+v", x)
		}
	}
	if _, _, err := ResponderContrato(root, a.ID, "quizas", contratos.DispositivoPanel, enCola); err == nil {
		t.Fatal("solo sí o no")
	}
}

// contrato: fichas#1f288d13
func TestContratos_UnaPromesaSePreguntaComoPromesaDeLaFicha(t *testing.T) {
	root := proyectoConCola(t)
	home, _ := blueprints.Home()
	c := modules.CambioDeContrato{Tipo: modules.TipoPromesa, Ficha: "avisos", Superficie: "La sonda empieza con su marca.", Archivo: "aviso_test.go",
		Antes: []string{"HasPrefix(p, \"🧪 [SONDA]\")"}, Ahora: []string{"HasPrefix(p, \"[SONDA]\")"}, Huella: "fed654cba321"}
	if _, err := contratos.Sincronizar(home, comprension.ClaveDelRepositorio(root), "/w/uno", []modules.CambioDeContrato{c}, enCola); err != nil {
		t.Fatal(err)
	}
	var a *Accion
	for _, x := range Acciones(root, false) {
		if x.Tipo == TipoContrato {
			a = &x
		}
	}
	if a == nil || !strings.Contains(a.Etiqueta, "avisos") || !strings.Contains(a.Etiqueta, "promete") || strings.Contains(a.Etiqueta, "contrato") {
		t.Fatalf("la pregunta habla de la promesa de la ficha, no de un contrato de datos: %+v", a)
	}
	_, mensaje, err := ResponderContrato(root, a.ID, "no", contratos.DispositivoPanel, enCola)
	if err != nil || !strings.Contains(mensaje, "La sonda empieza con su marca.") || strings.Contains(mensaje, "contrato de datos") {
		t.Fatalf("el no le dice a la IA qué promesa sostener: %q, %v", mensaje, err)
	}
}
