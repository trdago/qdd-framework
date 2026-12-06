package comprension

import (
	"math/rand"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'

// novedadDePrueba: un PR que agrega la ficha mod-a, con una invariante citable y la línea 10 de cli/x.go cambiada.
func novedadDePrueba() Novedad {
	return Novedad{
		Fichas:     []string{"mod-a"},
		Citables:   map[string]bool{"mod-a#aaaaaaaa": true, "mod-a#dddddddd": true},
		Decisiones: map[string]bool{"mod-a#dddddddd": true},
		Lineas:     map[string]map[int]bool{"cli/x.go": {10: true}},
	}
}

// pregunta con la correcta (índice 0) más corta que la más larga.
func pregunta(texto, evidencia string) Pregunta {
	return Pregunta{
		Texto:        texto,
		Alternativas: []string{"Se reintenta solo", "Se pierde el dato", "Avisa a la persona", "Corta el proceso"},
		Correcta:     0,
		PorQue:       "Lo dice la invariante.",
		Evidencia:    evidencia,
		Explicacion:  "Piensa en una copia que va a otro equipo y la conexión se corta a la mitad.",
	}
}

func punto(tipo, n string) Punto {
	return Punto{
		Tipo:      tipo,
		Ficha:     "mod-a",
		Principal: pregunta("¿Qué pasa si falla la red? ("+n+")", "mod-a#aaaaaaaa"),
		Reserva:   pregunta("¿Y si falla el disco? ("+n+")", "cli/x.go:10"),
	}
}

func relatoDePrueba() Relato {
	return Relato{Que: "Un comando nuevo.", Como: "Un paquete y su prueba.", DecidioSola: "Sin tool MCP.", Descarto: "Una IA que juzga.", SinVerificar: "Nada.",
		C4: C4{Nivel: NivelComponentes, Diagrama: "C4Component\n  Component(x, \"x.go\", \"Go\")\n  Component(a, \"mod-a\", \"Go\")\n  Rel(a, x, \"usa\")\n"}}
}

// bancoDePrueba: tres puntos; el primero pregunta por una decisión de la ficha.
func bancoDePrueba() Banco {
	b := Banco{PR: 7, Relato: relatoDePrueba(), Puntos: []Punto{punto(TipoNegocio, "1"), punto(TipoTecnico, "2"), punto(TipoTecnico, "3")}}
	b.Puntos[0].Principal.Evidencia = "mod-a#dddddddd"
	return b
}

func motivosConTexto(t *testing.T, motivos []string, texto string) {
	t.Helper()
	for _, m := range motivos {
		if strings.Contains(m, texto) {
			return
		}
	}
	t.Fatalf("ningún motivo dice %q: %q", texto, motivos)
}

func TestRevisar_UnBancoBienHechoSeAcepta(t *testing.T) {
	if motivos := Revisar(bancoDePrueba(), novedadDePrueba()); len(motivos) > 0 {
		t.Fatalf("un banco bien hecho no se acepta: %q", motivos)
	}
}

// contrato: comprension#dd7c6dbc
func TestRevisar_PideDeTresACincoPuntos(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos = b.Puntos[:2]
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "de 3 a 5")

	b = bancoDePrueba()
	b.Puntos = append(b.Puntos, punto(TipoNegocio, "4"), punto(TipoNegocio, "5"), punto(TipoNegocio, "6"))
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "de 3 a 5")
}

// contrato: comprension#dd7c6dbc
func TestRevisar_PideNegocioYTecnico(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[0].Tipo = TipoTecnico
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "ninguno de negocio")

	b = bancoDePrueba()
	b.Puntos[1].Tipo, b.Puntos[2].Tipo = TipoNegocio, TipoNegocio
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "ninguno técnico")

	b = bancoDePrueba()
	b.Puntos[2].Tipo = "otro"
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 3: el tipo")
}

// contrato: comprension#dd7c6dbc
func TestRevisar_PideUnPuntoPorFichaNuevaOCambiada(t *testing.T) {
	n := novedadDePrueba()
	n.Fichas = []string{"mod-a", "mod-b"}
	motivosConTexto(t, Revisar(bancoDePrueba(), n), "mod-b")
}

