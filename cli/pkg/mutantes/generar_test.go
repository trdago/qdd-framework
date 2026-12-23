package mutantes

import (
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0031, fase 1: un mutante es un error pequeño en una línea que cambió. Las operaciones son de texto y valen para
// cualquier lenguaje; nunca tocan lo que está entre comillas ni un comentario, y la misma línea da siempre el mismo.

func TestDeLinea_CadaOperadorEnSuOrden(t *testing.T) {
	casos := []struct{ linea, despues, operador string }{
		{"    if total <= limite:", "    if total < limite:", "comparacion"},
		{"\treturn a >= b", "\treturn a > b", "comparacion"},
		{"if x == 0 {", "if x != 0 {", "comparacion"},
		{"if ok && listo {", "if ok || listo {", "logico"},
		{"    return neto + iva", "    return neto - iva", "aritmetica"},
		{"    resto = total - pagado", "    resto = total + pagado", "aritmetica"},
		{"    if dias > plazo:", "    if dias >= plazo:", "comparacion"},
		{"    activo = True", "    activo = False", "booleano"},
		{"\tlisto := false", "\tlisto := true", "booleano"},
		{"    if pagada and emitida:", "    if pagada or emitida:", "logico"},
		{"    iva = neto * 19 // 100", "    iva = neto * 20 // 100", "numero"},
	}
	for _, c := range casos {
		m, ok := DeLinea("a.py", 7, c.linea)
		if !ok || m.Despues != c.despues || m.Operador != c.operador || m.Antes != c.linea || m.Linea != 7 {
			t.Errorf("%q: %+v (ok %v), se esperaba %q por %s", c.linea, m, ok, c.despues, c.operador)
		}
	}
}

func TestDeLinea_NoTocaTextoNiComentariosNiDeclaraciones(t *testing.T) {
	for _, l := range []string{
		`    print("a + b == 3")`,
		`    # total <= limite`,
		`// if a == b`,
		`import os`,
		`from cobros import tienda`,
		`package crm`,
		`    nombre = 'Pérez, "Anita"'`,
		`func (t *Tienda) Crear() {`,
		``,
	} {
		if m, ok := DeLinea("a.go", 1, l); ok {
			t.Errorf("%q no se muta: %+v", l, m)
		}
	}
	m, ok := DeLinea("a.py", 1, `    return "IVA: " + str(neto * 19)`)
	if !ok || m.Despues != `    return "IVA: " - str(neto * 19)` {
		t.Fatalf("fuera de las comillas sí: %+v", m)
	}
}

func TestDeLinea_NoConfundeFlechasNiGenericos(t *testing.T) {
	for _, l := range []string{"\tch <- v", "\tf := func() -> int", "const x = (a) => a", "var l List<String>", "\ti++", "\tn -= 1 if x else 0"} {
		m, ok := DeLinea("a.go", 1, l)
		if ok && m.Operador != "numero" {
			t.Errorf("%q: una flecha, un genérico o ++/-= no es una comparación ni una suma: %+v", l, m)
		}
	}
}

// contrato: mutantes#83cfeb9d
func TestElegir_ReparteParejoYEsDeterminista(t *testing.T) {
	var todos []Mutante
	for i := 1; i <= 10; i++ {
		todos = append(todos, Mutante{Archivo: "a.py", Linea: i})
	}
	got := Elegir(todos, 4)
	lineas := []int{}
	for _, m := range got {
		lineas = append(lineas, m.Linea)
	}
	if len(got) != 4 || lineas[0] != 1 || lineas[3] != 10 {
		t.Fatalf("toma del principio al final, no solo los primeros: %v", lineas)
	}
	if len(Elegir(todos, 0)) != 10 || len(Elegir(todos[:3], 5)) != 3 {
		t.Fatal("sin tope o con menos que el tope, van todos")
	}
}

// En la medición del RFC 0031 sobrevivieron dos mutantes dentro de docstrings de varias líneas («días de 24 horas»):
// una línea suelta no sabe que está dentro de un texto. Las líneas de un texto o comentario de varias líneas no se mutan.
func TestEnBloque_TextosYComentariosDeVariasLineas(t *testing.T) {
	py := "def f(x):\n    \"\"\"Devuelve x\n    en días de 24 horas.\n    \"\"\"\n    return x > 1\n'''\nn = 4\n'''\ny = 2\n"
	got := EnBloque("a.py", py)
	for _, n := range []int{2, 3, 4, 6, 7, 8} {
		if !got[n] {
			t.Errorf("la línea %d de Python está en un texto de varias líneas", n)
		}
	}
	if got[1] || got[5] || got[9] {
		t.Errorf("el código fuera del texto sí se muta: %v", got)
	}
	js := "/* total\n * es 4 + 4\n */\nconst a = 1 + 2\nconst t = `uno\ndos ${n + 1}\n`\nconst b = 3\n"
	got = EnBloque("a.js", js)
	for _, n := range []int{1, 2, 3, 5, 6, 7} {
		if !got[n] {
			t.Errorf("la línea %d de JS está en un comentario o plantilla de varias líneas", n)
		}
	}
	if got[4] || got[8] {
		t.Errorf("el código fuera sí se muta: %v", got)
	}
}
