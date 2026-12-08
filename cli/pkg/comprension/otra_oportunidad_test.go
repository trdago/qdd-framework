package comprension

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'
// Otra oportunidad (la persona, 2026-12-07: «no debería tener que preguntar qué hacemos con lo que contesté mal para
// tener otra oportunidad, debería tener un botón para volver a intentar»). Con un punto sin entender, un clic le pide a
// la IA que lo explique y prepare preguntas nuevas; la tarjeta nueva no repite las que ya falló y la constancia dice en
// qué intento se entendió.

func sinEntender(t *testing.T) Registro {
	t.Helper()
	r := registroDePrueba()
	responder(t, &r, 1)
	responder(t, &r, 3)
	if r.Paso().Tipo != PasoSinEntender {
		t.Fatalf("el registro de prueba no quedó sin entender: %+v", r.Paso())
	}
	return r
}

func TestOtraOportunidad_LaPideConUnClicYLeDiceALaIAQueHacer(t *testing.T) {
	r := sinEntender(t)
	mensaje, err := PedirOtraOportunidad(&r, DispositivoPanel, ahora.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if r.OtraPedida == nil || !r.Vista().OtraPedida {
		t.Fatalf("queda anotado que la pidió, y la vista lo dice: %+v", r)
	}
	q := r.Banco.Puntos[0]
	for _, want := range []string{"#7", "qdd comprension preparar --pr 7", q.Principal.Alternativas[1], q.Reserva.Alternativas[3], q.Principal.Alternativas[0], "palabras simples", "distintas"} {
		if !strings.Contains(mensaje, want) {
			t.Errorf("el mensaje a la IA no dice %q:\n%s", want, mensaje)
		}
	}
}

func TestOtraOportunidad_SoloConUnPuntoSinEntenderYSoloLaPersona(t *testing.T) {
	r := registroDePrueba()
	if _, err := PedirOtraOportunidad(&r, DispositivoPanel, ahora); err == nil {
		t.Fatal("con preguntas por responder no hay otra oportunidad que pedir")
	}
	r = sinEntender(t)
	if _, err := PedirOtraOportunidad(&r, "ia", ahora); err == nil || r.OtraPedida != nil {
		t.Fatal("la pide solo la persona, desde el panel o el teléfono")
	}
}

// contrato: comprension#b96f5cf6
func TestPreparar_LaOtraOportunidadNoRepiteLasPreguntasQueFallo(t *testing.T) {
	raiz := t.TempDir()
	if _, err := preparar(t, raiz, bancoDePrueba(), novedadDePrueba()); err != nil {
		t.Fatal(err)
	}
	r, _ := Cargar(raiz, "proyecto-a", 7)
	for range 2 {
		q := r.pregunta(r.Paso())
		if _, err := Responder(&r, (q.Correcta+1)%4, DispositivoPanel, ahora); err != nil {
			t.Fatal(err)
		}
	}
	PedirOtraOportunidad(&r, DispositivoPanel, ahora)
	if err := Guardar(raiz, r); err != nil {
		t.Fatal(err)
	}

	_, err := preparar(t, raiz, bancoDePrueba(), novedadDePrueba())
	var rechazo *Rechazo
	if !errors.As(err, &rechazo) || !strings.Contains(err.Error(), "ya la respondió") {
		t.Fatalf("una tarjeta nueva con las mismas preguntas se rechaza: %v", err)
	}

	nuevo := bancoDePrueba()
	nuevo.Puntos[0].Principal.Texto = "¿Qué ves si la copia se corta a la mitad?"
	nuevo.Puntos[0].Reserva.Texto = "¿Cuántas veces se reintenta una copia cortada?"
	if _, err := preparar(t, raiz, nuevo, novedadDePrueba()); err != nil {
		t.Fatal(err)
	}
	r, _ = Cargar(raiz, "proyecto-a", 7)
	if r.Intento != 2 || len(r.Respuestas) != 0 || r.OtraPedida != nil || r.Paso().Tipo != PasoPregunta {
		t.Fatalf("la tarjeta nueva empieza de cero en el segundo intento: %+v", r)
	}
	q := r.pregunta(r.Paso())
	if _, err := Responder(&r, q.Correcta, DispositivoPanel, ahora); err != nil {
		t.Fatal(err)
	}
	if r.Constancia() != "Entendido: 1 de 1 (al segundo intento)" {
		t.Fatalf("la constancia del merge dice en qué intento se entendió: %q", r.Constancia())
	}
}
