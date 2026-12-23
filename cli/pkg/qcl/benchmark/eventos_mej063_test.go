package benchmark

import (
	"os"
	"path/filepath"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-063: el registro del MCP cambia en cada herramienta; en .qdd/project/metrics quedaba sin seguimiento en git
// status. Va a .qdd/working, que git ignora, y el de antes se mueve sin perder eventos.
func TestEventosMCP_VanALaCarpetaDeTrabajoYMigranLosDeAntes_MEJ063(t *testing.T) {
	root := t.TempDir()
	vieja := filepath.Join(root, ".qdd", "project", "metrics", "mcp_eventos.json")
	escribirJSON(t, vieja, `[{"tool": "qdd_audit", "status": "success"}]`)
	if err := AnotarEventoMCP(root, map[string]string{"tool": "qdd_estado", "status": "start"}); err != nil {
		t.Fatal(err)
	}
	if RutaEventosMCP(root) != filepath.Join(root, ".qdd", "working", "mcp_eventos.json") {
		t.Fatalf("ruta: %s", RutaEventosMCP(root))
	}
	if eventos, _ := LeerEventosMCP(root); len(eventos) != 2 {
		t.Fatalf("el evento de antes se conserva: %d", len(eventos))
	}
	if _, err := os.Stat(vieja); !os.IsNotExist(err) {
		t.Fatalf("el archivo de antes se quita de metrics: %v", err)
	}
	if datos, _ := os.ReadFile(filepath.Join(root, ".qdd", "working", ".gitignore")); string(datos) != "*\n" {
		t.Fatalf("la carpeta de trabajo se ignora sola: %q", datos)
	}
}
