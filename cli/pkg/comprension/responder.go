package comprension

import (
	"fmt"
	"strings"
	"time"
)

// Rule: Prohibido usar 'else'
// Responder (RFC 0028, fase 2): la persona lee el relato y responde los puntos en orden. El avance se deduce de lo
// registrado, sin estado aparte: un registro guardado a medias se retoma donde quedó.

const (
	DispositivoPanel    = "panel"
	DispositivoTelefono = "telefono"

	PasoRelato      = "relato"
	PasoPregunta    = "pregunta"
	PasoEntendido   = "entendido"
	PasoSinEntender = "sin_entender"
)

// Respuesta es una elección de la persona.
type Respuesta struct {
	Punto       int       `json:"punto"`
	Reserva     bool      `json:"reserva,omitempty"`
	Elegida     int       `json:"elegida"`
	Correcta    bool      `json:"correcta"`
	Dispositivo string    `json:"dispositivo"`
	En          time.Time `json:"en"`
}

// Paso es lo que toca ahora. Punto y Reserva dicen qué pregunta (PasoPregunta) o qué punto quedó sin entender.
type Paso struct {
	Tipo    string
	Punto   int
	Reserva bool
}

// Resultado es lo que la persona ve después de responder.
type Resultado struct {
	Correcta   bool   `json:"correcta"`
	LaCorrecta string `json:"la_correcta"`
	PorQue     string `json:"por_que"`
	Evidencia  string `json:"evidencia"`
}

// EsperoDeTi encabeza toda tarjeta. Sin él la persona no sabía que la pregunta era para mostrar que entendió
// (2026-12-06); con él respondió 9 de 9. Es igual en toda tarjeta, así que lo pone qdd y no la IA.
const EsperoDeTi = "Que confirmes que entiendes qué cambia antes de integrarlo. La respuesta está en «Qué cambia»; no es un examen."

// VistaPregunta es la tarjeta pendiente tal como se muestra: qué se espera de la persona, qué cambia (antes y ahora),
// para qué y la pregunta, sin la correcta, el porqué ni la evidencia.
type VistaPregunta struct {
	Tipo         string   `json:"tipo"`
	Espero       string   `json:"espero,omitempty"`
	Antes        string   `json:"antes,omitempty"`
	Ahora        string   `json:"ahora,omitempty"`
	ParaQue      string   `json:"para_que,omitempty"`
	Texto        string   `json:"texto"`
	Alternativas []string `json:"alternativas"`
	Reserva      bool     `json:"reserva,omitempty"`
	Explicacion  string   `json:"explicacion,omitempty"`
}

// Vista es lo que el panel y el teléfono dibujan de un PR.
type Vista struct {
	PR         int            `json:"pr"`
	Paso       string         `json:"paso"`
	Relato     Relato         `json:"relato"`
	Punto      int            `json:"punto"`
	Total      int            `json:"total"`
	Pregunta   *VistaPregunta `json:"pregunta,omitempty"`
	Anterior   *Resultado     `json:"anterior,omitempty"`
	Constancia string         `json:"constancia,omitempty"`
	// OtraPedida: con un punto sin entender, la persona ya pidió otra oportunidad y la IA prepara preguntas nuevas.
	OtraPedida bool `json:"otra_pedida,omitempty"`
}

func origenValido(dispositivo string) error {
	if dispositivo == DispositivoPanel || dispositivo == DispositivoTelefono {
		return nil
	}
	return fmt.Errorf("solo la persona responde, con un clic en el panel o en el teléfono (llegó %q)", dispositivo)
}

// LeerRelato anota que la persona leyó el relato. Desde la tarjeta (2026-12-06) no hace falta para responder: el
// relato se abre con «Explícame». Queda para los clientes que todavía mandan «leído».
func LeerRelato(r *Registro, dispositivo string, ahora time.Time) error {
	if err := origenValido(dispositivo); err != nil {
		return err
	}
	if r.RelatoLeido == nil {
		r.RelatoLeido = &ahora
	}
	return nil
}

