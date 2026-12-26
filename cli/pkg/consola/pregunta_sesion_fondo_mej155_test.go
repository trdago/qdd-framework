package consola

import (
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// Rule: Prohibido usar 'else'
// MEJ-155 (qdd-movile, 2026-12-25): una sesión de fondo de Claude Code llamó AskUserQuestion y esperó más de 3,5 h sin
// que la pregunta llegara al teléfono ni a «Para ti», con el modo goal «trabajando». La copia ⏳ de la misma pregunta
// llegó solo con «Todavía no» y «Ya no va», y un mensaje del teléfono para esa sesión lo tomó un proceso sin chat y
// quedó en falla. El mod registra la pregunta como «responder en el PC» y le da latido; qdd fija aquí lo suyo.

const preguntaDeFondo = `{"questions":[{"question":"¿Bajo los modelos ahora?","header":"Modelos","multiSelect":false,` +
	`"options":[{"label":"Sí, bajarlos","description":"4 GB"},{"label":"Después","description":"Sigo sin ellos"}]}]}`

func registrarDeFondo(t *testing.T, root string, now time.Time) Pregunta {
	t.Helper()
	p, err := RegistrarPregunta(root, NuevaPregunta{Sesion: "fondo", Herramienta: herramientaPreguntar, ResponderEn: ResponderEnPC, Entrada: []byte(preguntaDeFondo)}, now)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestGoal_LaPreguntaDeUnaSesionDeFondoConLatidoLoDejaEnPausa_MEJ155(t *testing.T) {
	root := conGoal(t)
	p := registrarDeFondo(t, root, enCola)
	// Sin latido vence al minuto («ya no la espera»): por eso el mod late mientras la terminal la tiene abierta.
	muda := registrarDeFondo(t, root, enCola)
	for _, d := range []time.Duration{50 * time.Second, 100 * time.Second, 150 * time.Second} {
		if _, err := LatirPregunta(root, p.ID, enCola.Add(d)); err != nil {
			t.Fatal(err)
		}
		if err := LatirSesion(root, "s1", enCola.Add(d)); err != nil {
			t.Fatal(err)
		}
	}
	ahora := enCola.Add(170 * time.Second)
	if q, _ := PreguntaDe(root, p.ID, ahora); q.Estado != PreguntaPendiente {
		t.Fatalf("con latido sigue pendiente a los 3 min: %+v", q)
	}
	if q, _ := PreguntaDe(root, muda.ID, ahora); q.Estado != PreguntaVencida {
		t.Fatalf("sin latido vence: %+v", q)
	}
	r := cicloGoal(t, root, silencio(0), ahora)
	if len(r.Elegidas) != 0 {
		t.Fatalf("el modo goal no la responde: %+v", r.Elegidas)
	}
	if g := VistaGoal(root, ahora); g.Estado != GoalPausado || g.Motivo != MotivoEsperaPersona {
		t.Fatalf("el modo goal queda en pausa esperando a la persona, no trabajando: %+v", g)
	}
}

func etiquetasDe(o []OpcionPregunta) string {
	var out []string
	for _, x := range o {
		out = append(out, x.Etiqueta)
	}
	return strings.Join(out, " | ")
}

func TestEspera_ElEspejoDeUnaPreguntaAbiertaLlevaSusOpciones_MEJ155(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaQuePide(t, root, "¿Bajo los modelos ahora? Pesan 4 GB y el disco está justo.", estado.PideDecidir)
	sola := etiquetasDe(esperaDe(t, root, enCola).Preguntas[0].Opciones)
	if sola != "Sí | No | Todavía no | Ya no va" {
		t.Fatalf("sin la pregunta abierta, el ⏳ que pide decidir trae lo de siempre: %s", sola)
	}
	p := registrarDeFondo(t, root, enCola)
	e := esperaDe(t, root, enCola)
	quiero := "Sí, bajarlos | Después | Todavía no | Ya no va"
	if got := etiquetasDe(e.Preguntas[0].Opciones); got != quiero || !e.Preguntas[0].Otra {
		t.Fatalf("el ⏳ espejo lleva las opciones de la pregunta al teléfono: %s", got)
	}
	panel := EsperasDelPanel(root, enCola)
	if len(panel) != 1 || etiquetasDe(panel[0].Opciones) != quiero {
		t.Fatalf("«Para ti» muestra las mismas: %+v", panel)
	}
	si := e.Preguntas[0].Opciones[0].Valor
	r, err := ResponderPregunta(root, e.ID, `{"q1":{"opciones":["`+si+`"]}}`, "Pixel", enCola)
	if err != nil {
		t.Fatal(err)
	}
	est, _ := estado.Load(root)
	c := est.Frentes[0].Celdas["PR"]
	if c.DeQuien != deQuienVerifica || !strings.Contains(c.Bloqueo, "«Sí, bajarlos»") || !strings.Contains(r.Aplicado, "Sí, bajarlos") {
		t.Fatalf("la opción elegida pasa a la IA en el ⏳: %+v / %q", c, r.Aplicado)
	}
	if q, _ := PreguntaDe(root, p.ID, enCola); q.Estado != PreguntaPendiente {
		t.Fatalf("la pregunta de la terminal no se toca: solo la terminal la cierra: %+v", q)
	}
}

func TestEspera_UnaPreguntaDistintaNoCambiaLasOpcionesDelEspera_MEJ155(t *testing.T) {
	root := proyectoConTareas(t)
	conEsperaQuePide(t, root, "¿Publico la versión?", estado.PideDecidir)
	registrarDeFondo(t, root, enCola)
	if got := etiquetasDe(esperaDe(t, root, enCola).Preguntas[0].Opciones); got != "Sí | No | Todavía no | Ya no va" {
		t.Fatalf("solo el ⏳ con la misma pregunta es su espejo: %s", got)
	}
}

func TestTelefono_UnaSesionSinChatDevuelveLaInstruccionYVuelveAEsperar_MEJ155(t *testing.T) {
	root := proyectoConCola(t)
	if _, err := RegistrarEjecucion(root, instruccion("s1", "sigue con los modelos"), enTelefono); err != nil {
		t.Fatal(err)
	}
	if tomadas, err := TomarParaEntregar(root, "sin-chat", enTelefono.Add(time.Second)); err != nil || len(tomadas) != 1 {
		t.Fatalf("la toma: %+v %v", tomadas, err)
	}
	if err := DevolverEntrega(root, "s1", "otra", "x", enTelefono.Add(2*time.Second)); err == nil {
		t.Fatal("solo la sesión que la tomó la devuelve")
	}
	motivo := "la sesión que la tomó es de fondo (sin chat); espera a una consola abierta"
	if err := DevolverEntrega(root, "s1", "sin-chat", motivo, enTelefono.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	e, _ := EjecucionDe(root, "s1", enTelefono.Add(2*time.Second))
	if e.Estado != EstadoPendiente || e.Sesion != "" || e.Inicio != nil || e.Motivo != motivo {
		t.Fatalf("vuelve a esperar, nunca en falla, y el teléfono ve por qué: %+v", e)
	}
	// El teléfono decide qué dice por el estado de la acción y muestra su aviso (qdd-movile, 2026-12-25): armada, con el
	// motivo en el aviso; «pendiente» diría «el PC aún no lo tiene», que es falso.
	acciones := accionesDelTelefono(root, enTelefono.Add(2*time.Second))
	if len(acciones) != 1 || acciones[0].Estado != EstadoArmado || acciones[0].Aviso != motivo {
		t.Fatalf("en el panel queda armada con el motivo en el aviso: %+v", acciones)
	}
	vencida, _ := EjecucionDe(root, "s1", enTelefono.Add(VidaInstruccion+time.Minute))
	if vencida.Estado != EstadoVencida || !strings.Contains(vencida.Motivo, motivo) {
		t.Fatalf("sin una consola con chat vence a los 30 min y dice por qué: %+v", vencida)
	}
	if otra, _ := TomarParaEntregar(root, "sin-chat", enTelefono.Add(3*time.Second)); len(otra) != 0 {
		t.Fatalf("la sesión sin chat no la vuelve a tomar (sin ir y volver): %+v", otra)
	}
	tomadas, err := TomarParaEntregar(root, "con-chat", enTelefono.Add(3*time.Second))
	if err != nil || len(tomadas) != 1 || tomadas[0].Motivo != "" {
		t.Fatalf("una consola con chat la entrega después: %+v %v", tomadas, err)
	}
}
