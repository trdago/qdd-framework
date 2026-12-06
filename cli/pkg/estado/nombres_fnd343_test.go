package estado

import (
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'

// FND-343 (auditoría de las consolas, 2026-12-04; MEJ-121): «qdd estado activa "Tarea a"» fallaba porque solo
// aceptaba el id, y «validacion-real» no calzaba con la etapa «Validación real». La IA ve el nombre en el tablero, no el
// id: se acepta el nombre de una tarea abierta y la etapa escrita sin tildes, mayúsculas ni espacios, si calza con una sola.
func TestActivar_AceptaElNombreDeLaTarea_FND343(t *testing.T) {
	root := proyectoConTareas(t, "a", "b")
	if err := Activar(root, "Tarea a", "claude-code", ahora); err != nil {
		t.Fatalf("el nombre que se ve en el tablero sirve: %v", err)
	}
	if en := EnCurso(LeerActividad(root), ahora.Add(time.Second)); len(en) != 1 || en["a"].Desde == "" {
		t.Fatalf("queda en curso por su id: %+v", en)
	}
	if id, err := Pulsar(root, "tarea A", FuenteComando, ahora.Add(time.Second)); err != nil || id != "a" {
		t.Fatalf("el pulso también: %q %v", id, err)
	}
	if err := Terminar(root, "Tarea a"); err != nil || len(EnCurso(LeerActividad(root), ahora.Add(2*time.Second))) != 0 {
		t.Fatalf("y terminar: %v", err)
	}
	if err := Activar(root, "Tarea c", "claude-code", ahora); err == nil || !strings.Contains(err.Error(), "no hay una tarea") {
		t.Fatalf("un nombre que no es de ninguna sigue siendo error: %v", err)
	}
}

func TestSet_AceptaLaEtapaSinTildesNiMayusculas_FND343(t *testing.T) {
	root := proyectoConTareas(t, "a")
	if err := Set(root, Cambio{Frente: "a", Etapa: "codigo", Estado: "ok", Evidencia: "go test 3/3"}, ahora); err != nil {
		t.Fatalf("«codigo» es «Código»: %v", err)
	}
	e, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if c := e.Frentes[0].Celdas["Código"]; NormalizarEstado(c.Estado) != Hecho {
		t.Fatalf("queda en la etapa del archivo: %+v", e.Frentes[0].Celdas)
	}
	if err := Set(root, Cambio{Frente: "a", Etapa: "Diseño", Estado: "ok", Evidencia: "x"}, ahora); err == nil || !strings.Contains(err.Error(), "etapas: Código") {
		t.Fatalf("una etapa que no calza lista las válidas: %v", err)
	}
}