// Paso deduce qué toca de lo respondido.
func (r Registro) Paso() Paso {
	for i := range r.Banco.Puntos {
		principal, reserva := r.respuestaDe(i, false), r.respuestaDe(i, true)
		if principal == nil {
			return Paso{Tipo: PasoPregunta, Punto: i}
		}
		if principal.Correcta {
			continue
		}
		if reserva == nil {
			return Paso{Tipo: PasoPregunta, Punto: i, Reserva: true}
		}
		if !reserva.Correcta {
			return Paso{Tipo: PasoSinEntender, Punto: i}
		}
	}
	return Paso{Tipo: PasoEntendido}
}

func (r Registro) respuestaDe(punto int, reserva bool) *Respuesta {
	for i := range r.Respuestas {
		if r.Respuestas[i].Punto == punto && r.Respuestas[i].Reserva == reserva {
			return &r.Respuestas[i]
		}
	}
	return nil
}

func (r Registro) pregunta(p Paso) Pregunta {
	if p.Reserva {
		return r.Banco.Puntos[p.Punto].Reserva
	}
	return r.Banco.Puntos[p.Punto].Principal
}

// Responder registra la alternativa elegida para la pregunta que toca y devuelve la explicación.
func Responder(r *Registro, elegida int, dispositivo string, ahora time.Time) (Resultado, error) {
	if err := origenValido(dispositivo); err != nil {
		return Resultado{}, err
	}
	p := r.Paso()
	if p.Tipo != PasoPregunta {
		return Resultado{}, fmt.Errorf("no hay pregunta pendiente: %s", r.Constancia())
	}
	q := r.pregunta(p)
	if elegida < 0 || elegida >= len(q.Alternativas) {
		return Resultado{}, fmt.Errorf("la alternativa %d no existe (van de 0 a %d)", elegida, len(q.Alternativas)-1)
	}
	res := Resultado{Correcta: elegida == q.Correcta, LaCorrecta: q.Alternativas[q.Correcta], PorQue: q.PorQue, Evidencia: q.Evidencia}
	r.Respuestas = append(r.Respuestas, Respuesta{Punto: p.Punto, Reserva: p.Reserva, Elegida: elegida, Correcta: res.Correcta, Dispositivo: dispositivo, En: ahora})
	return res, nil
}

// Entendido dice si todos los puntos quedaron respondidos bien, con la principal o con la reserva.
func (r Registro) Entendido() bool {
	return r.Paso().Tipo == PasoEntendido
}

// Constancia es la línea que va en el commit de merge y en el resumen.
func (r Registro) Constancia() string {
	p := r.Paso()
	total := len(r.Banco.Puntos)
	if len(r.Respuestas) == 0 && p.Tipo == PasoPregunta {
		return "sin responder"
	}
	if p.Tipo == PasoPregunta {
		return fmt.Sprintf("respondiendo: punto %d de %d", p.Punto+1, total)
	}
	if p.Tipo == PasoSinEntender {
		return fmt.Sprintf("sin entender el punto %d de %d", p.Punto+1, total)
	}
	conReserva := 0
	for _, resp := range r.Respuestas {
		if resp.Reserva && resp.Correcta {
			conReserva++
		}
	}
	var notas []string
	if conReserva > 0 {
		notas = append(notas, fmt.Sprintf("%d con reserva", conReserva))
	}
	if r.Intento > 1 {
		notas = append(notas, "al "+ordinal(r.Intento)+" intento")
	}
	if len(notas) == 0 {
		return fmt.Sprintf("Entendido: %d de %d", total, total)
	}
	return fmt.Sprintf("Entendido: %d de %d (%s)", total, total, strings.Join(notas, ", "))
}

func ordinal(n int) string {
	nombres := map[int]string{2: "segundo", 3: "tercer", 4: "cuarto", 5: "quinto"}
	if nombre, ok := nombres[n]; ok {
		return nombre
	}
	return fmt.Sprintf("%dº", n)
}

