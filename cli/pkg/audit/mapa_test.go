package audit

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// RFC 0035, fase 1: MAP-01 y MAP-02 avisan sin bloquear, y con mapa_de_funcionalidades: false no corren.
// contrato: cobertura-auditoria#e809833d
// contrato: gate-pruebas#d06bf46b
func TestMapa_AvisaSinBloquearYLaPoliticaLoApaga_RFC0035(t *testing.T) {
	root := t.TempDir()
	escribirArchivo(t, root, ".qdd/project/modules/pedidos.yaml", "id: pedidos\nnombre: Pedidos\nestado: aprobado\nrutas: [src]\nobjetivo_operativo:\n    problema: p\n    usuarios: u\n    criterio_de_exito: c\nobjetivo_tecnologico:\n    arquitectura: a\n    invariantes:\n        - La persona aprueba un pedido.\n")
	escribirArchivo(t, root, ".qdd/project/flujos/mapa.yaml", "formato: 1\nid: mapa\nnombre: Mapa\nnodos:\n    - id: a\n      tipo: resultado\n      nombre: Aprobar\n      promesas: [pedidos#00000000]\n")
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	vs := RunMapaCheck(root, true)
	if len(vs) != 1 || vs[0].RuleID != "MAP-02-MAPA-DESFASADO" || !vs[0].Recomendacion || vs[0].File != ".qdd/project/flujos/mapa.yaml" {
		t.Fatalf("el nodo que cita una promesa inexistente avisa sin bloquear: %+v", vs)
	}
	if vs := RunMapaCheck(root, false); len(vs) != 0 {
		t.Fatalf("con la política apagada no corre: %+v", vs)
	}
	if (QDDPolicies{}).MapaDeFuncionalidadesEnabled() != true {
		t.Fatal("viene encendida por defecto")
	}
	_ = modules.Dir
	var todas []Violation
	NewEngine(root).runCoreChecks(LoadPolicies(root), &todas)
	if !tieneRegla(todas, "MAP-02-MAPA-DESFASADO") {
		t.Fatalf("qdd audit trae el aviso del mapa: %+v", todas)
	}
}

func escribirArchivo(t *testing.T, root, ruta, texto string) {
	t.Helper()
	p := filepath.Join(root, ruta)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(texto), 0o644); err != nil {
		t.Fatal(err)
	}
}