// contrato: comprension#dd7c6dbc
func TestRevisar_ConMasDeCincoFichasPideCincoDistintas(t *testing.T) {
	n := novedadDePrueba()
	n.Fichas = []string{"f1", "f2", "f3", "f4", "f5", "f6"}
	b := bancoDePrueba()
	b.Puntos = append(b.Puntos, punto(TipoNegocio, "4"), punto(TipoNegocio, "5"))
	for i, f := range []string{"f1", "f2", "f3", "f4", "f6"} {
		b.Puntos[i].Ficha = f
	}
	if motivos := Revisar(b, n); len(motivos) > 0 {
		t.Fatalf("cinco fichas distintas de seis bastan: %q", motivos)
	}

	b.Puntos[4].Ficha = "f1"
	motivosConTexto(t, Revisar(b, n), "5 fichas distintas")
}

// contrato: comprension#98bbf106
func TestRevisar_CadaPreguntaTieneCuatroAlternativasDistintasYUnaCorrecta(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[0].Principal.Alternativas = b.Puntos[0].Principal.Alternativas[:3]
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 1, principal: trae 3 alternativas")

	b = bancoDePrueba()
	b.Puntos[1].Reserva.Alternativas[3] = "  se reintenta SOLO "
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 2, reserva: dos alternativas iguales")

	b = bancoDePrueba()
	b.Puntos[2].Principal.Correcta = 4
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 3, principal: la correcta")

	b = bancoDePrueba()
	b.Puntos[0].Reserva.PorQue = " "
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 1, reserva: falta el porqué")

	b = bancoDePrueba()
	b.Puntos[0].Principal.Texto = ""
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 1, principal: falta el texto")
}

// contrato: comprension#98bbf106
func TestRevisar_LaEvidenciaTieneQueExistirEnElPR(t *testing.T) {
	casos := map[string]string{
		"mod-a#bbbbbbbb": "no está en las fichas del PR",
		"cli/x.go:11":    "no es una línea que el PR agregó o cambió",
		"cli/y.go:10":    "no es una línea que el PR agregó o cambió",
		"en el código":   "la evidencia",
		"":               "la evidencia",
	}
	for evidencia, motivo := range casos {
		b := bancoDePrueba()
		b.Puntos[1].Principal.Evidencia = evidencia
		motivosConTexto(t, Revisar(b, novedadDePrueba()), motivo)
	}
}

// contrato: comprension#08c1ddbc
func TestRevisar_LaReservaNoRepiteLaPrincipal(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[2].Reserva.Texto = b.Puntos[2].Principal.Texto
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 3: la reserva repite")
}

// contrato: comprension#08c1ddbc
func TestRevisar_UnaAlternativaQueApareceEnElTextoRegalaLaRespuesta(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[0].Principal.Texto = "Si falla la red, ¿se pierde el dato o no?"
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 1, principal: la alternativa «Se pierde el dato» aparece")

	b = bancoDePrueba()
	b.Puntos[0].Principal.Alternativas = []string{"Sí", "No", "Depende", "Nunca"}
	b.Puntos[0].Principal.Texto = "¿Sí o no: se reintenta?"
	if motivos := Revisar(b, novedadDePrueba()); len(motivos) > 0 {
		t.Fatalf("una alternativa de una palabra no regala nada: %q", motivos)
	}
}

// contrato: comprension#7115f781
func TestRevisar_LaCorrectaNoPuedeSerSiempreLaMasLarga(t *testing.T) {
	b := bancoDePrueba()
	for i := range b.Puntos {
		b.Puntos[i].Principal.Correcta = 2
		b.Puntos[i].Reserva.Correcta = 2
	}
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "la más larga en 6 de 6")

	b = bancoDePrueba()
	for i := range b.Puntos {
		b.Puntos[i].Principal.Correcta = 2
	}
	if motivos := Revisar(b, novedadDePrueba()); len(motivos) > 0 {
		t.Fatalf("la más larga en la mitad justa se acepta: %q", motivos)
	}
}

// contrato: comprension#c41077b0
func TestBarajar_MueveLaCorrectaSinCambiarCualEs(t *testing.T) {
	b := bancoDePrueba()
	barajado := Barajar(b, rand.New(rand.NewSource(3)))

	movidas := 0
	for i, p := range barajado.Puntos {
		for j, q := range []Pregunta{p.Principal, p.Reserva} {
			original := []Pregunta{b.Puntos[i].Principal, b.Puntos[i].Reserva}[j]
			if q.Alternativas[q.Correcta] != original.Alternativas[original.Correcta] {
				t.Fatalf("punto %d: la correcta pasó a ser %q", i+1, q.Alternativas[q.Correcta])
			}
			if q.Correcta != original.Correcta {
				movidas++
			}
		}
	}
	if movidas == 0 {
		t.Fatal("ninguna correcta cambió de posición")
	}
	if b.Puntos[0].Principal.Alternativas[0] != "Se reintenta solo" {
		t.Fatal("Barajar cambió el banco original")
	}
}

