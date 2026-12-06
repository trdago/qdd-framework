package consola

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Rule: Prohibido usar 'else'

// FND-337 (auditoría de las consolas, 2026-12-04): en un proyecto que se usa como secretaria personal, el modo goal
// eligió por la persona «Enviar» un correo a una tercera persona, fijó un monto «para vivir» y eligió «Borrar todo» en
// Descargas, porque traían opción recomendada. La persona eligió (2026-12-04, goal apagado) que lo personal, la plata
// y lo irreversible la esperen siempre, aunque el modo esté encendido.

// preguntaCon registra un AskUserQuestion con ese encabezado, texto y opciones (la primera es la recomendada).
func preguntaCon(t *testing.T, root, encabezado, texto string, opciones ...string) string {
	t.Helper()
	var o []map[string]string
	for i, x := range opciones {
		if i == 0 {
			x += " (Recommended)"
		}
		o = append(o, map[string]string{"label": x, "description": "d"})
	}
	entrada, _ := json.Marshal(map[string]any{"questions": []map[string]any{{
		"question": texto, "header": encabezado, "multiSelect": false, "options": o,
	}}})
	p, err := RegistrarPregunta(root, NuevaPregunta{Sesion: "s1", Herramienta: herramientaPreguntar, Entrada: entrada}, enCola)
	if err != nil {
		t.Fatal(err)
	}
	return p.ID
}

// contrato: goal#debcaafb
func TestGoal_LoPersonalLaPlataYLoIrreversibleEsperanALaPersona_FND337(t *testing.T) {
	casos := []struct{ encabezado, texto, recomendada string }{
		{"Personal", "¿Qué hago esta tarde?", "Descansar"},
		{"Correo", "¿Envío ahora el correo a la contadora?", "Enviar"},
		{"Mensaje", "¿Le respondo el WhatsApp al cliente?", "Responder ya"},
		{"Presupuesto", "¿Cuánto separan para vivir?", "$1.000.000"},
		{"Gastos", "¿Pago la cuenta de AWS ahora?", "Pagar"},
		{"Descargas", "¿Qué hago con la carpeta Descargas?", "Borrar todo"},
		{"Disco", "¿Limpio el disco externo?", "Formatear"},
		{"Acceso", "¿Cómo entro a Gmail?", "Contraseña de aplicación"},
		{"Cambio", "¿Sigo? Esto no se puede deshacer.", "Seguir"},
		{"Send", "Should I send the email to the client?", "Send it"},
	}
	for _, c := range casos {
		root := conGoal(t)
		id := preguntaCon(t, root, c.encabezado, c.texto, c.recomendada, "Esperar")
		r := cicloGoal(t, root, silencio(0), enCola)
		if p, _ := PreguntaDe(root, id, enCola); p.Estado != PreguntaPendiente || len(r.Elegidas) != 0 {
			t.Fatalf("%q / %q → %q la responde la persona: %+v %+v", c.encabezado, c.texto, c.recomendada, p, r.Elegidas)
		}
		if g := VistaGoal(root, enCola); g.Estado != GoalPausado || g.Motivo != MotivoEsperaPersona {
			t.Fatalf("%q: el modo queda en pausa esperando a la persona: %+v", c.texto, g)
		}
	}
}

// Lo demás del proyecto con opción recomendada lo sigue eligiendo el modo, también una palabra parecida en otro sentido.
func TestGoal_UnaPreguntaDelProyectoLaSigueEligiendo_FND337(t *testing.T) {
	casos := []struct{ encabezado, texto, recomendada string }{
		{"Panel", "¿Uso una tabla o una lista en el panel?", "Tabla"},
		{"Nombre", "¿Cómo se llama el módulo nuevo?", "consola"},
		{"Pruebas", "¿Corro las pruebas de nuevo?", "Sí"},
	}
	for _, c := range casos {
		root := conGoal(t)
		id := preguntaCon(t, root, c.encabezado, c.texto, c.recomendada, "Otra")
		r := cicloGoal(t, root, silencio(0), enCola)
		if p, _ := PreguntaDe(root, id, enCola); p.Estado == PreguntaPendiente || len(r.Elegidas) != 1 {
			t.Fatalf("%q es del proyecto: la elige el modo: %+v %+v", c.texto, p, r.Elegidas)
		}
	}
}

// contrato: goal#debcaafb
func TestGoal_UnPedidoPersonalOIrreversibleNoLoCorre_FND337(t *testing.T) {
	casos := []struct{ comando, motivo string }{
		{"echo hola", "Enviar el correo a la contadora"},
		{"rm -rf /tmp/no-existe-goal/Descargas", "Liberar espacio"},
		{"git push --force origin main", "Arreglar main"},
		{"psql -c 'DROP TABLE gastos'", "Rehacer la tabla"},
		{"echo transferir", "Pagar la patente"},
	}
	for _, c := range casos {
		root := conGoal(t)
		pd, err := Pedir(root, c.comando, c.motivo, root, enCola)
		if err != nil {
			t.Fatal(err)
		}
		r, err := CicloGoal(root, os.Args[0], silencio(0), enCola)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range r.Elegidas {
			if e.Tipo == "pedido" {
				t.Fatalf("%q (%s) espera a la persona: el modo lo corrió", c.motivo, c.comando)
			}
		}
		for _, p := range PedidosA(root, enCola) {
			if p.ID == pd.ID && p.Estado != EstadoPendiente {
				t.Fatalf("%q quedó %s", c.motivo, p.Estado)
			}
		}
	}

	root := conGoal(t)
	marca := filepath.Join(t.TempDir(), "corrio")
	pd, err := Pedir(root, "touch "+marca, "Publicar la versión", root, enCola)
	if err != nil {
		t.Fatal(err)
	}
	r, err := CicloGoal(root, os.Args[0], silencio(0), enCola)
	if err != nil || len(r.Elegidas) != 1 {
		t.Fatalf("un pedido del proyecto lo sigue corriendo: %+v %v", r.Elegidas, err)
	}
	esperarEstado(t, root, pd.ID, EstadoHecho)
}
