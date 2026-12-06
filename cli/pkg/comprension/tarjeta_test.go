package comprension

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// La tarjeta (la persona, 2026-12-06: «son muchas para 10 PR, no se entienden; deberían ser autoexplicativas con un
// formato definido… que pueda entender cualquier persona, si lo ve hoy o en 3 meses más»): una por PR, con para qué es,
// la pregunta y qué se espera de la persona, y sin nada que dependa de la conversación o del día en que se escribió.

// contrato: comprension#279bae3b
func TestRevisar_LaTarjetaTraeParaQueYQueEspero(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[0].ParaQue = " "
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "falta «Para qué es»")

	b = bancoDePrueba()
	b.Puntos[0].Espero = ""
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "falta «Qué espero de ti»")
}

// contrato: comprension#279bae3b
func TestRevisar_LaTarjetaCabeDeUnVistazo(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[0].ParaQue = strings.Repeat("palabra ", 50)
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "«Para qué es» tiene")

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
		b.Puntos[0].ParaQue = texto
		motivosConTexto(t, Revisar(b, novedadDePrueba()), motivo)
	}
}

// contrato: comprension#112dc7a7
func TestRevisar_EnLaTarjetaSeRevisanTodasSusPartes(t *testing.T) {
	partes := map[string]func(*Punto){
		"«Qué espero de ti»":        func(p *Punto) { p.Espero = "Que entiendas el #12." },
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
	b.Puntos[0].Espero = "Que sepas qué hace `qdd consola pedir` con una frase así."
	if motivos := Revisar(b, novedadDePrueba()); len(motivos) > 0 {
		t.Fatalf("lo citado entre «» o `` es el texto mismo, no una referencia: %q", motivos)
	}
}

// contrato: comprension#279bae3b
func TestVista_TraeLasTresSeccionesDeLaTarjeta(t *testing.T) {
	r := registroDePrueba()
	v := r.Vista()
	if v.Pregunta == nil {
		t.Fatalf("la tarjeta se responde sin pasar antes por el relato: %+v", v)
	}
	p := v.Pregunta
	if p.ParaQue == "" || p.Espero == "" || p.Texto == "" {
		t.Fatalf("la tarjeta trae para qué es, la pregunta y qué se espera: %+v", p)
	}
	if v.Relato.Que == "" {
		t.Fatal("el relato sigue en la vista, para «Explícame»")
	}
}
