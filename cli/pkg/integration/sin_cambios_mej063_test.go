package integration

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// MEJ-063: los archivos de reglas de cada IA se reescribían en cada sincronización aunque nada cambiara.
func TestSafeInject_NoReescribeUnArchivoQueNoCambia_MEJ063(t *testing.T) {
	archivo := filepath.Join(t.TempDir(), ".cursorrules")
	if err := SafeInjectIdempotent(archivo); err != nil {
		t.Fatal(err)
	}
	antes := time.Now().Add(-time.Hour).Truncate(time.Second)
	os.Chtimes(archivo, antes, antes)
	if err := SafeInjectIdempotent(archivo); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(archivo); !info.ModTime().Equal(antes) {
		t.Fatalf("sin cambios no se escribe: %v, quería %v", info.ModTime(), antes)
	}
}
