package comprension

import (
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'

var ahora = time.Date(2026, 11, 29, 23, 10, 0, 0, time.UTC)

func preparar(t *testing.T, raiz string, b Banco, n Novedad) (string, error) {
	t.Helper()
	return Preparar(raiz, "proyecto-a", b, n, rand.New(rand.NewSource(1)), ahora)
}

// contrato: comprension#1f6bb867
func TestPreparar_GuardaElBancoBarajadoEnLaCarpetaCentral(t *testing.T) {
	raiz := t.TempDir()
	ruta, err := preparar(t, raiz, bancoDePrueba(), novedadDePrueba())
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(raiz, "comprension", "proyecto-a", "7.json"); ruta != want {
		t.Fatalf("ruta = %s, se esperaba %s", ruta, want)
	}

	registros, err := Listar(raiz, "proyecto-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(registros) != 1 || registros[0].Banco.PR != 7 || !registros[0].Preparado.Equal(ahora) {
		t.Fatalf("registros = %+v", registros)
	}
	if registros[0].Banco.Puntos[0].Principal.Alternativas[registros[0].Banco.Puntos[0].Principal.Correcta] != "Se reintenta solo" {
		t.Fatal("el registro perdió cuál es la correcta")
	}
}

// FND-353: Barajar armaba el banco nuevo solo con el PR y los puntos, así que el registro guardaba el relato vacío y el
// panel mostraba los títulos sin texto (#374 a #384).
// contrato: comprension#45b60480
func TestPreparar_GuardaElRelatoQueSeLeeAntesDeLasPreguntas(t *testing.T) {
	raiz := t.TempDir()
	if _, err := preparar(t, raiz, bancoDePrueba(), novedadDePrueba()); err != nil {
		t.Fatal(err)
	}
	r, err := Cargar(raiz, "proyecto-a", 7)
	if err != nil {
		t.Fatal(err)
	}
	if r.Banco.Relato != relatoDePrueba() {
		t.Fatalf("el registro guardó el relato %+v, se esperaba %+v", r.Banco.Relato, relatoDePrueba())
	}
	if v := r.Vista(); v.Relato.Que == "" || v.Relato.C4.Diagrama == "" {
		t.Fatalf("la vista del panel no trae el relato: %+v", v.Relato)
	}
}

// contrato: comprension#ccd6e80b
func TestPreparar_UnPRSinNadaNuevoNoGuardaPreguntas(t *testing.T) {
	raiz := t.TempDir()
	n := novedadDePrueba()
	n.Fichas = nil
	_, err := preparar(t, raiz, bancoDePrueba(), n)
	if !errors.Is(err, ErrNadaNuevo) {
		t.Fatalf("err = %v, se esperaba ErrNadaNuevo", err)
	}
	if _, err := os.Stat(filepath.Join(raiz, "comprension")); !os.IsNotExist(err) {
		t.Fatalf("guardó algo para un PR sin nada nuevo: %v", err)
	}
}

func TestPreparar_UnBancoMalHechoSeRechazaSinGuardar(t *testing.T) {
	raiz := t.TempDir()
	b := bancoDePrueba()
	b.Puntos = b.Puntos[:1]
	_, err := preparar(t, raiz, b, novedadDePrueba())
	var rechazo *Rechazo
	if !errors.As(err, &rechazo) || len(rechazo.Motivos) == 0 {
		t.Fatalf("err = %v, se esperaba un Rechazo con motivos", err)
	}
	if !strings.Contains(err.Error(), "de 3 a 5") {
		t.Fatalf("el error no dice el motivo: %v", err)
	}
	if _, err := os.Stat(filepath.Join(raiz, "comprension")); !os.IsNotExist(err) {
		t.Fatalf("guardó un banco rechazado: %v", err)
	}
}

func TestPreparar_SinNumeroDePRNoGuarda(t *testing.T) {
	b := bancoDePrueba()
	b.PR = 0
	_, err := preparar(t, t.TempDir(), b, novedadDePrueba())
	if err == nil || !strings.Contains(err.Error(), "PR") {
		t.Fatalf("err = %v", err)
	}
}

// contrato: comprension#1f6bb867
func TestResumen_NoMuestraPreguntasNiAlternativas(t *testing.T) {
	raiz := t.TempDir()
	if _, err := preparar(t, raiz, bancoDePrueba(), novedadDePrueba()); err != nil {
		t.Fatal(err)
	}
	registros, err := Listar(raiz, "proyecto-a")
	if err != nil {
		t.Fatal(err)
	}
	resumen := Resumen(registros[0])
	if !strings.Contains(resumen, "#7") || !strings.Contains(resumen, "3 puntos (1 de negocio, 2 técnicos)") || !strings.Contains(resumen, "sin responder") {
		t.Fatalf("resumen = %q", resumen)
	}
	for _, secreto := range []string{"falla la red", "Se reintenta solo", "Avisa a la persona", "invariante"} {
		if strings.Contains(resumen, secreto) {
			t.Fatalf("el resumen muestra %q: %q", secreto, resumen)
		}
	}
}

func TestListar_SinCarpetaNoHayRegistros(t *testing.T) {
	registros, err := Listar(t.TempDir(), "proyecto-a")
	if err != nil || len(registros) != 0 {
		t.Fatalf("registros = %v, err = %v", registros, err)
	}
}

func TestClaveProyecto_DistingueCarpetasConElMismoNombre(t *testing.T) {
	a, b := ClaveProyecto("/x/proyecto-a"), ClaveProyecto("/y/proyecto-a")
	if a == b || !strings.HasPrefix(a, "proyecto-a-") {
		t.Fatalf("claves = %q, %q", a, b)
	}
}
