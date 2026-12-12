package audit

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/contratos"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// RFC 0030, parte 2 con fichas (la persona eligió «Frena y tú apruebas», 2026-12-12): una prueba que cita una promesa
// de una ficha aprobada y cambia lo que espera frena el audit hasta que la persona lo aprueba (HEART-07), como un
// contrato de datos. Con promesas_aprobadas: false vuelve a ser el aviso HEART-06.

const promesaSonda = "La sonda empieza con su marca: separa un sondeo del sistema de una publicación real."

func repoConPromesa(t *testing.T) (string, func(string, string)) {
	t.Helper()
	ficha := strings.Replace(fichaCobros, "estado: borrador", "estado: aprobado", 1)
	ficha = strings.Replace(ficha, "objetivo_tecnologico: {arquitectura: a}", "objetivo_tecnologico:\n    arquitectura: a\n    invariantes:\n        - \""+promesaSonda+"\"", 1)
	root, escribir := repoConCobros(t, ficha)
	escribir("tests/test_aviso.py", "# "+modules.CitaInvariante("cobros", modules.IDInvariante(promesaSonda))+"\ndef test_sonda():\n    assert aviso(True).startswith('🧪 [SONDA]')\n")
	exec.Command("git", "-C", root, "add", "-A").Run()
	exec.Command("git", "-C", root, "commit", "-qm", "prueba").Run()
	escribir("tests/test_aviso.py", "# x\ndef test_sonda():\n    assert aviso(True).startswith('[SONDA]')\n")
	return root, escribir
}

// contrato: fichas#1f288d13
func TestPromesas_CambiarLaPruebaDeUnaPromesaEsperaALaPersona(t *testing.T) {
	root, _ := repoConPromesa(t)
	v := reglasDeDatos(RunModuleHeartCheck(root, false))
	p, ok := v["HEART-07-PROMESA-CAMBIADA"]
	if !ok || p.Recomendacion || !strings.Contains(p.Description, promesaSonda) || !strings.Contains(p.Description, "panel") || !strings.Contains(p.Description, "🧪 [SONDA]") {
		t.Fatalf("HEART-07 bloquea, nombra la promesa y lo que la prueba esperaba: %+v", v)
	}
	if _, repite := v["HEART-06-PRUEBA-ESPERA-OTRA-COSA"]; repite {
		t.Fatal("la prueba ya la frena HEART-07: HEART-06 no la repite")
	}
	if _, datos := v["DATA-02-CONTRATO-CAMBIADO"]; datos {
		t.Fatal("una promesa no es un contrato de datos")
	}
	home := os.Getenv("QDD_HOME")
	pendientes := contratos.Pendientes(home, comprension.ClaveDelRepositorio(root))
	if len(pendientes) != 1 || pendientes[0].Tipo != modules.TipoPromesa {
		t.Fatalf("queda pendiente para el panel como promesa: %+v", pendientes)
	}
	if _, _, err := contratos.Responder(home, comprension.ClaveDelRepositorio(root), pendientes[0].Huella, true, contratos.DispositivoPanel, pendientes[0].Pedido); err != nil {
		t.Fatal(err)
	}
	if _, sigue := reglasDeDatos(RunModuleHeartCheck(root, false))["HEART-07-PROMESA-CAMBIADA"]; sigue {
		t.Fatal("con el sí de la persona, ese cambio exacto pasa")
	}
}

func TestPromesas_ApagadaEsElAvisoDeSiempre(t *testing.T) {
	root, escribir := repoConPromesa(t)
	escribir(".qdd/policies.yaml", "promesas_aprobadas: false\n")
	v := reglasDeDatos(RunModuleHeartCheck(root, false))
	if _, frena := v["HEART-07-PROMESA-CAMBIADA"]; frena {
		t.Fatalf("con promesas_aprobadas: false no frena: %+v", v)
	}
	if h, ok := v["HEART-06-PRUEBA-ESPERA-OTRA-COSA"]; !ok || !h.Recomendacion {
		t.Fatalf("queda el aviso HEART-06: %+v", v)
	}
	if p := contratos.Pendientes(os.Getenv("QDD_HOME"), comprension.ClaveDelRepositorio(root)); len(p) != 0 {
		t.Fatalf("apagada, no le pregunta nada a la persona: %+v", p)
	}
}

func TestPromesas_EncendidaAunqueNoSeNombre(t *testing.T) {
	if !(QDDPolicies{}).PromesasAprobadasEnabled() {
		t.Fatal("promesas_aprobadas viene encendida aunque policies.yaml no la nombre")
	}
	apagada := false
	if (QDDPolicies{PromesasAprobadas: &apagada}).PromesasAprobadasEnabled() {
		t.Fatal("promesas_aprobadas: false la apaga")
	}
}
