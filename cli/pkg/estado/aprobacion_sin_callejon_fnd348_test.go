package estado

import (
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'

// FND-348 (MEJ-124, auditoría de las consolas, 2026-12-04): pedir una aprobación terminaba en un callejón. Un ✅ que
// requería aprobación se rechazaba con EPF-C06 sin decir cómo pedirla; la consola lo intentaba de nuevo con --aprobado y
// sin --requiere-aprobacion, el ✅ entraba sin nada que aprobar y el pedido 🔑 fallaba con «no espera aprobación».
// Con la etapa escrita sin tilde, el 🔑 tampoco encontraba la celda.
func TestSet_EPFC06_DiceComoPedirLaAprobacion_FND348(t *testing.T) {
	root := t.TempDir()
	ahora := time.Now()
	if err := Init(root, []string{"Código", "Producción"}, ahora); err != nil {
		t.Fatal(err)
	}
	c := Cambio{Frente: "deploy", Nombre: "Deploy", Etapa: "Producción", Estado: "ok", Evidencia: "v1.0.0", RequiereAprobacion: "persona"}
	err := Set(root, c, ahora)
	if err == nil || !strings.Contains(err.Error(), "EPF-C06") {
		t.Fatalf("sin aprobación no pasa a ✅: %v", err)
	}
	for _, quiere := range []string{"⏳", "--aprobado"} {
		if !strings.Contains(err.Error(), quiere) {
			t.Errorf("el rechazo dice cómo pedirla (%q): %v", quiere, err)
		}
	}
}

func TestSet_PedirAprobacionDejaLaCeldaEsperandola_FND348(t *testing.T) {
	root := t.TempDir()
	ahora := time.Now()
	if err := Init(root, []string{"Código", "Producción"}, ahora); err != nil {
		t.Fatal(err)
	}
	sinRequisito := Cambio{Frente: "deploy", Nombre: "Deploy", Etapa: "Producción", Estado: "ok", Evidencia: "v1.0.0", PideAprobacion: true}
	if err := Set(root, sinRequisito, ahora); err == nil || !strings.Contains(err.Error(), "EPF-C06") {
		t.Fatalf("pedir la aprobación de un ✅ no lo deja en ✅ sin nada que aprobar: %v", err)
	}
	espera := Cambio{Frente: "deploy", Nombre: "Deploy", Etapa: "Producción", Estado: "espera", Bloqueo: "¿Despliego v1.0.0?", DeQuien: "persona", PideAprobacion: true}
	if err := Set(root, espera, ahora); err != nil {
		t.Fatal(err)
	}
	if err := Aprobar(root, "deploy", "Producción", ahora); err != nil {
		t.Fatalf("la celda espera la aprobación que se pidió: %v", err)
	}
}

func TestAprobar_EntiendeLaEtapaYLaTareaComoSet_FND348(t *testing.T) {
	root := t.TempDir()
	ahora := time.Now()
	if err := Init(root, []string{"Código", "Producción"}, ahora); err != nil {
		t.Fatal(err)
	}
	espera := Cambio{Frente: "deploy", Nombre: "Deploy a producción", Etapa: "produccion", Estado: "espera", Bloqueo: "¿Despliego?", DeQuien: "persona", RequiereAprobacion: "persona"}
	if err := Set(root, espera, ahora); err != nil {
		t.Fatal(err)
	}
	if err := Aprobar(root, "Deploy a producción", "produccion", ahora); err != nil {
		t.Fatalf("aprobar acepta lo mismo que set: %v", err)
	}
	e, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if !e.Frentes[0].Celdas["Producción"].Aprobado {
		t.Fatalf("quedó aprobada: %+v", e.Frentes[0].Celdas["Producción"])
	}
}
