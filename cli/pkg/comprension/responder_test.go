package comprension

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'

// registroDePrueba: el banco de prueba sin barajar (la correcta de cada pregunta es la 0).
func registroDePrueba() Registro {
	return Registro{Proyecto: "proyecto-a", Banco: bancoDePrueba(), Preparado: ahora}
}

func responder(t *testing.T, r *Registro, elegida int) Resultado {
	t.Helper()
	res, err := Responder(r, elegida, DispositivoPanel, ahora.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func leer(t *testing.T, r *Registro) {
	t.Helper()
	if err := LeerRelato(r, DispositivoPanel, ahora); err != nil {
		t.Fatal(err)
	}
}

// contrato: comprension#11131670
func TestPaso_LaTarjetaSeRespondeSinPasarAntesPorElRelato(t *testing.T) {
	r := registroDePrueba()
	if p := r.Paso(); p.Tipo != PasoPregunta || p.Punto != 0 || p.Reserva {
		t.Fatalf("primer paso = %+v", p)
	}
	if r.Constancia() != "sin responder" {
		t.Fatalf("sin respuestas, la constancia dice que no se respondió: %q", r.Constancia())
	}
	if _, err := Responder(&r, 0, DispositivoPanel, ahora); err != nil {
		t.Fatalf("la tarjeta se responde sin apretar antes «Leído»: %v", err)
	}
}

// contrato: comprension#11131670
func TestResponder_TodoBienQuedaEntendidoSinReservas(t *testing.T) {
	r := registroDePrueba()
	leer(t, &r)
	for range r.Banco.Puntos {
		if res := responder(t, &r, 0); !res.Correcta {
			t.Fatalf("la 0 es la correcta: %+v", res)
		}
	}
	if p := r.Paso(); p.Tipo != PasoEntendido || !r.Entendido() {
		t.Fatalf("paso = %+v", p)
	}
	if got := r.Constancia(); got != "Entendido: 1 de 1" {
		t.Fatalf("constancia = %q", got)
	}
}

// contrato: comprension#11131670
func TestResponder_UnErrorTraeLaReservaYSiFallaElPuntoQuedaSinEntender(t *testing.T) {
	r := registroDePrueba()
	leer(t, &r)

	res := responder(t, &r, 2)
	if res.Correcta || res.LaCorrecta != "Se reintenta solo" || res.PorQue == "" || res.Evidencia != "mod-a#dddddddd" {
		t.Fatalf("resultado de un error = %+v", res)
	}
	if p := r.Paso(); p.Tipo != PasoPregunta || p.Punto != 0 || !p.Reserva {
		t.Fatalf("después de fallar la principal = %+v", p)
	}
	responder(t, &r, 0)
	if !r.Entendido() || r.Constancia() != "Entendido: 1 de 1 (1 con reserva)" {
		t.Fatalf("constancia = %q", r.Constancia())
	}

	r = registroDePrueba()
	leer(t, &r)
	responder(t, &r, 1)
	responder(t, &r, 3)
	if p := r.Paso(); p.Tipo != PasoSinEntender || p.Punto != 0 || r.Entendido() {
		t.Fatalf("después de fallar la reserva = %+v", p)
	}
	if _, err := Responder(&r, 0, DispositivoPanel, ahora); err == nil {
		t.Fatal("siguió preguntando con un punto sin entender")
	}
}

// contrato: comprension#d5737e7f
func TestResponder_SoloElPanelOElTelefono(t *testing.T) {
	for _, origen := range []string{"goal", "", "consola", "teclas"} {
		r := registroDePrueba()
		leer(t, &r)
		if _, err := Responder(&r, 0, origen, ahora); err == nil || len(r.Respuestas) > 0 {
			t.Fatalf("%q respondió: err = %v, respuestas = %v", origen, err, r.Respuestas)
		}
		r = registroDePrueba()
		if err := LeerRelato(&r, origen, ahora); err == nil || r.RelatoLeido != nil {
			t.Fatalf("%q leyó el relato: err = %v", origen, err)
		}
	}
	r := registroDePrueba()
	if err := LeerRelato(&r, DispositivoTelefono, ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := Responder(&r, 0, DispositivoTelefono, ahora); err != nil {
		t.Fatalf("desde el teléfono: %v", err)
	}
}

func TestResponder_UnaAlternativaQueNoExisteNoSeRegistra(t *testing.T) {
	r := registroDePrueba()
	leer(t, &r)
	for _, elegida := range []int{-1, 4} {
		if _, err := Responder(&r, elegida, DispositivoPanel, ahora); err == nil || len(r.Respuestas) > 0 {
			t.Fatalf("eligió %d: err = %v", elegida, err)
		}
	}
}

// contrato: comprension#46611388
func TestVista_NoTraeLaCorrectaHastaResponder(t *testing.T) {
	r := registroDePrueba()
	leer(t, &r)
	v := r.Vista()
	datos, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, secreto := range []string{"correcta", "por_que", "evidencia", "Lo dice la invariante", "mod-a#"} {
		if strings.Contains(string(datos), secreto) {
			t.Fatalf("la vista de una pregunta pendiente trae %q: %s", secreto, datos)
		}
	}
	if v.Pregunta == nil || len(v.Pregunta.Alternativas) != 4 || v.Total != 1 || v.Relato.Que == "" {
		t.Fatalf("vista = %s", datos)
	}

	responder(t, &r, 1)
	v = r.Vista()
	if v.Pregunta == nil || !strings.Contains(v.Pregunta.Explicacion, "la conexión se corta") {
		t.Fatalf("la pregunta pendiente no trae su explicación: %+v", v.Pregunta)
	}
	if v.Anterior == nil || v.Anterior.Correcta || v.Anterior.LaCorrecta != "Se reintenta solo" || v.Anterior.PorQue == "" {
		t.Fatalf("después de responder la vista no explica: %+v", v.Anterior)
	}
}

// contrato: comprension#10d555d3
func TestPreparar_DeNuevoEmpiezaDeCero(t *testing.T) {
	raiz := t.TempDir()
	if _, err := preparar(t, raiz, bancoDePrueba(), novedadDePrueba()); err != nil {
		t.Fatal(err)
	}
	r, err := Cargar(raiz, "proyecto-a", 7)
	if err != nil {
		t.Fatal(err)
	}
	leer(t, &r)
	if _, err := Responder(&r, 0, DispositivoPanel, ahora); err != nil {
		t.Fatal(err)
	}
	if err := Guardar(raiz, r); err != nil {
		t.Fatal(err)
	}
	if r, _ = Cargar(raiz, "proyecto-a", 7); r.RelatoLeido == nil || len(r.Respuestas) != 1 {
		t.Fatalf("no guardó lo respondido: %+v", r)
	}

	if _, err := preparar(t, raiz, bancoDePrueba(), novedadDePrueba()); err != nil {
		t.Fatal(err)
	}
	if r, _ = Cargar(raiz, "proyecto-a", 7); r.RelatoLeido != nil || len(r.Respuestas) != 0 {
		t.Fatalf("preparar de nuevo conservó respuestas: %+v", r)
	}
}

func TestCargar_UnPRSinPreguntasEsErrSinPreguntas(t *testing.T) {
	if _, err := Cargar(t.TempDir(), "proyecto-a", 9); err != ErrSinPreguntas {
		t.Fatalf("err = %v", err)
	}
}

func TestRelatoMarkdown_TraeLasCincoPartesYElC4(t *testing.T) {
	md := RelatoMarkdown(relatoDePrueba())
	for _, parte := range []string{"## Qué se construyó", "Un comando nuevo.", "## Cómo", "```mermaid\nC4Component", "## Lo que la IA decidió sola", "## Lo que descartó", "## Lo que no se pudo verificar", "Nada."} {
		if !strings.Contains(md, parte) {
			t.Fatalf("el relato no trae %q:\n%s", parte, md)
		}
	}
}
