package quitar

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0026, fase 1 (MEJ-031): el plan dice, pieza por pieza, qué dejó QDD en la máquina fuera de los proyectos, si es
// instalado (se vuelve a instalar) o dato de la persona, y cómo se quita. No borra nada. Las pruebas usan HOME,
// QDD_HOME y carpeta de Claude falsos.

func escribir(t *testing.T, ruta, texto string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
}

func maquina(t *testing.T) Entorno {
	t.Helper()
	home := t.TempDir()
	e := Entorno{SO: "linux", Home: home, QDDHome: filepath.Join(home, ".local", "share", "qdd"), ClaudeDir: filepath.Join(home, ".claude"), TmpDir: t.TempDir()}
	h := e.QDDHome
	escribir(t, filepath.Join(h, "claude", "plugins", "qdd-tareas", "hooks", "register.js"), "panel")
	escribir(t, filepath.Join(h, "claude", ".claude-plugin", "marketplace.json"), "{}")
	escribir(t, filepath.Join(h, "claude", "activo.json"), `{"version":"2.11.0","barra":true,"opencode_dir":"`+filepath.Join(home, ".config", "opencode")+`"}`)
	escribir(t, filepath.Join(h, "claude", "goal", "qdd-abc.json"), "{}")
	escribir(t, filepath.Join(h, "claude", "pedidos", "qdd-abc.json"), "[]")
	escribir(t, filepath.Join(h, "opencode", "qdd.js"), "x")
	escribir(t, filepath.Join(home, ".config", "opencode", "tui.json.qdd.bak"), "{}")
	escribir(t, filepath.Join(e.ClaudeDir, "settings.json"), "{}")
	escribir(t, filepath.Join(e.ClaudeDir, "settings.json.qdd.bak"), "{}")
	escribir(t, filepath.Join(home, ".antigravity-ide", "extensions", "qdd.qdd-panel-2.11.0", "package.json"), "{}")
	escribir(t, filepath.Join(home, ".vscode", "extensions", "otro.qdd-panel-falso", "package.json"), "{}")
	escribir(t, filepath.Join(home, ".config", "systemd", "user", "qdd-remoto.service"), "[Service]\nExecStart=qdd remoto correr\n")
	escribir(t, filepath.Join(e.TmpDir, "qdd-pycache", "x.pyc"), "x")
	escribir(t, filepath.Join(h, "baul", "indice.json"), "[]")
	escribir(t, filepath.Join(h, "remoto", "credenciales.json"), "{}")
	escribir(t, filepath.Join(h, "remoto", "log.jsonl"), "{}\n")
	escribir(t, filepath.Join(h, "proyectos.json"), "{}")
	escribir(t, filepath.Join(h, "blueprints", "repos", "x.yaml"), "x")
	escribir(t, filepath.Join(h, "puertas", "2026-12.jsonl"), "{}\n")
	escribir(t, filepath.Join(h, "algo-nuevo", "x"), "x")
	return e
}

func pieza(t *testing.T, plan []Pieza, nombre string) Pieza {
	t.Helper()
	i := slices.IndexFunc(plan, func(p Pieza) bool { return p.Nombre == nombre })
	if i < 0 {
		t.Fatalf("el plan no tiene «%s»: %+v", nombre, nombres(plan))
	}
	return plan[i]
}

func nombres(plan []Pieza) []string {
	var out []string
	for _, p := range plan {
		out = append(out, p.Nombre)
	}
	return out
}

