package modules

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0033 (la persona, 2026-12-08: «lo mismo para clean architecture y estructura hexagonal»): la ficha declara sus
// capas de adentro hacia afuera, y el audit revisa que las dependencias apunten solo hacia adentro.

func TestCapas_LaFichaLasLeeYLasValida(t *testing.T) {
	m, err := Parse([]byte("id: cobros\nobjetivo_tecnologico:\n    capas:\n        - {nombre: dominio, rutas: [cobros/dominio/]}\n        - {nombre: adaptadores, rutas: []}\n        - {nombre: '', rutas: [cobros/cli.py]}\n"))
	if err != nil || len(m.ObjetivoTecnologico.Capas) != 3 || m.ObjetivoTecnologico.Capas[0].Rutas[0] != "cobros/dominio/" {
		t.Fatalf("capas = %+v, err %v", m.ObjetivoTecnologico.Capas, err)
	}
	problemas := strings.Join(m.validarCampos(), "\n")
	for _, want := range []string{"capas[1].rutas", "capas[2].nombre"} {
		if !strings.Contains(problemas, want) {
			t.Errorf("falta %q en:\n%s", want, problemas)
		}
	}
	if strings.Contains(problemas, "capas[0]") {
		t.Errorf("la capa 0 está bien:\n%s", problemas)
	}
}

func TestCapas_CapaDeUnaRuta(t *testing.T) {
	m := Module{ObjetivoTecnologico: ObjetivoTecnologico{Capas: []Capa{
		{Nombre: "dominio", Rutas: []string{"cobros/dominio"}},
		{Nombre: "adaptadores", Rutas: []string{"cobros/adaptadores/", "cobros/cli.py"}},
	}}}
	casos := map[string]int{"cobros/dominio/factura.py": 0, "cobros/adaptadores/db.py": 1, "cobros/cli.py": 1, "cobros/dominio2/x.py": -1, "otro/x.py": -1}
	for ruta, want := range casos {
		if got := m.CapaDe(ruta); got != want {
			t.Errorf("%s: capa %d, want %d", ruta, got, want)
		}
	}
}

func TestCapas_ElContextoLasMuestraEnOrden(t *testing.T) {
	root := t.TempDir()
	escribir(t, root, Dir+"/cobros.yaml", `id: cobros
nombre: Cobros
estado: aprobado
rutas: [cobros]
objetivo_operativo: {problema: p, criterio_de_exito: c}
objetivo_tecnologico:
    arquitectura: a
    capas:
        - {nombre: dominio, rutas: [cobros/dominio/]}
        - {nombre: adaptadores, rutas: [cobros/cli.py]}
pruebas: {comandos: [pytest]}
`)
	escribir(t, root, "cobros/cli.py", "x = 1\n")
	out := BuildContext(ContextInput{Root: root, Paths: []string{"cobros/cli.py"}})
	i, j := strings.Index(out, "1. dominio: cobros/dominio/"), strings.Index(out, "2. adaptadores: cobros/cli.py")
	if i < 0 || j < i || !strings.Contains(out, "solo las de más adentro") {
		t.Fatalf("el contexto muestra las capas en orden y la regla:\n%s", out)
	}
}
