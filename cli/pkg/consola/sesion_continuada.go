package consola

import (
	"bytes"
	"cmp"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

// Rule: Prohibido usar 'else'
// FND-408 (qdd-movile, 2026-12-25): en una terminal, la conversación de Claude Code siguió en otra sesión (al fondo), y
// el proceso quedó vivo sin chat. El mod guarda su id al empezar, así que siguió latiendo con el viejo: contaba como
// sesión abierta, tomó un mensaje del teléfono y falló con $.prompt.submit. Claude Code lo deja escrito: la última línea
// de su transcript (<CLAUDE_CONFIG_DIR o ~/.claude>/projects/<carpeta>/<sesión>.jsonl) es
// {"type":"continued-in","continuedInSessionId":…}. Una sesión así no late (se quita en el acto) ni toma instrucciones:
// las toma la continuación, o la próxima consola con chat. Un turno de la persona o de la IA después de esa línea
// la vuelve a abrir. Solo un id de sesión de Claude Code (UUID) busca su transcript.

// colaContinuada es cuánto del final del transcript se lee: la línea va al final, detrás de metadatos cortos.
const colaContinuada = 64 << 10

var idDeSesion = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// lineaTranscript es lo que se lee de cada línea del transcript: su tipo y, en «continued-in», dónde siguió.
type lineaTranscript struct {
	Type                 string `json:"type"`
	ContinuedInSessionID string `json:"continuedInSessionId"`
}

// ContinuadaEn es la sesión donde siguió la conversación de esta, o "" si no siguió en otra (o no se sabe).
func ContinuadaEn(sesion string) string {
	if !idDeSesion.MatchString(sesion) {
		return ""
	}
	rutas, err := filepath.Glob(filepath.Join(claudeDir(), "projects", "*", sesion+".jsonl"))
	if err != nil || len(rutas) == 0 {
		return ""
	}
	return continuacionEnArchivo(rutas[0])
}

func continuacionEnArchivo(ruta string) string {
	cola := finDelArchivo(ruta, colaContinuada)
	siguio := ""
	for _, l := range bytes.Split(cola, []byte("\n")) {
		var linea lineaTranscript
		if len(bytes.TrimSpace(l)) == 0 || json.Unmarshal(l, &linea) != nil {
			continue
		}
		if linea.Type == "continued-in" {
			siguio = cmp.Or(linea.ContinuedInSessionID, "otra sesión")
		}
		if linea.Type == "user" || linea.Type == "assistant" {
			siguio = ""
		}
	}
	return siguio
}

// finDelArchivo son los últimos n bytes de ruta (vacío si no se lee). La primera línea puede venir cortada: no se
// entiende como JSON y se salta.
func finDelArchivo(ruta string, n int64) []byte {
	f, err := os.Open(ruta)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil
	}
	desde := max(info.Size()-n, 0)
	if _, err := f.Seek(desde, io.SeekStart); err != nil {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(f, n))
	if err != nil {
		return nil
	}
	return b
}
