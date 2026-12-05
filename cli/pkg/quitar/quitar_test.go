package quitar

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0026, fase 2: qdd remove quita lo instalado con lo que ya existe (desactivar el panel, quitar el servicio) y
// borra los archivos que QDD dejó sin comando (respaldos, caché, binarios). Los datos de la persona no se tocan, y
// correrlo dos veces no falla.

type falsas struct {
	panel, servicio int
	e               Entorno
}

func (f *falsas) herramientas() Herramientas {
	return Herramientas{
		DesactivarPanel: func() ([]string, error) {
			f.panel++
			for _, r := range []string{"plugins", ".claude-plugin", "activo.json"} {
				_ = os.RemoveAll(filepath.Join(f.e.QDDHome, "claude", r))
			}
			_ = os.RemoveAll(filepath.Join(f.e.QDDHome, "opencode"))
			ides, _ := filepath.Glob(filepath.Join(f.e.Home, ".*", "extensions", "qdd.qdd-panel-*"))
			for _, d := range ides {
				_ = os.RemoveAll(d)
			}
			return []string{"Panel desinstalado."}, nil
		},
		QuitarServicio: func() error {
			f.servicio++
			return os.Remove(filepath.Join(f.e.Home, ".config", "systemd", "user", "qdd-remoto.service"))
		},
	}
}

// contrato: quitar-qdd#3f4ef13b
// contrato: quitar-qdd#c51d0f2d
func TestQuitar_LoInstaladoSaleYLosDatosQuedan(t *testing.T) {
	e := maquina(t)
	f := &falsas{e: e}
	plan := Plan(e)
	var datos []string
	for _, p := range plan {
		if p.Dato {
			datos = append(datos, p.Rutas...)
		}
	}
	for _, r := range QuitarInstalado(plan, f.herramientas()) {
		if r.Err != nil {
			t.Errorf("%s: %v", r.Pieza, r.Err)
		}
	}
	if f.panel != 1 || f.servicio != 1 {
		t.Fatalf("el panel se desactiva una vez para sus 4 piezas y el servicio una: panel %d, servicio %d", f.panel, f.servicio)
	}
	for _, p := range Plan(e) {
		if !p.Dato {
			t.Errorf("después no queda nada instalado: %+v", p)
		}
	}
	for _, r := range datos {
		if _, err := os.Stat(r); err != nil {
			t.Errorf("un dato de la persona no se toca: %s", r)
		}
	}
}

// contrato: quitar-qdd#c4aa54f6
func TestQuitar_DosVecesDejaLoMismoYNoFalla(t *testing.T) {
	e := maquina(t)
	f := &falsas{e: e}
	QuitarInstalado(Plan(e), f.herramientas())
	antes := nombres(Plan(e))
	for _, r := range QuitarInstalado(Plan(e), f.herramientas()) {
		if r.Err != nil {
			t.Errorf("la segunda vez no falla: %s %v", r.Pieza, r.Err)
		}
	}
	if despues := nombres(Plan(e)); !slices.Equal(antes, despues) || f.panel != 1 {
		t.Fatalf("la segunda vez no hay nada más que quitar: %v → %v (panel %d)", antes, despues, f.panel)
	}
}

func TestQuitar_UnaFallaNoDetieneLoDemas(t *testing.T) {
	e := maquina(t)
	h := (&falsas{e: e}).herramientas()
	h.QuitarServicio = func() error { return os.ErrPermission }
	var fallo bool
	for _, r := range QuitarInstalado(Plan(e), h) {
		fallo = fallo || r.Pieza == "Servicio de qdd remoto" && r.Err != nil
	}
	if !fallo {
		t.Fatal("la falla del servicio se informa")
	}
	if _, err := os.Stat(filepath.Join(e.TmpDir, "qdd-pycache")); err == nil {
		t.Fatal("lo demás se quita igual")
	}
}