// contrato: quitar-qdd#5464041f
// contrato: quitar-qdd#3f4ef13b
func TestPlan_CadaPiezaConSuClaseYComoSeQuita(t *testing.T) {
	e := maquina(t)
	plan := Plan(e)
	instaladas := map[string]string{
		"Panel de Claude Code":          "qdd consola desactivar",
		"Barra de Claude Code":          "qdd consola desactivar",
		"Panel de OpenCode":             "qdd consola desactivar",
		"Panel en los IDE":              "qdd consola desactivar",
		"Servicio de qdd remoto":        "qdd remoto desactivar",
		"Respaldos de la configuración": "",
		"Caché":                         "",
	}
	for nombre, como := range instaladas {
		p := pieza(t, plan, nombre)
		if p.Dato || len(p.Rutas) == 0 || !strings.Contains(p.Quita, como) {
			t.Errorf("«%s» es instalado, con sus rutas y cómo se quita (%q): %+v", nombre, como, p)
		}
	}
	for _, nombre := range []string{"Colas de los proyectos", "Baúl", "Credenciales del teléfono", "Relay y registros de qdd remoto", "Proyectos de la máquina", "Blueprints", "Historiales", "Otros en QDD_HOME"} {
		if p := pieza(t, plan, nombre); !p.Dato || len(p.Rutas) == 0 {
			t.Errorf("«%s» es dato de la persona, con sus rutas: %+v", nombre, p)
		}
	}
	colas := pieza(t, plan, "Colas de los proyectos")
	for _, r := range colas.Rutas {
		if strings.HasSuffix(r, "plugins") || strings.HasSuffix(r, "activo.json") {
			t.Errorf("las colas no incluyen el panel (FND-332): %v", colas.Rutas)
		}
	}
	ides := pieza(t, plan, "Panel en los IDE")
	if len(ides.Rutas) != 1 || !strings.Contains(ides.Rutas[0], "qdd.qdd-panel-2.11.0") {
		t.Errorf("solo la extensión de QDD, no una que se le parece: %v", ides.Rutas)
	}
	if otros := pieza(t, plan, "Otros en QDD_HOME"); len(otros.Rutas) != 1 || filepath.Base(otros.Rutas[0]) != "algo-nuevo" {
		t.Errorf("lo que no se conoce en QDD_HOME se nombra aparte, nunca se pierde: %v", otros.Rutas)
	}
	if p := pieza(t, plan, "Panel de Claude Code"); p.Bytes <= 0 {
		t.Errorf("cada pieza dice cuánto pesa: %+v", p)
	}
}

func TestPlan_UnaMaquinaLimpiaNoTieneNada(t *testing.T) {
	home := t.TempDir()
	e := Entorno{SO: "linux", Home: home, QDDHome: filepath.Join(home, "qdd"), ClaudeDir: filepath.Join(home, ".claude"), TmpDir: t.TempDir()}
	if plan := Plan(e); len(plan) != 0 {
		t.Fatalf("sin QDD no queda nada: %v", nombres(plan))
	}
}

// FND-136: un servicio de qdd remoto de otro QDD_HOME no es de este plan.
// contrato: quitar-qdd#e73a6774
func TestPlan_ElServicioDeOtroQDDHomeNoEsDeEste(t *testing.T) {
	e := maquina(t)
	escribir(t, filepath.Join(e.Home, ".config", "systemd", "user", "qdd-remoto.service"), "[Service]\nEnvironment=\"QDD_HOME=/otro\"\n")
	if slices.Contains(nombres(Plan(e)), "Servicio de qdd remoto") {
		t.Fatal("el servicio de otro QDD_HOME no se toca ni se cuenta")
	}
}

// contrato: quitar-qdd#e76a7d69
func TestPlan_NoCambiaNada(t *testing.T) {
	e := maquina(t)
	antes := arbol(t, e.Home)
	Plan(e)
	Plan(e)
	if despues := arbol(t, e.Home); !slices.Equal(antes, despues) {
		t.Fatal("armar el plan no toca ningún archivo")
	}
}

func arbol(t *testing.T, raiz string) []string {
	t.Helper()
	var out []string
	_ = filepath.Walk(raiz, func(ruta string, info os.FileInfo, err error) error {
		if err == nil {
			out = append(out, ruta+" "+info.ModTime().String())
		}
		return nil
	})
	return out
}
