package modules

import (
	"strings"
	"testing"
)

// MEJ-130 (FND-373): una ficha cuyo YAML no se puede leer (un «: » sin comillas dentro de un texto) existe en disco;
// aprobarla tiene que decir qué línea está rota, no «no existe la ficha».
func TestApprove_FichaIlegibleDiceElErrorDeYAML(t *testing.T) {
	root := gitRepo(t)
	put(t, root, "internal/validador/v.go", "package validador\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "init")
	put(t, root, Dir+"/validador.yaml", "id: validador\nnombre: Validador\nobjetivo_operativo:\n    resumen: lee: y escribe\n")

	_, problems := Approve(root, "validador")
	texto := strings.Join(problems, "\n")
	if strings.Contains(texto, "no existe la ficha") {
		t.Fatalf("la ficha existe pero no se puede leer; no debe decir que no existe: %q", texto)
	}
	for _, want := range []string{"validador.yaml", "line 4", "comillas"} {
		if !strings.Contains(texto, want) {
			t.Errorf("el error debe nombrar %q para poder arreglarla: %q", want, texto)
		}
	}
}

// Sin archivo, el aviso sigue siendo que no existe.
func TestApprove_FichaQueNoExisteSigueDiciendolo(t *testing.T) {
	root := gitRepo(t)
	_, problems := Approve(root, "fantasma")
	if !strings.Contains(strings.Join(problems, "\n"), "no existe la ficha 'fantasma'") {
		t.Fatalf("una ficha sin archivo debe decir que no existe: %q", problems)
	}
}
