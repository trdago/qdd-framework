package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// Detectores de Dart (sigue de MEJ-140): un proyecto Flutter quedaba con 9 principios «sin detector para dart».
// La persona (modo goal, opción recomendada, 2026-12-08): las reglas de Dart bloquean igual que las de Go.

func escribirDart(t *testing.T, dir, ruta, contenido string) {
	t.Helper()
	p := filepath.Join(dir, ruta)
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(contenido), 0o644)
}

func reglasEn(vs []Violation) []string {
	var out []string
	for _, v := range vs {
		out = append(out, fmt.Sprintf("%s %s:%02d", v.RuleID, filepath.ToSlash(v.File), v.Line))
	}
	sort.Strings(out)
	return out
}

func TestDart_ElseFueraDeComentariosYTextos(t *testing.T) {
	dir := t.TempDir()
	escribirDart(t, dir, "lib/a.dart", `// else en un comentario no cuenta
/* tampoco
   else aquí */
String f(int x) {
  final s = 'else en un texto';
  final r = r"else crudo";
  final m = '''
else en varias líneas
''';
  if (x > 0) {
    return s;
  } else if (x < 0) {
    return r;
  } else {
    return m;
  }
}
String g(String x) => x.isEmpty ? 'a' : "b ${x} else";
`)
	vs := RunDartCheck(dir, true, true)
	got := reglasEn(vs)
	want := []string{"CLEAN-01-NO-ELSE lib/a.dart:12", "CLEAN-01-NO-ELSE lib/a.dart:14"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("solo los else del código:\n got %v\nwant %v", got, want)
	}
}

func TestDart_PruebasYMocksFueraDeProduccion(t *testing.T) {
	dir := t.TempDir()
	escribirDart(t, dir, "lib/servicio.dart", "import 'package:mockito/mockito.dart';\nclass PagoMock {}\nclass Pago {}\n")
	escribirDart(t, dir, "test/servicio_test.dart", "import 'package:flutter_test/flutter_test.dart';\nclass PagoMock {}\n")
	got := reglasEn(RunDartCheck(dir, true, true))
	want := []string{"CLEAN-02-NO-TEST-IN-PROD lib/servicio.dart:01", "CLEAN-02-NO-TEST-IN-PROD lib/servicio.dart:02"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("pruebas y Mocks solo cuentan en producción:\n got %v\nwant %v", got, want)
	}
}

func TestDart_SecretosEInyeccionSQL(t *testing.T) {
	dir := t.TempDir()
	escribirDart(t, dir, "lib/db.dart", `const apiKey = 'Xk9mQ2vLp8wZ';
const etiqueta = 'Contraseña actualizada';
Future<void> buscar(Database db, String nombre) async {
  await db.rawQuery('SELECT * FROM t WHERE n = $nombre');
  await db.rawQuery('SELECT * FROM t WHERE n = ?', [nombre]);
  await db.execute('DELETE FROM t WHERE n = ' + nombre);
}
`)
	escribirDart(t, dir, "test/db_test.dart", "const token = 'abc123def456';\n")
	got := reglasEn(RunDartCheck(dir, true, true))
	want := []string{"OWASP-A02-CRYPTOGRAPHY lib/db.dart:01", "OWASP-A03-INJECTION lib/db.dart:04", "OWASP-A03-INJECTION lib/db.dart:06"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("secretos y SQL armado con texto:\n got %v\nwant %v", got, want)
	}
}

func TestDart_PoliticasApagadasYGenerados(t *testing.T) {
	dir := t.TempDir()
	escribirDart(t, dir, "lib/a.dart", "void f(bool b) { if (b) {} else {} }\nconst token = 'abc123def456';\n")
	escribirDart(t, dir, "lib/a.g.dart", "void g(bool b) { if (b) {} else {} }\n")
	if got := reglasEn(RunDartCheck(dir, false, false)); len(got) != 0 {
		t.Fatalf("con clean_code y owasp apagados no revisa: %v", got)
	}
	got := reglasEn(RunDartCheck(dir, true, false))
	if len(got) != 1 || !strings.HasPrefix(got[0], "CLEAN-01-NO-ELSE lib/a.dart") {
		t.Fatalf("lo generado (.g.dart) no se revisa, y sin owasp no hay secretos: %v", got)
	}
}