// contrato: comprension#033ec57f
func TestRevisar_PideElRelatoConSusCincoPartes(t *testing.T) {
	partes := map[string]func(*Relato){
		"qué se construyó":          func(r *Relato) { r.Que = "" },
		"cómo":                      func(r *Relato) { r.Como = " " },
		"lo que la IA decidió sola": func(r *Relato) { r.DecidioSola = "" },
		"lo que descartó":           func(r *Relato) { r.Descarto = "" },
		"lo que no pudo verificar":  func(r *Relato) { r.SinVerificar = "" },
	}
	for parte, vaciar := range partes {
		b := bancoDePrueba()
		vaciar(&b.Relato)
		motivosConTexto(t, Revisar(b, novedadDePrueba()), "el relato no dice "+parte)
	}
}

// contrato: comprension#033ec57f
func TestRevisar_PideUnPuntoSobreUnaDecisionDeLaFicha(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[0].Principal.Evidencia = "mod-a#aaaaaaaa"
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "ningún punto cita una decisión")

	b = bancoDePrueba()
	b.Puntos[0].Principal.Evidencia = "mod-a#aaaaaaaa"
	b.Puntos[2].Reserva.Evidencia = "mod-a#dddddddd"
	if motivos := Revisar(b, novedadDePrueba()); len(motivos) > 0 {
		t.Fatalf("una reserva que cita la decisión basta: %q", motivos)
	}
}

// contrato: comprension#57f17b63
func TestRevisar_ElComoTraeUnC4DelNivelTocado(t *testing.T) {
	casos := map[string]C4{
		"el nivel del C4":                 {Nivel: "codigo", Diagrama: "C4Component\nRel(a, b, \"x\")\nmod-a"},
		"tiene que empezar con C4Context": {Nivel: NivelContexto, Diagrama: "C4Container\nRel(a, b, \"x\")\nmod-a"},
		"no tiene ninguna relación Rel":   {Nivel: NivelComponentes, Diagrama: "C4Component\nComponent(a, \"mod-a\")"},
		"no nombra nada del PR":           {Nivel: NivelContenedores, Diagrama: "C4Container\nRel(a, b, \"otra cosa\")"},
	}
	for motivo, c4 := range casos {
		b := bancoDePrueba()
		b.Relato.C4 = c4
		motivosConTexto(t, Revisar(b, novedadDePrueba()), motivo)
	}

	b := bancoDePrueba()
	b.Relato.C4 = C4{Nivel: NivelContexto, Diagrama: "\n%% el sistema\nC4Context\n  System(q, \"QDD\")\n  System_Ext(g, \"GitHub\")\n  Rel(q, g, \"lee x.go del PR\")"}
	if motivos := Revisar(b, novedadDePrueba()); len(motivos) > 0 {
		t.Fatalf("un C4 de contexto que nombra un archivo del PR se acepta: %q", motivos)
	}
}

// contrato: comprension#c37ae267
func TestRevisar_CadaPreguntaTraeSuExplicacion(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[1].Reserva.Explicacion = "  "
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 2, reserva: falta la explicación")
}

// contrato: comprension#c37ae267
func TestRevisar_LaExplicacionNoNombraLaCorrecta(t *testing.T) {
	b := bancoDePrueba()
	b.Puntos[0].Principal.Explicacion = "Cuando la red falla, se reintenta solo hasta que vuelve."
	motivosConTexto(t, Revisar(b, novedadDePrueba()), "punto 1, principal: la explicación nombra la correcta")

	b = bancoDePrueba()
	b.Puntos[0].Principal.Explicacion = "Cuando la red falla, ¿se pierde el dato? Piensa en la copia a medias."
	if motivos := Revisar(b, novedadDePrueba()); len(motivos) > 0 {
		t.Fatalf("nombrar una alternativa equivocada no regala la respuesta: %q", motivos)
	}
}
