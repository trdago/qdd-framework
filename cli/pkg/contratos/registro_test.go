package contratos

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'

var ahora = time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)

func cambio(ahoraTexto string) modules.CambioDeContrato {
	c := modules.CambioDeContrato{Ficha: "cobros", Superficie: "exportar_csv", Archivo: "tests/test_csv.py",
		Antes: []string{"assert filas[0] == ['id', 'total']"}, Ahora: []string{ahoraTexto}}
	c.Huella = "h-" + ahoraTexto[len(ahoraTexto)-3:]
	return c
}

func TestSincronizar_AnotaLoNuevoYRetiraLoQueLaIADeshizo(t *testing.T) {
	home := t.TempDir()
	a, b := cambio("assert filas[0] == ['id', 'total', 'moneda']"), cambio("assert filas[0] == ['id']   ")
	regs, err := Sincronizar(home, "proyecto-a", "/w/uno", []modules.CambioDeContrato{a, b}, ahora)
	if err != nil || len(regs) != 2 || regs[0].Estado != Pendiente || regs[0].Carpeta != "/w/uno" {
		t.Fatalf("regs = %+v, err %v", regs, err)
	}
	if p := Pendientes(home, "proyecto-a"); len(p) != 2 {
		t.Fatalf("pendientes = %+v", p)
	}
	if _, err := Sincronizar(home, "proyecto-a", "/w/uno", []modules.CambioDeContrato{a}, ahora); err != nil {
		t.Fatal(err)
	}
	if p := Pendientes(home, "proyecto-a"); len(p) != 1 || p[0].Huella != a.Huella {
		t.Fatalf("lo que la IA deshizo sale del panel: %+v", p)
	}
	if _, err := Sincronizar(home, "proyecto-a", "/w/otra", nil, ahora); err != nil || len(Pendientes(home, "proyecto-a")) != 1 {
		t.Fatal("otra carpeta del mismo repositorio no retira lo de esta")
	}
}

// contrato: fichas#68f50faa
func TestResponder_LaPersonaDiceQueNoYLaIARecibeQueHacer(t *testing.T) {
	home := t.TempDir()
	a := cambio("assert filas[0] == ['id', 'total', 'moneda']")
	Sincronizar(home, "proyecto-a", "/w/uno", []modules.CambioDeContrato{a}, ahora)
	if _, _, err := Responder(home, "proyecto-a", a.Huella, false, "ia", ahora); err == nil {
		t.Fatal("solo la persona responde, desde el panel o el teléfono")
	}
	r, mensaje, err := Responder(home, "proyecto-a", a.Huella, false, DispositivoPanel, ahora)
	if err != nil || r.Estado != Rechazado || r.Respondido == nil {
		t.Fatalf("r = %+v, err %v", r, err)
	}
	for _, want := range []string{"exportar_csv", "tests/test_csv.py", "['id', 'total']", "como estaba", "el código la cumpla"} {
		if !strings.Contains(mensaje, want) {
			t.Errorf("el mensaje a la IA no dice %q:\n%s", want, mensaje)
		}
	}
	regs, _ := Sincronizar(home, "proyecto-a", "/w/uno", []modules.CambioDeContrato{a}, ahora)
	if regs[0].Estado != Rechazado || len(Pendientes(home, "proyecto-a")) != 0 {
		t.Fatalf("lo respondido no vuelve a preguntarse: %+v", regs)
	}
	if _, _, err := Responder(home, "proyecto-a", a.Huella, true, DispositivoPanel, ahora); err == nil {
		t.Fatal("una respuesta no se cambia con otro clic: otro cambio trae otra huella")
	}
}

func TestResponder_ConElSiQuedaAprobadoEseCambioExacto(t *testing.T) {
	home := t.TempDir()
	a := cambio("assert filas[0] == ['id', 'total', 'moneda']")
	Sincronizar(home, "proyecto-a", "/w/uno", []modules.CambioDeContrato{a}, ahora)
	r, mensaje, err := Responder(home, "proyecto-a", a.Huella, true, DispositivoPanel, ahora)
	if err != nil || r.Estado != Aprobado || !strings.Contains(mensaje, "qdd audit") {
		t.Fatalf("r = %+v, mensaje %q, err %v", r, mensaje, err)
	}
	if e, _ := EstadoDe(home, "proyecto-a", a.Huella); e != Aprobado {
		t.Fatalf("estado = %q", e)
	}
}

// contrato: fichas#bef7433c
// contrato: fichas#ea111727
func TestRegistro_UnJSONPorHuellaConSusCampos(t *testing.T) {
	home := t.TempDir()
	a := cambio("assert filas[0] == ['id', 'total', 'moneda']")
	for range 2 {
		if _, err := Sincronizar(home, "proyecto-a", "/w/uno", []modules.CambioDeContrato{a}, ahora); err != nil {
			t.Fatal(err)
		}
	}
	entradas, _ := os.ReadDir(carpetaDe(home, "proyecto-a"))
	if len(entradas) != 1 || entradas[0].Name() != a.Huella+".json" {
		t.Fatalf("el mismo cambio se anota una sola vez, en <huella>.json: %v", entradas)
	}
	Responder(home, "proyecto-a", a.Huella, true, DispositivoTelefono, ahora)
	datos, _ := os.ReadFile(rutaDe(home, "proyecto-a", a.Huella))
	var campos map[string]any
	if err := json.Unmarshal(datos, &campos); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"ficha", "superficie", "archivo", "antes", "ahora", "huella", "carpeta", "estado", "pedido", "respondido", "dispositivo"} {
		if _, ok := campos[k]; !ok {
			t.Errorf("falta %q en el registro: %s", k, datos)
		}
	}
}
