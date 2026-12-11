package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-063: .qdd/working es estado de la máquina y en un proyecto sin una línea para ella en su .gitignore quedaba siempre
// sin seguimiento en git status. Se ignora sola, con su propio .gitignore, como ./tmp.
func TestMarcarComando_LaCarpetaDeTrabajoSeIgnoraSola_MEJ063(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".qdd"), 0o755)
	marcarComando(root, "audit")
	datos, err := os.ReadFile(filepath.Join(root, ".qdd", "working", ".gitignore"))
	if err != nil || string(datos) != "*\n" {
		t.Fatalf(".qdd/working/.gitignore debe ignorar todo: %q %v", datos, err)
	}
	os.WriteFile(filepath.Join(root, ".qdd", "working", ".gitignore"), []byte("*\n!propio\n"), 0o644)
	marcarComando(root, "audit")
	if datos, _ := os.ReadFile(filepath.Join(root, ".qdd", "working", ".gitignore")); string(datos) != "*\n!propio\n" {
		t.Fatalf("uno que ya existe no se pisa: %q", datos)
	}
}