func TestDart_LosPrincipiosDeclaranQueLeenDart(t *testing.T) {
	for _, p := range []string{"P-READABLE-FLOW", "P-NO-TEST-CODE-IN-PROD", "P-NO-PLAIN-SECRETS", "P-NO-INJECTION"} {
		if !strings.Contains(strings.Join(detectores[p].stacks, ","), "dart") {
			t.Errorf("%s lee Dart: %v", p, detectores[p].stacks)
		}
	}
}

// CERT-021 en Dart: una llamada de red sin plazo deja la pantalla esperando para siempre si el servidor no responde.
func TestDart_LlamadasDeRedSinPlazo(t *testing.T) {
	dir := t.TempDir()
	escribirDart(t, dir, "lib/api.dart", `import 'package:http/http.dart' as http;
Future<void> cargar(Uri uri) async {
  final a = await http.get(uri);
  final b = await http
      .post(uri, body: '{}')
      .timeout(const Duration(seconds: 10));
  // http.get(uri) en un comentario no cuenta
  final c = 'http.get(uri) en un texto tampoco';
  final d = await http.get(uri, headers: {'a': f(1)}).timeout(plazo);
}
`)
	escribirDart(t, dir, "lib/cliente.dart", `final dio = Dio();
final conPlazo = Dio(BaseOptions(connectTimeout: const Duration(seconds: 5)));
final io = HttpClient();
`)
	escribirDart(t, dir, "lib/configurado.dart", `final dio = Dio();
void configurar() { dio.options.connectTimeout = const Duration(seconds: 5); }
final io = HttpClient()..connectionTimeout = const Duration(seconds: 5);
`)
	escribirDart(t, dir, "test/api_test.dart", "final r = http.get(uri);\nfinal dio = Dio();\n")
	got := reglasEn(RunDartChaosCheck(dir))
	want := []string{"CERT-021-CHAOS-TOLERANCE lib/api.dart:03", "CERT-021-CHAOS-TOLERANCE lib/cliente.dart:01", "CERT-021-CHAOS-TOLERANCE lib/cliente.dart:03"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("llamadas de red sin plazo:\n got %v\nwant %v", got, want)
	}
	if !strings.Contains(strings.Join(detectores["P-BOUNDED-CALLS"].stacks, ","), "dart") {
		t.Errorf("P-BOUNDED-CALLS lee Dart: %v", detectores["P-BOUNDED-CALLS"].stacks)
	}
}

// CERT-031 en Dart: el mismo límite de McCabe que Go (10), contando if, for, while, case, && y || de cada función o método.
func TestDart_ComplejidadPorFuncion(t *testing.T) {
	dir := t.TempDir()
	once := strings.Repeat("  if (a) return 1;\n", 10)
	escribirDart(t, dir, "lib/reglas.dart", "int compleja(bool a) {\n"+once+"  return 0;\n}\n"+
		`class Widget {
  Future<int> metodo(bool a, bool b) async {
    if (a && b) return 1;
    for (final x in [1]) { if (x > 0 || a) return x; }
    // if if if if if if if if if if (comentario)
    final s = 'if if if if if if if if if if';
    return 0;
  }
  int conClausuras(List<int> xs) {
    xs.forEach((x) { if (x > 1) print(x); });
    return switch (xs.length) { 0 => 0, _ => 1 };
  }
}
`)
	escribirDart(t, dir, "test/reglas_test.dart", "void prueba(bool a) {\n"+once+"}\n")
	got := reglasEn(RunDartComplexityCheck(dir))
	want := []string{"CERT-031-CYCLOMATIC-LIMIT lib/reglas.dart:01"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("complejidad por función:\n got %v\nwant %v", got, want)
	}
	if v := RunDartComplexityCheck(dir); len(v) != 1 || !strings.Contains(v[0].Description, "compleja") || !strings.Contains(v[0].Description, "11 > 10") {
		t.Fatalf("dice la función y su complejidad: %+v", v)
	}
	if !strings.Contains(strings.Join(detectores["P-SMALL-FUNCTIONS"].stacks, ","), "dart") {
		t.Errorf("P-SMALL-FUNCTIONS lee Dart: %v", detectores["P-SMALL-FUNCTIONS"].stacks)
	}
}