// PedirOtraOportunidad anota que la persona, con un punto sin entender, pidió volver a intentarlo, y devuelve lo que
// la IA tiene que hacer: explicarle el punto y preparar una tarjeta con preguntas distintas (la persona, 2026-12-07).
func PedirOtraOportunidad(r *Registro, dispositivo string, ahora time.Time) (string, error) {
	if err := origenValido(dispositivo); err != nil {
		return "", err
	}
	p := r.Paso()
	if p.Tipo != PasoSinEntender {
		return "", fmt.Errorf("no hay un punto sin entender: %s", r.Constancia())
	}
	r.OtraPedida = &ahora
	var b strings.Builder
	fmt.Fprintf(&b, "La persona pidió otra oportunidad con la tarjeta del #%d: no entendió el punto %d.", r.Banco.PR, p.Punto+1)
	for _, reserva := range []bool{false, true} {
		q, resp := r.pregunta(Paso{Punto: p.Punto, Reserva: reserva}), r.respuestaDe(p.Punto, reserva)
		if resp == nil {
			continue
		}
		fmt.Fprintf(&b, " En «%s» eligió «%s» (era «%s»).", q.Texto, q.Alternativas[resp.Elegida], q.Alternativas[q.Correcta])
	}
	fmt.Fprintf(&b, " Explícale en el chat, con palabras simples, qué cambia y por qué eran esas las respuestas. Después prepara una tarjeta nueva con preguntas distintas desde la rama del PR: qdd comprension preparar --pr %d <archivo>.", r.Banco.PR)
	return b.String(), nil
}

// Vista es lo que se muestra: la pregunta pendiente sin su correcta y la explicación de la última respondida.
func (r Registro) Vista() Vista {
	p := r.Paso()
	v := Vista{PR: r.Banco.PR, Paso: p.Tipo, Relato: r.Banco.Relato, Punto: p.Punto + 1, Total: len(r.Banco.Puntos), Constancia: r.Constancia(), OtraPedida: r.OtraPedida != nil}
	if n := len(r.Respuestas); n > 0 {
		ultima := r.Respuestas[n-1]
		q := r.pregunta(Paso{Punto: ultima.Punto, Reserva: ultima.Reserva})
		v.Anterior = &Resultado{Correcta: ultima.Correcta, LaCorrecta: q.Alternativas[q.Correcta], PorQue: q.PorQue, Evidencia: q.Evidencia}
	}
	if p.Tipo != PasoPregunta {
		return v
	}
	q, punto := r.pregunta(p), r.Banco.Puntos[p.Punto]
	v.Pregunta = &VistaPregunta{Tipo: punto.Tipo, Espero: EsperoDeTi, Antes: punto.Antes, Ahora: punto.Ahora, ParaQue: punto.ParaQue, Texto: q.Texto, Alternativas: q.Alternativas, Reserva: p.Reserva, Explicacion: q.Explicacion}
	return v
}

// RelatoMarkdown es el relato para la descripción del PR y el commit de merge; GitHub dibuja el bloque mermaid.
func RelatoMarkdown(r Relato) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Qué se construyó\n\n%s\n\n## Cómo\n\n%s\n\n", strings.TrimSpace(r.Que), strings.TrimSpace(r.Como))
	fmt.Fprintf(&b, "```mermaid\n%s\n```\n\n", strings.TrimSpace(r.C4.Diagrama))
	fmt.Fprintf(&b, "## Lo que la IA decidió sola\n\n%s\n\n", strings.TrimSpace(r.DecidioSola))
	fmt.Fprintf(&b, "## Lo que descartó\n\n%s\n\n", strings.TrimSpace(r.Descarto))
	fmt.Fprintf(&b, "## Lo que no se pudo verificar\n\n%s\n", strings.TrimSpace(r.SinVerificar))
	return b.String()
}
