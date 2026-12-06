package cmd

import "testing"

// Rule: Prohibido usar 'else'
// MEJ-107: «qdd estado ver <tarea>» aceptaba cualquier argumento y lo ignoraba. Ahora acepta una tarea (que muestra sola,
// estado.UnaTarea) y rechaza más de una en vez de imprimir el tablero entero.
func TestEstadoVer_AceptaUnaTareaYRechazaMas_MEJ107(t *testing.T) {
	if estadoVerCmd.Args == nil {
		t.Fatal("ver valida sus argumentos")
	}
	if err := estadoVerCmd.Args(estadoVerCmd, []string{"mej-107"}); err != nil {
		t.Fatalf("acepta una tarea: %v", err)
	}
	if err := estadoVerCmd.Args(estadoVerCmd, []string{"a", "b"}); err == nil {
		t.Fatal("dos tareas son un error, no el tablero entero")
	}
}
