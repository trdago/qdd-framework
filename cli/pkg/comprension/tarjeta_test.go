package comprension

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// La tarjeta (la persona, 2026-12-06: «son muchas para 10 PR, no se entienden; deberían ser autoexplicativas con un
// formato definido… que pueda entender cualquier persona, si lo ve hoy o en 3 meses más»): una por PR. Viendo la misma
// tarjeta escrita de tres formas, la persona eligió «antes y ahora»: qué cambia (antes y ahora, con un ejemplo), para
// qué y una pregunta sobre lo que ella ve; sin nada que dependa de la conversación o del día en que se escribió.

// contrato: comprension#28fbab74
func TestRevisar_LaTarjetaTraeAntesAhoraYParaQue(t *testing.T) {
	secciones := map[string]func(*Punto){
		"falta «Antes»":    func(p *Punto) { p.Antes = " " },
		"falta «Ahora»":    func(p *Punto) { p.Ahora = "" },
		"falta «Para qué»": func(p *Punto) { p.ParaQue = "" },
	}
	for motivo, vaciar := range secciones {
		b := bancoDePrueba()
		vaciar(&b.Puntos[0])
		motivosConTexto(t, Revisar(b, novedadDePrueba()), motivo)
	}
}

// contrato: comprension#28fbab74
func TestRevisar_LaTarjetaCabeDeUnVistazo(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[0].Ahora = strings.Repeat("palabra ", 50)
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "«Ahora» tiene")

	b = bancoDePrueba()
	b.Puntos[0].Principal.Texto = "¿" + strings.Repeat("larga ", 50) + "?"
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "la pregunta tiene")
}

// contrato: comprension#112dc7a7
func TestRevisar_LaTarjetaSeEntiendeSolaEnTresMeses(t *testing.T) {
	casos := map[string]string{
		"Arregla lo que viste hoy en el panel.":            "«hoy»",
		"Lo que pediste en tu comentario sobre el panel.":  "«tu comentario»",
		"Cierra el #377 y lo que quedaba.":                 "«#377»",
		"Resuelve FND-352 en el panel.":                    "«FND-352»",
		"Cambia cli/pkg/consola/prs.go para la fila.":      "«cli/pkg/consola/prs.go»",
		"Vuelve al commit a55d04ae1bc0 de la rama.":        "«a55d04ae1bc0»",
		"Lo de ayer ya no pasa cuando se llena la fila.":   "«ayer»",
		"Como te dije en el chat, la fila ya no se rompe.": "«en el chat»",
	}
	for texto, motivo := range casos {
		b := bancoDePrueba()
		b.Puntos[0].Ahora = texto
		motivosConTexto(t, Revisar(b, novedadDePrueba()), motivo)
	}
}

// contrato: comprension#112dc7a7
func TestRevisar_EnLaTarjetaSeRevisanTodasSusPartes(t *testing.T) {
	partes := map[string]func(*Punto){
		"«Antes»":                   func(p *Punto) { p.Antes = "Pasaba lo del #12." },
		"«Para qué»":                func(p *Punto) { p.ParaQue = "Para cerrar FND-9." },
		"la pregunta de la reserva": func(p *Punto) { p.Reserva.Texto = "¿Qué pasó hoy?" },
		"una alternativa":           func(p *Punto) { p.Principal.Alternativas[1] = "Lo arregla FND-9" },
		"la explicación":            func(p *Punto) { p.Principal.Explicacion = "Viene del #3." },
	}
	for parte, ensuciar := range partes {
		b := bancoDePrueba()
		ensuciar(&b.Puntos[0])
		motivosConTexto(t, Revisar(b, novedadDePrueba()), parte)
	}
}

// contrato: comprension#112dc7a7
func TestRevisar_UnaCitaEntreComillasPuedeTraerCodigos(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[0].Principal.Texto = "La IA pide con el motivo «Mergear #367». ¿Qué pasa?"
	b.Puntos[0].Antes = "La IA pedía con `qdd consola pedir -m 'Mergear #367'` y no se entendía."
	if motivos := Revisar(b, novedadDePrueba()); len(motivos) > 0 {
		t.Fatalf("lo citado entre «» o `` es el texto mismo, no una referencia: %q", motivos)
	}
}

// contrato: comprension#28fbab74
func TestVista_TraeLasTresSeccionesDeLaTarjeta(t *testing.T) {
	r := registroDePrueba()
	v := r.Vista()
	if v.Pregunta == nil {
		t.Fatalf("la tarjeta se responde sin pasar antes por el relato: %+v", v)
	}
	p := v.Pregunta
	if p.Antes == "" || p.Ahora == "" || p.ParaQue == "" || p.Texto == "" {
		t.Fatalf("la tarjeta trae antes, ahora, para qué y la pregunta: %+v", p)
	}
	if v.Relato.Que == "" {
		t.Fatal("el relato sigue en la vista, para «Explícame»")
	}
}

// La persona no sabía que la pregunta era para mostrar que entendió (2026-12-06): con «Qué espero de ti» arriba
// respondió 9 de 9. Es el mismo texto en toda tarjeta, así que lo pone qdd y no la IA.
// contrato: comprension#b7b84904
func TestVista_DiceQueSeEsperaDeLaPersona(t *testing.T) {
	v := registroDePrueba().Vista()
	if v.Pregunta == nil || v.Pregunta.Espero != EsperoDeTi {
		t.Fatalf("la tarjeta dice qué se espera de la persona: %+v", v.Pregunta)
	}
	for _, palabra := range []string{"entiendes qué cambia", "«Qué cambia»", "no es un examen"} {
		if !strings.Contains(EsperoDeTi, palabra) {
			t.Fatalf("«Qué espero de ti» dice %q: %q", palabra, EsperoDeTi)
		}
	}
}
