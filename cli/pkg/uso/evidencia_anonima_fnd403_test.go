package uso

import (
	"os"
	"strings"
	"testing"
	"time"
)

// FND-403 (2026-12-20): qdd uso evidencia dejaba en un archivo que pide commitear el nombre de la carpeta de cada
// proyecto donde se usó qdd. En un repositorio público eso publica los otros proyectos de la persona. El proyecto
// donde se corre queda con su nombre; los demás salen como proyecto-a, proyecto-b… por horas, sin los de 0 h.
func TestEvidencia_LosOtrosProyectosSalenSinSuNombre_FND403(t *testing.T) {
	t.Setenv("QDD_HOME", t.TempDir())
	root := t.TempDir()
	// Cada proyecto en su propia ventana, separadas por más de 5 minutos: el tiempo entre ventanas no suma.
	usos := []struct {
		proyecto      string
		desde, cuanto int
	}{{"qdd", 0, 30}, {"cliente-secreto", 60, 90}, {"empresa-privada", 180, 60}, {"apenas-abierto", 300, 0}}
	for _, u := range usos {
		for m := 0; m <= u.cuanto; m += 3 {
			Registrar("2.8.0-rc.1", u.proyecto, t0.Add(time.Duration(u.desde+m)*time.Minute))
		}
	}
	ruta, ev, err := Evidencia(root, "qdd", "2.8.0", t0.Add(6*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]float64{"qdd": 0.5, "proyecto-a": 1.5, "proyecto-b": 1}
	if len(ev.Proyectos) != len(quiero) {
		t.Fatalf("proyectos: %+v", ev.Proyectos)
	}
	for p, h := range quiero {
		if ev.Proyectos[p] != h {
			t.Fatalf("%s: %v, quiero %v (%+v)", p, ev.Proyectos[p], h, ev.Proyectos)
		}
	}
	escrito, _ := os.ReadFile(ruta)
	for _, privado := range []string{"cliente-secreto", "empresa-privada", "apenas-abierto"} {
		if strings.Contains(string(escrito), privado) {
			t.Fatalf("el archivo nombra %q:\n%s", privado, escrito)
		}
	}
	if ev.Horas != 3 {
		t.Fatalf("el total no cambia: %v", ev.Horas)
	}
}
