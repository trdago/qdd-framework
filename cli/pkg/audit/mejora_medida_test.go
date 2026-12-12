package audit

import (
	"os/exec"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0034 (la persona eligió «Por ficha, frena sin medir», 2026-12-12): al final, el código cambiado dentro de una
// ficha aprobada que no es un arreglo frena si la ficha no dice qué fue (MEJ-01), y una mejora registrada sin medir
// también (MEJ-02). Con mejora_medida: false solo se recomienda.

func repoConCobrosAprobado(t *testing.T) (string, func(string, string)) {
	t.Helper()
	root, escribir := repoConCobros(t, strings.Replace(fichaCobros, "estado: borrador", "estado: aprobado", 1))
	escribir("cobros/tienda.py", "def crear_cliente(nombre):\n    return nombre.strip()\n")
	return root, escribir
}

func reglasDeMejora(root string) map[string]Violation {
	return reglasDeDatos(RunMejoraMedida(root, LoadPolicies(root).MejoraMedidaEnabled()))
}

// contrato: fichas#203d9d79
func TestMejoraMedida_CodigoSinDeclararFrenaYDiceComo(t *testing.T) {
	root, _ := repoConCobrosAprobado(t)
	v, ok := reglasDeMejora(root)["MEJ-01-SIN-DECLARAR"]
	if !ok || v.Recomendacion || !strings.Contains(v.Description, "cobros/tienda.py") {
		t.Fatalf("frena y nombra el código: %+v", v)
	}
	for _, want := range []string{"invariante", "mejoras", "antes", "despues", "calidad", "significa", "finding"} {
		if !strings.Contains(v.Description, want) {
			t.Errorf("dice cómo declararlo; falta %q: %s", want, v.Description)
		}
	}
}

// contrato: fichas#203d9d79
// contrato: fichas#90531259
func TestMejoraMedida_UnaMejoraSinMedirFrena(t *testing.T) {
	root, escribir := repoConCobrosAprobado(t)
	ficha := strings.Replace(fichaCobros, "estado: borrador", "estado: aprobado", 1) +
		"mejoras:\n    - {fecha: 2026-12-12, que: más rápido, metrica: ms, antes: lento, despues: 4, como: pytest, calidad: '', significa: s}\n"
	escribir(".qdd/project/modules/cobros.yaml", ficha)
	r := reglasDeMejora(root)
	if _, sigue := r["MEJ-01-SIN-DECLARAR"]; sigue {
		t.Fatalf("el registro declara la mejora: %+v", r)
	}
	v, ok := r["MEJ-02-MEJORA-SIN-MEDIR"]
	if !ok || v.Recomendacion || !strings.Contains(v.Description, "calidad") || !strings.Contains(v.Description, "antes") {
		t.Fatalf("pero sin calidad ni número no está medida: %+v", r)
	}
}

// contrato: cobertura-auditoria#ae51b1ca
func TestMejoraMedida_ApagadaSoloRecomienda(t *testing.T) {
	root, escribir := repoConCobrosAprobado(t)
	escribir(".qdd/policies.yaml", "mejora_medida: false\n")
	if v := reglasDeMejora(root)["MEJ-01-SIN-DECLARAR"]; !v.Recomendacion {
		t.Fatalf("con mejora_medida: false solo recomienda: %+v", v)
	}
}

func TestMejoraMedida_SinCambiosNoDiceNada(t *testing.T) {
	root, _ := repoConCobrosAprobado(t)
	exec.Command("git", "-C", root, "checkout", "--", ".").Run()
	if r := reglasDeMejora(root); len(r) != 0 {
		t.Fatalf("sin código cambiado no hay nada que declarar: %+v", r)
	}
}

// contrato: gate-pruebas#935b2fcc
func TestMejoraMedida_GradualRecomiendaMientrasNoSeNombre(t *testing.T) {
	root, escribir := repoConCobrosAprobado(t)
	escribir(".qdd/policies.yaml", "adopcion: gradual\n")
	v := RunMejoraMedida(root, LoadPolicies(root).MejoraMedidaEnabled())
	marcarRecomendaciones(LoadPolicies(root), ClavesNombradas(root), v)
	if len(v) != 1 || !v[0].Recomendacion {
		t.Fatalf("en gradual, sin nombrar mejora_medida, se recomienda: %+v", v)
	}
	escribir(".qdd/policies.yaml", "adopcion: gradual\nmejora_medida: true\n")
	v = RunMejoraMedida(root, LoadPolicies(root).MejoraMedidaEnabled())
	marcarRecomendaciones(LoadPolicies(root), ClavesNombradas(root), v)
	if len(v) != 1 || v[0].Recomendacion {
		t.Fatalf("nombrada en true, frena también en gradual: %+v", v)
	}
}
