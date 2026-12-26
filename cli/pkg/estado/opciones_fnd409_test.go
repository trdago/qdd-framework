package estado

import (
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'

// FND-409 (qdd-movile, 2026-12-25): una sesión dejó «¿Cómo sigo con Abby? short recortado (recomendado) / bajar las
// 7,5 h / dejarla fuera» y «¿Cómo bajamos los 2 audios? (1)… (2)… (3)…» como ⏳. Las opciones iban solo en el texto: el
// teléfono mostró «Todavía no» y «Ya no va», y la persona tuvo que contestar por el chat.

func preguntaConOpciones(bloqueo string, opciones ...string) Cambio {
	return Cambio{Frente: "audio", Nombre: "Audio", Etapa: "Pruebas", Estado: "espera", DeQuien: "persona", Pide: PideDecidir,
		Bloqueo: bloqueo, ParaQue: "Terminar el audio del video", Espero: "Que elijas cómo seguir", Opciones: opciones}
}

func TestFaltaOpciones_UnaPreguntaQueEnumeraOpcionesLasPideAparte_FND409(t *testing.T) {
	for _, bloqueo := range []string{
		"¿Cómo bajamos los 2 audios? (1) con yt-dlp (2) a mano (3) sin ellos",
		"¿Cómo bajamos los 2 audios?\n1) con yt-dlp\n2) a mano",
		"¿Qué versión dejo? (a) la corta (b) la larga",
		"¿Cómo sigo? short recortado (recomendado) / bajar las 7,5 h / dejarla fuera",
	} {
		falta := FaltaAlEscribir(preguntaConOpciones(bloqueo))
		if !strings.Contains(falta, "opciones") {
			t.Errorf("%q se aceptó sin opciones aparte: %q", bloqueo, falta)
		}
	}
	for _, bien := range []Cambio{
		preguntaConOpciones("¿Cómo bajamos los 2 audios?", "Con yt-dlp", "A mano", "Sin ellos"),
		preguntaConOpciones("¿Qué nombre le pongo a la carpeta del proyecto?"),
		preguntaConOpciones("¿Subo el paso 2 del instalador?"),
	} {
		if falta := FaltaAlEscribir(bien); falta != "" {
			t.Errorf("%q: %s", bien.Bloqueo, falta)
		}
	}
}

func TestFaltaOpciones_OpcionesVanConPideDecidirYEntreDosYSeis_FND409(t *testing.T) {
	malas := map[string]Cambio{
		"una sola":    preguntaConOpciones("¿Cómo sigo?", "Así"),
		"repetidas":   preguntaConOpciones("¿Cómo sigo?", "Así", "así"),
		"vacía":       preguntaConOpciones("¿Cómo sigo?", "Así", " "),
		"siete":       preguntaConOpciones("¿Cómo sigo?", "a", "b", "c", "d", "e", "f", "g"),
		"muy larga":   preguntaConOpciones("¿Cómo sigo?", "Así", strings.Repeat("x", MaxOpcion+1)),
		"sin decidir": func() Cambio { c := preguntaConOpciones("¿Funciona?", "Sí", "No"); c.Pide = PideVerificar; return c }(),
		"sin pregunta": func() Cambio {
			c := preguntaConOpciones("Espera el CI", "Sí", "No")
			c.ParaQue, c.Espero = "", ""
			return c
		}(),
	}
	for nombre, c := range malas {
		if falta := FaltaAlEscribir(c); falta == "" {
			t.Errorf("%s: se aceptó %q", nombre, c.Opciones)
		}
	}
}

func TestSet_GuardaLasOpcionesSoloMientrasEspera_FND409(t *testing.T) {
	root := t.TempDir()
	if err := Init(root, []string{"Código", "Pruebas"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := Set(root, preguntaConOpciones("¿Cómo bajamos los 2 audios?", " Con yt-dlp ", "A mano"), time.Now()); err != nil {
		t.Fatal(err)
	}
	e, _ := Load(root)
	if got := strings.Join(e.Frentes[0].Celdas["Pruebas"].Opciones, "|"); got != "Con yt-dlp|A mano" {
		t.Fatalf("opciones = %q", got)
	}
	if err := Set(root, Cambio{Frente: "audio", Etapa: "Pruebas", Estado: "ok", Evidencia: "bajados con yt-dlp", Opciones: []string{"A", "B"}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	e, _ = Load(root)
	if got := e.Frentes[0].Celdas["Pruebas"].Opciones; len(got) != 0 {
		t.Fatalf("un ✅ conservó opciones = %q", got)
	}
}

func TestListaDeOpciones_SeparaPorBarra_FND409(t *testing.T) {
	if got := strings.Join(ListaDeOpciones(" Con yt-dlp | A mano |  | Sin ellos "), "·"); got != "Con yt-dlp·A mano·Sin ellos" {
		t.Fatalf("got %q", got)
	}
	if got := ListaDeOpciones("  "); got != nil {
		t.Fatalf("vacía: %q", got)
	}
}
