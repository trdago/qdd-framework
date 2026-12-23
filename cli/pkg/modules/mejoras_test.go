package modules

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0034 (la persona, 2026-12-12, eligió «Por ficha, frena sin medir»): el código que cambia dentro de una ficha
// aprobada, si no es un arreglo, lo declara la ficha: una promesa nueva (funcionalidad nueva) o un registro de mejora
// medido. La ficha lo dice; QDD no lo adivina del diff (medido en 300 PRs: deducirlo no basta).

func proyectoAprobado(t *testing.T) string {
	t.Helper()
	root, _ := proyectoConFichaCobros(t)
	if _, problemas := Approve(root, "cobros"); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "aprobada")
	return root
}

func mejoraCompleta() Mejora {
	return Mejora{Fecha: "2026-12-12", Que: "crear un cliente valida en un solo paso", Metrica: "ms por cliente",
		Antes: "12", Despues: "4", Como: "pytest --benchmark-only tests/test_tienda.py",
		Calidad: "pasan las mismas pruebas, sin regresiones", Significa: "cargar 1.000 clientes toma 4 s y no 12"}
}

func declaracionDe(t *testing.T, root string) Declaracion {
	t.Helper()
	m, ok := Find(root, "cobros")
	if !ok {
		t.Fatal("sin ficha cobros")
	}
	return DeclaracionDelCambio(root, m)
}

// contrato: fichas#203d9d79
func TestDeclaracion_CodigoCambiadoSinDecirQueFue(t *testing.T) {
	root := proyectoAprobado(t)
	put(t, root, "cobros/tienda.py", "class Tienda:\n    def crear_cliente(self, nombre):\n        return nombre.strip()\n")
	put(t, root, "cobros/ayuda.py", "def limpiar(x):\n    return x\n")
	put(t, root, "tests/test_tienda.py", "def test_crear():\n    assert True\n")
	d := declaracionDe(t, root)
	if strings.Join(d.Codigo, ",") != "cobros/ayuda.py,cobros/tienda.py" || d.Declarado() {
		t.Fatalf("el código cambiado en sus rutas, sin las pruebas, y sin declarar: %+v", d)
	}
}

// contrato: fichas#203d9d79
func TestDeclaracion_UnaPromesaNuevaEsFuncionalidadNueva(t *testing.T) {
	root := proyectoAprobado(t)
	put(t, root, "cobros/tienda.py", "class Tienda:\n    def crear_cliente(self, nombre):\n        return nombre.strip()\n")
	m, _ := Find(root, "cobros")
	m.ObjetivoTecnologico.Invariantes = []string{"Un cliente nunca queda con espacios al borde del nombre."}
	Save(root, m)
	d := declaracionDe(t, root)
	if !d.Declarado() || len(d.PromesasNuevas) != 1 {
		t.Fatalf("la promesa nueva declara funcionalidad nueva: %+v", d)
	}
}

// contrato: fichas#203d9d79
func TestDeclaracion_UnaMejoraRegistradaDeclaraLaMejora(t *testing.T) {
	root := proyectoAprobado(t)
	put(t, root, "cobros/tienda.py", "class Tienda:\n    def crear_cliente(self, nombre):\n        return nombre\n\n\n# más rápido\n")
	m, _ := Find(root, "cobros")
	m.Mejoras = []Mejora{mejoraCompleta()}
	if _, problemas := Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	d := declaracionDe(t, root)
	if !d.Declarado() || len(d.MejorasNuevas) != 1 || d.MejorasNuevas[0].Despues != "4" {
		t.Fatalf("el registro nuevo declara la mejora: %+v", d)
	}
}

func TestDeclaracion_UnArregloConSuFindingNoPideNada(t *testing.T) {
	root := proyectoAprobado(t)
	put(t, root, "cobros/tienda.py", "class Tienda:\n    def crear_cliente(self, nombre):\n        return nombre or 'sin nombre'\n")
	put(t, root, ".qdd/project/findings/FND-001.md", "# FND-001\n")
	if d := declaracionDe(t, root); !d.Declarado() || !d.Arreglo {
		t.Fatalf("un arreglo trae su finding: %+v", d)
	}
}

func TestDeclaracion_SinCodigoOEnBorradorNoPideNada(t *testing.T) {
	root := proyectoAprobado(t)
	put(t, root, "cobros/LEEME.md", "# Cobros\n")
	if d := declaracionDe(t, root); len(d.Codigo) != 0 {
		t.Fatalf("documentación no es código: %+v", d)
	}
	borrador, _ := proyectoConFichaCobros(t)
	put(t, borrador, "cobros/tienda.py", "class Tienda:\n    pass\n")
	if d := declaracionDe(t, borrador); len(d.Codigo) != 0 {
		t.Fatalf("una ficha en borrador todavía no tiene nada aprobado que declarar: %+v", d)
	}
}

// contrato: fichas#90531259
func TestProblemasDeMejora_FaltaUnCampoOElNumero(t *testing.T) {
	if p := ProblemasDeMejora(mejoraCompleta()); len(p) != 0 {
		t.Fatalf("completa: %v", p)
	}
	sinCalidad := mejoraCompleta()
	sinCalidad.Calidad = " "
	if p := strings.Join(ProblemasDeMejora(sinCalidad), ";"); !strings.Contains(p, "calidad") {
		t.Fatalf("una mejora nunca se registra sin calidad: %q", p)
	}
	conPalabras := mejoraCompleta()
	conPalabras.Antes = "lento"
	conPalabras.Despues = "3,5"
	if p := strings.Join(ProblemasDeMejora(conPalabras), ";"); !strings.Contains(p, "antes") || strings.Contains(p, "despues") {
		t.Fatalf("antes y despues son números (la coma decimal vale): %q", p)
	}
}

// contrato: metodo#d1762360
func TestMejoras_LaFichaLasGuardaYElContextoLasMuestra(t *testing.T) {
	root := proyectoAprobado(t)
	m, _ := Find(root, "cobros")
	m.Mejoras = []Mejora{mejoraCompleta()}
	if _, problemas := Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	g, _ := Find(root, "cobros")
	if len(g.Mejoras) != 1 || g.Mejoras[0].Significa != mejoraCompleta().Significa {
		t.Fatalf("la ficha guarda sus mejoras: %+v", g.Mejoras)
	}
	if ctx := BuildContext(ContextInput{Root: root, Paths: []string{"cobros/tienda.py"}}); !strings.Contains(ctx, "12 → 4 ms por cliente") || !strings.Contains(ctx, "cargar 1.000 clientes") {
		t.Fatalf("la próxima sesión ve qué se mejoró, cuánto y qué significa:\n%s", ctx)
	}
}
