package comprension

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// FND-356 (2026-12-05): en YAML, « #» sin comillas abre un comentario. «El motivo «Mergear #367». ¿Qué pasa?» llegó al
// panel como «El motivo «Mergear», y cinco preguntas de los #374, #382 y #384 se vieron cortadas. preparar las aceptó.

const bancoConComentario = `relato:
  que: Algo nuevo.
puntos:
  - tipo: negocio
    principal:
      texto: La IA pide con el motivo «Mergear #367». ¿Qué pasa?
      alternativas: ["Se rechaza", "Entra", "Se pierde", "Se repite"]
`

func TestLeerBanco_UnComentarioQueCortaUnTextoSeRechaza_FND356(t *testing.T) {
	_, err := LeerBanco([]byte(bancoConComentario))
	if err == nil {
		t.Fatal("un « #» sin comillas corta el texto: el banco no se acepta")
	}
	if !strings.Contains(err.Error(), "línea 6") || !strings.Contains(err.Error(), "comillas") {
		t.Fatalf("el rechazo dice en qué línea y cómo arreglarlo: %v", err)
	}
}

func TestLeerBanco_EntreComillasElTextoLlegaEntero_FND356(t *testing.T) {
	entre := strings.Replace(bancoConComentario, "texto: La IA pide con el motivo «Mergear #367». ¿Qué pasa?",
		`texto: "La IA pide con el motivo «Mergear #367». ¿Qué pasa?"`, 1)
	b, err := LeerBanco([]byte(entre))
	if err != nil {
		t.Fatal(err)
	}
	if got := b.Puntos[0].Principal.Texto; got != "La IA pide con el motivo «Mergear #367». ¿Qué pasa?" {
		t.Fatalf("el texto llega entero: %q", got)
	}
}

func TestLeerBanco_JSONSigueValiendo(t *testing.T) {
	b, err := LeerBanco([]byte(`{"relato":{"que":"Algo #1"},"puntos":[{"tipo":"negocio","principal":{"texto":"¿El #2?"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if b.Relato.Que != "Algo #1" || b.Puntos[0].Principal.Texto != "¿El #2?" {
		t.Fatalf("el JSON se lee igual: %+v", b)
	}
}
