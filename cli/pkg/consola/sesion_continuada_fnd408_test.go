package consola

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// FND-408 (qdd-movile, 2026-12-25): la conversación de una consola siguió en otra sesión (su transcript termina en
// «continued-in»), pero el proceso quedó vivo sin chat y siguió latiendo con el id viejo: tomó «si dale» del teléfono y
// falló con $.prompt.submit. Una sesión continuada no late ni toma instrucciones; la continuación sí.

const (
	sesionContinuada = "1111aaaa-0000-4000-8000-000000000001"
	sesionQueSigue   = "2222bbbb-0000-4000-8000-000000000002"
)

func transcriptDePrueba(t *testing.T, sesion string, lineas ...string) {
	t.Helper()
	dir := filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "projects", "-home-alguien-proyecto-a")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, sesion+".jsonl"), []byte(strings.Join(lineas, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func conClaudeDePrueba(t *testing.T) {
	t.Helper()
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
}

const (
	lineaUsuario    = `{"type":"user","sessionId":"` + sesionContinuada + `","message":{"role":"user","content":"hola"}}`
	lineaCosto      = `{"type":"cost-state","sessionId":"` + sesionContinuada + `"}`
	lineaContinuada = `{"type":"continued-in","timestamp":"2026-12-23T04:30:19.768Z","sessionId":"` + sesionContinuada + `","continuedInSessionId":"` + sesionQueSigue + `"}`
)

// contrato: estado#fab350d4 (type y continuedInSessionId de la línea)
func TestContinuadaEn_ElTranscriptQueTerminaEnContinuedInDiceDondeSiguio_FND408(t *testing.T) {
	conClaudeDePrueba(t)
	transcriptDePrueba(t, sesionContinuada, lineaUsuario, lineaCosto, lineaContinuada)
	if got := ContinuadaEn(sesionContinuada); got != sesionQueSigue {
		t.Fatalf("continuada en %q", got)
	}
	transcriptDePrueba(t, sesionQueSigue, lineaUsuario)
	if got := ContinuadaEn(sesionQueSigue); got != "" {
		t.Fatalf("la continuación sigue siendo ella: %q", got)
	}
	if got := ContinuadaEn("3333cccc-0000-4000-8000-000000000003"); got != "" {
		t.Fatalf("sin transcript no se sabe, y no se corta: %q", got)
	}
}

// contrato: estado#49c63a60 (la sesión es el nombre del archivo y vale la última señal)
// El transcript real de videomaia no termina en continued-in: después vienen last-prompt, data-flow-records,
// api-request-route y cost-state, ninguna del chat. Esas líneas no devuelven la conversación al archivo.
// contrato: estado#49c63a60
func TestContinuadaEn_LasLineasQueNoSonDelChatDespuesDeContinuedInNoLaDevuelven_FND408(t *testing.T) {
	conClaudeDePrueba(t)
	transcriptDePrueba(t, sesionContinuada, lineaUsuario, lineaContinuada,
		`{"type":"last-prompt","sessionId":"`+sesionContinuada+`","lastPrompt":"si dale"}`,
		`{"type":"data-flow-records","sessionId":"`+sesionContinuada+`","records":[]}`,
		`{"type":"api-request-route","sessionId":"`+sesionContinuada+`","route":"x"}`,
		lineaCosto)
	if got := ContinuadaEn(sesionContinuada); got != sesionQueSigue {
		t.Fatalf("las líneas de después ocultaron la continuación: %q", got)
	}
}

func TestContinuadaEn_SiLaConversacionVolvioAlArchivoNoEstaContinuada_FND408(t *testing.T) {
	conClaudeDePrueba(t)
	transcriptDePrueba(t, sesionContinuada, lineaUsuario, lineaContinuada, lineaCosto, lineaUsuario)
	if got := ContinuadaEn(sesionContinuada); got != "" {
		t.Fatalf("con un turno después, la sesión volvió: %q", got)
	}
}

func TestContinuadaEn_UnIdQueNoEsDeSesionNoBuscaArchivos_FND408(t *testing.T) {
	conClaudeDePrueba(t)
	transcriptDePrueba(t, "x", lineaContinuada)
	for _, raro := range []string{"", "*", "../x", "x"} {
		if got := ContinuadaEn(raro); got != "" {
			t.Errorf("%q: %q", raro, got)
		}
	}
}

func TestTelefono_UnaSesionContinuadaNoTomaInstruccionesYDejaDeContar_FND408(t *testing.T) {
	conClaudeDePrueba(t)
	root := proyectoConCola(t)
	transcriptDePrueba(t, sesionContinuada, lineaUsuario)
	if err := LatirSesion(root, sesionContinuada, enTelefono); err != nil || !SesionLate(root, sesionContinuada, enTelefono) {
		t.Fatalf("antes de continuar late: %v", err)
	}
	transcriptDePrueba(t, sesionContinuada, lineaUsuario, lineaContinuada)
	if err := LatirSesion(root, sesionContinuada, enTelefono.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if SesionLate(root, sesionContinuada, enTelefono.Add(time.Second)) {
		t.Fatal("continuada deja de contar como sesión abierta en el acto")
	}
	if _, err := RegistrarEjecucion(root, instruccion("s1", "si dale"), enTelefono); err != nil {
		t.Fatal(err)
	}
	if tomadas, err := TomarParaEntregar(root, sesionContinuada, enTelefono.Add(2*time.Second)); err != nil || len(tomadas) != 0 {
		t.Fatalf("la sesión continuada no toma nada: %+v %v", tomadas, err)
	}
	transcriptDePrueba(t, sesionQueSigue, lineaUsuario)
	tomadas, err := TomarParaEntregar(root, sesionQueSigue, enTelefono.Add(3*time.Second))
	if err != nil || len(tomadas) != 1 || tomadas[0].Solicitud != "s1" {
		t.Fatalf("la continuación la toma: %+v %v", tomadas, err)
	}
}
