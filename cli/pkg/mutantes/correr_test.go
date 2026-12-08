package mutantes

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// RFC 0031, fase 1: las líneas que cambiaron salen de git; cada mutante se pone, se corren las pruebas y el archivo
// vuelve a quedar como estaba, pase lo que pase.

func repoConPrecio(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil || runtime.GOOS == "windows" {
		t.Skip("necesita git y sh")
	}
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		correrGit(t, root, args...)
	}
	escribir(t, root, "precio.py", "def caro(p):\n    return p > 100\n")
	correrGit(t, root, "add", "-A")
	correrGit(t, root, "commit", "-qm", "base")
	return root
}

func correrGit(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func escribir(t *testing.T, root, rel, contenido string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755)
	if err := os.WriteFile(filepath.Join(root, rel), []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDelCambio_SoloLineasCambiadasDeCodigoSinPruebas(t *testing.T) {
	root := repoConPrecio(t)
	escribir(t, root, "precio.py", "def caro(p):\n    return p > 100\n\ndef barato(p):\n    return p < 10 and p != 0\n")
	escribir(t, root, "nuevo.py", "LIMITE = 5\n")
	escribir(t, root, "tests/test_precio.py", "assert caro(200) == True\n")
	escribir(t, root, "notas.md", "a + b == c\n")
	ms, err := DelCambio(root, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range ms {
		got = append(got, filepath.ToSlash(m.Archivo)+":"+m.Despues)
	}
	if strings.Join(got, "|") != "nuevo.py:LIMITE = 6|precio.py:    return p < 10 and p == 0" {
		t.Fatalf("las líneas nuevas de código, en orden, sin pruebas ni documentos: %q", got)
	}
}

// contrato: mutantes#4eb99a96
func TestCorrer_AtrapaElQueLasPruebasVenYDejaElArchivoIgual(t *testing.T) {
	root := repoConPrecio(t)
	escribir(t, root, "precio.py", "def caro(p):\n    return p > 100\n\nIVA = 19\n")
	ms, _ := DelCambio(root, "HEAD~0", nil)
	ms = append(ms, Mutante{Archivo: "precio.py", Linea: 2, Antes: "    return p > 100", Despues: "    return p >= 100", Operador: "comparacion"})
	antes, _ := os.ReadFile(filepath.Join(root, "precio.py"))
	inf, err := Correr(context.Background(), root, ms, func(string) string { return `grep -q "p > 100" precio.py` }, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	estados := map[string]string{}
	for _, r := range inf.Resultados {
		estados[r.Despues] = r.Estado
	}
	if estados["IVA = 20"] != Sobrevivio || estados["    return p >= 100"] != Atrapado {
		t.Fatalf("el que la prueba no mira sobrevive y el que mira se atrapa: %+v", inf.Resultados)
	}
	if inf.Atrapados != 1 || inf.Sobrevivieron != 1 {
		t.Fatalf("cuenta atrapados y sobrevivientes: %+v", inf)
	}
	despues, _ := os.ReadFile(filepath.Join(root, "precio.py"))
	if string(despues) != string(antes) {
		t.Fatalf("el archivo vuelve a quedar como estaba:\n%s", despues)
	}
}

// contrato: mutantes#99d40abd
func TestCorrer_SiLasPruebasYaFallanNoMutaNada(t *testing.T) {
	root := repoConPrecio(t)
	ms := []Mutante{{Archivo: "precio.py", Linea: 2, Antes: "    return p > 100", Despues: "    return p >= 100"}}
	_, err := Correr(context.Background(), root, ms, func(string) string { return "exit 3" }, 10*time.Second)
	if err == nil || !strings.Contains(err.Error(), "ya fallan") {
		t.Fatalf("con las pruebas rojas no hay nada que medir: %v", err)
	}
}

func TestCorrer_SinComandoParaUnArchivoLoDiceYSigue(t *testing.T) {
	root := repoConPrecio(t)
	ms := []Mutante{{Archivo: "precio.py", Linea: 2, Antes: "    return p > 100", Despues: "    return p >= 100"}}
	inf, err := Correr(context.Background(), root, ms, func(string) string { return "" }, 10*time.Second)
	if err != nil || len(inf.Resultados) != 1 || inf.Resultados[0].Estado != SinPruebas {
		t.Fatalf("un archivo sin comando de pruebas queda «sin pruebas», no atrapado: %+v %v", inf, err)
	}
}

// contrato: mutantes#4eb99a96
func TestCorrer_UnaPruebaQueSeColgoCuentaComoAtrapadaPorTiempo(t *testing.T) {
	root := repoConPrecio(t)
	ms := []Mutante{{Archivo: "precio.py", Linea: 2, Antes: "    return p > 100", Despues: "    return p >= 100"}}
	cmd := `grep -q "p > 100" precio.py || sleep 30`
	antes, _ := os.ReadFile(filepath.Join(root, "precio.py"))
	inicio := time.Now()
	inf, err := Correr(context.Background(), root, ms, func(string) string { return cmd }, 500*time.Millisecond)
	if err != nil || inf.Resultados[0].Estado != Tiempo || time.Since(inicio) > 10*time.Second {
		t.Fatalf("una prueba colgada por el mutante se corta y cuenta como atrapada por tiempo: %+v %v", inf, err)
	}
	if despues, _ := os.ReadFile(filepath.Join(root, "precio.py")); string(despues) != string(antes) {
		t.Fatalf("también al cortar por tiempo el archivo vuelve a quedar como estaba:\n%s", despues)
	}
}
