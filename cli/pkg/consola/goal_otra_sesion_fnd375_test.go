package consola

import (
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/estado"
)

// FND-375: el modo goal le recordaba a una sesión callada una tarea que otra sesión tenía declarada en curso
// (qdd_estado activar), y las dos terminaban trabajando lo mismo. Una tarea en curso en otra sesión no es movible
// para esta: no se nombra, y si es lo único que queda no se recuerda nada ni se pausa el modo.
func TestGoal_NoEmpujaLaTareaEnCursoDeOtraSesion_FND375(t *testing.T) {
	root := conGoal(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "otra")
	if err := estado.Activar(root, "barra", "", enCola); err != nil {
		t.Fatal(err)
	}
	r := cicloGoal(t, root, silencio(SilencioGoal), enCola.Add(time.Second))
	if strings.Contains(r.Mensaje, "Barra") {
		t.Fatalf("no empuja lo que otra sesión trabaja: %q", r.Mensaje)
	}
	if r.Aviso != "" {
		t.Fatalf("que otra sesión trabaje no pausa el modo: %q", r.Aviso)
	}
	if g := VistaGoal(root, enCola.Add(time.Second)); g.Estado == GoalPausado {
		t.Fatalf("el modo sigue trabajando: %+v", g)
	}
}

func TestGoal_SiEmpujaLaTareaEnCursoDeLaMismaSesion_FND375(t *testing.T) {
	root := conGoal(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	if err := estado.Activar(root, "barra", "", enCola); err != nil {
		t.Fatal(err)
	}
	r := cicloGoal(t, root, silencio(SilencioGoal), enCola.Add(time.Second))
	if !strings.Contains(r.Mensaje, "quedan 1 tareas que puedes mover (Barra)") {
		t.Fatalf("la tarea propia en curso se sigue recordando: %q", r.Mensaje)
	}
}

func TestGoal_UnaTareaApagadaDeOtraSesionVuelveASerMovible_FND375(t *testing.T) {
	root := conGoal(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "otra")
	if err := estado.Activar(root, "barra", "", enCola); err != nil {
		t.Fatal(err)
	}
	despues := enCola.Add(estado.VidaActividad + time.Second)
	r := cicloGoal(t, root, silencio(SilencioGoal), despues)
	if !strings.Contains(r.Mensaje, "Barra") {
		t.Fatalf("sin pulso de la otra sesión, la tarea vuelve a ser de cualquiera: %q", r.Mensaje)
	}
}
