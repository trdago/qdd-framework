package cmd

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/baul"
)

// Rule: Prohibido usar 'else'
// Contraste con estándares: guardar y editar reciben --credencial, --enlace y --etiqueta (estas dos se repiten);
// en editar, --etiqueta "" borra las etiquetas. La lista para el panel trae las credenciales que valen.

func TestBaulEstandares_EditarRecibeLasListas(t *testing.T) {
	baulDePrueba(t)
	if err := baul.Guardar(baul.Entrada{Nombre: "gh", Tipo: "github", Donde: baul.EnLlavero}, "ghp_valor-de-prueba-1", time.Now()); err != nil {
		t.Fatal(err)
	}
	cmd := baulEditarCmd
	for _, f := range []string{"credencial", "enlace", "etiqueta"} {
		if cmd.Flags().Lookup(f) == nil || baulGuardarCmd.Flags().Lookup(f) == nil {
			t.Fatalf("guardar y editar reciben --%s", f)
		}
	}
	t.Cleanup(func() {
		for _, f := range []string{"credencial", "enlace", "etiqueta"} {
			cmd.Flags().Lookup(f).Changed = false
		}
		baulCredencial, baulEnlaces, baulEtiquetas = "", nil, nil
	})
	for _, par := range [][2]string{{"credencial", "token"}, {"etiqueta", "ci"}, {"etiqueta", "env:prod"}, {"enlace", "github.com/settings/tokens"}} {
		if err := cmd.Flags().Set(par[0], par[1]); err != nil {
			t.Fatal(err)
		}
	}
	var salida bytes.Buffer
	if err := editarEnBaul(&salida, cmd, "gh"); err != nil {
		t.Fatal(err)
	}
	g, _ := baul.Buscar("gh")
	if g.Credencial != "token" || !slices.Equal(g.Etiquetas, []string{"ci", "env:prod"}) || !slices.Equal(g.Enlaces, []string{"https://github.com/settings/tokens"}) {
		t.Fatalf("editar guarda la credencial y las listas: %+v", g)
	}
	baulEtiquetas = []string{""}
	cmd.Flags().Lookup("enlace").Changed = false
	if err := editarEnBaul(&salida, cmd, "gh"); err != nil {
		t.Fatal(err)
	}
	g, _ = baul.Buscar("gh")
	if len(g.Etiquetas) != 0 || len(g.Enlaces) != 1 {
		t.Fatalf("--etiqueta \"\" borra las etiquetas y lo no dado queda: %+v", g)
	}
	var lista bytes.Buffer
	listarBaulJSON(&lista)
	var d struct {
		Credenciales []string `json:"credenciales"`
	}
	if err := json.Unmarshal(lista.Bytes(), &d); err != nil || !slices.Equal(d.Credenciales, baul.Credenciales) {
		t.Fatalf("la lista para el panel trae las credenciales: %s %v", lista.String(), err)
	}
}
