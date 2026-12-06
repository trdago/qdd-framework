package baul

import (
	"slices"
	"testing"
)

// Rule: Prohibido usar 'else'
// Propuestas del contraste con estándares (FIDO CXF, 1Password, Bitwarden, KeePass; el modo goal eligió la opción
// recomendada el 2026-11-26): cada acceso puede llevar su tipo de credencial (lista cerrada), varias URLs (la de
// rotar el token, la consola) y etiquetas. Modificar el token sin repetirlas las conserva.

func TestEstandares_CredencialEnlacesYEtiquetasSeNormalizan(t *testing.T) {
	entorno(t)
	latir(t)
	e := Entrada{Nombre: "sendgrid", Tipo: "otro", URL: "app.sendgrid.com", Donde: EnLlavero, Credencial: "Token",
		Enlaces:   []string{"app.sendgrid.com/settings/api_keys", "https://app.sendgrid.com/settings/api_keys", "HTTPS://Docs.SendGrid.com"},
		Etiquetas: []string{"Correo", "env:prod", "correo"}}
	if err := Guardar(e, "SG.valor-de-prueba-123", ahora); err != nil {
		t.Fatal(err)
	}
	g, _ := Buscar("sendgrid")
	if g.Credencial != "token" {
		t.Errorf("la credencial va en minúsculas: %q", g.Credencial)
	}
	if !slices.Equal(g.Enlaces, []string{"https://app.sendgrid.com/settings/api_keys", "https://docs.sendgrid.com"}) {
		t.Errorf("los enlaces van con https, sin repetir: %v", g.Enlaces)
	}
	if !slices.Equal(g.Etiquetas, []string{"correo", "env:prod"}) {
		t.Errorf("las etiquetas van en minúsculas, sin repetir: %v", g.Etiquetas)
	}
	if err := Guardar(Entrada{Nombre: "sendgrid", Tipo: "otro", Donde: EnLlavero}, "SG.otro-valor-4567", ahora); err != nil {
		t.Fatal(err)
	}
	g, _ = Buscar("sendgrid")
	if g.Credencial != "token" || len(g.Enlaces) != 2 || len(g.Etiquetas) != 2 {
		t.Errorf("modificar el token sin repetirlas las conserva: %+v", g)
	}
}

func TestEstandares_LoQueNoValeSeRechaza(t *testing.T) {
	entorno(t)
	malas := []Entrada{
		{Credencial: "llave-maestra"},
		{Etiquetas: []string{"dos palabras"}},
		{Enlaces: []string{"no es una url con espacios"}},
		{Enlaces: []string{"a.cl", "b.cl", "c.cl", "d.cl", "e.cl", "f.cl"}},
	}
	for _, m := range malas {
		m.Nombre, m.Tipo, m.Donde = "malo", "github", EnLlavero
		if _, err := completar(m); err == nil {
			t.Errorf("se rechaza: %+v", m)
		}
	}
}

func TestEstandares_EditarCambiaOBorraLasListas(t *testing.T) {
	entorno(t)
	latir(t)
	if err := Guardar(Entrada{Nombre: "gh", Tipo: "github", Donde: EnLlavero, Etiquetas: []string{"ci"}, Enlaces: []string{"github.com/settings/tokens"}}, "ghp_valor-de-prueba-1", ahora); err != nil {
		t.Fatal(err)
	}
	nada := []string{}
	credencial := "password"
	if err := Editar("gh", Cambios{Etiquetas: &nada, Credencial: &credencial}, ahora); err != nil {
		t.Fatal(err)
	}
	g, _ := Buscar("gh")
	if len(g.Etiquetas) != 0 || len(g.Enlaces) != 1 || g.Credencial != "password" {
		t.Fatalf("una lista dada vacía se borra, la que no se dio se conserva: %+v", g)
	}
}
