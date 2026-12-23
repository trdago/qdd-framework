package cmd

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// Rule: Prohibido usar 'else'
// FND-383: plugins/ (lo que usa qdd certify human corriendo desde este repositorio) y
// cli/cmd/core_assets/core/plugins/ (lo que se instala en .qdd/core) son el mismo plugin. El 2026-12-07 cambió solo
// la copia embebida y el SKILL.md de plugins/ quedó sin «muéstralas en vivo» ni --inicio/--fin. Cada archivo de
// plugins/ es igual a su copia embebida.
// contrato: plugins#1ca86aa6
func TestPlugins_LaCopiaDelRepositorioEsIgualALaEmbebida_FND383(t *testing.T) {
	raiz := filepath.Join("..", "..", "plugins")
	embebida := filepath.Join("core_assets", "core", "plugins")
	n := 0
	filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() && d.Name() == "node_modules" {
			return fs.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(raiz, p)
		a, _ := os.ReadFile(p)
		b, errB := os.ReadFile(filepath.Join(embebida, rel))
		n++
		if errB != nil || !bytes.Equal(a, b) {
			t.Errorf("plugins/%s difiere de cli/cmd/core_assets/core/plugins/%s: copia el que tenga el cambio al otro", rel, rel)
		}
		return nil
	})
	if n == 0 {
		t.Fatal("no se leyó ningún archivo de plugins/")
	}
}
