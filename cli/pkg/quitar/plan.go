// Package quitar arma el plan de qdd remove (RFC 0026): pieza por pieza, qué dejó QDD en la máquina fuera de los
// proyectos, si se vuelve a instalar o es dato de la persona, y cómo se quita. Armar el plan no toca nada.
package quitar

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/remoto"
)

// Rule: Prohibido usar 'else'

// Entorno es la máquina que se mira: las pruebas dan carpetas falsas. QDDHomeFijado es QDD_HOME si se fijó (vacío: el
// de siempre), para saber si el servicio de qdd remoto es de este (FND-136).
type Entorno struct {
	SO            string
	Home          string
	QDDHome       string
	QDDHomeFijado string
	ClaudeDir     string
	TmpDir        string
	LocalAppData  string
}

// Pieza es algo que QDD dejó: dónde está, cuánto pesa, si es dato de la persona y cómo se quita hoy.
type Pieza struct {
	Nombre string
	Rutas  []string
	Bytes  int64
	Dato   bool
	Quita  string
}

// delPanel es lo que la activación escribe en <QDD_HOME>/claude; lo demás de esa carpeta son las colas (FND-332).
var delPanel = []string{"plugins", ".claude-plugin", "activo.json"}

// historiales son las carpetas de registros de <QDD_HOME>.
var historiales = []string{"puertas", "uso", "rendimiento", "reportes", "incidentes", "doctor", "comprension"}

// conocidas son las entradas de <QDD_HOME> que tienen su pieza; cualquier otra va en «Otros en QDD_HOME».
var conocidas = append([]string{"claude", "opencode", "remoto", "baul", "proyectos.json", "blueprints", "bin"}, historiales...)

// Plan lista lo que existe, primero lo instalado y después los datos. Una máquina sin QDD da una lista vacía.
func Plan(e Entorno) []Pieza {
	h := e.QDDHome
	reg, _ := consola.Consola{QDDHome: h, ClaudeDir: e.ClaudeDir}.LeerRegistro()
	piezas := []Pieza{
		{Nombre: "Panel de Claude Code", Rutas: en(h, "claude", delPanel...), Quita: "qdd consola desactivar"},
		barra(e, reg),
		{Nombre: "Panel de OpenCode", Rutas: existentes(filepath.Join(h, "opencode")), Quita: "qdd consola desactivar"},
		{Nombre: "Panel en los IDE", Rutas: glob(filepath.Join(e.Home, ".*", "extensions", consola.IDExtension+"-*")), Quita: "qdd consola desactivar"},
		servicio(e),
		{Nombre: "Binarios de Windows", Rutas: existentes(filepath.Join(e.LocalAppData, "qdd", "bin"), filepath.Join(h, "bin")), Quita: "a mano: su carpeta"},
		{Nombre: "Respaldos de la configuración", Rutas: existentes(filepath.Join(e.ClaudeDir, "settings.json.qdd.bak"), respaldoTUI(reg)), Quita: "a mano: los .qdd.bak"},
		{Nombre: "Caché", Rutas: existentes(filepath.Join(e.TmpDir, "qdd-pycache")), Quita: "a mano: se vuelve a crear"},
		{Nombre: "Colas de los proyectos", Dato: true, Rutas: sin(entradas(filepath.Join(h, "claude")), delPanel...), Quita: "hoy no hay comando"},
		{Nombre: "Baúl", Dato: true, Rutas: existentes(filepath.Join(h, "baul")), Quita: "qdd baul quitar <nombre>, de a uno (borra también su valor del llavero o 1Password)"},
		{Nombre: "Credenciales del teléfono", Dato: true, Rutas: existentes(filepath.Join(h, "remoto", "credenciales.json")), Quita: "qdd remoto desactivar; después hay que emparejar de nuevo"},
		{Nombre: "Relay y registros de qdd remoto", Dato: true, Rutas: sin(entradas(filepath.Join(h, "remoto")), "credenciales.json", "qdd-remoto.xml"), Quita: "hoy no hay comando"},
		{Nombre: "Proyectos de la máquina", Dato: true, Rutas: existentes(filepath.Join(h, "proyectos.json")), Quita: "qdd doctor quita solo los que ya no existen"},
		{Nombre: "Blueprints", Dato: true, Rutas: existentes(filepath.Join(h, "blueprints")), Quita: "hoy no hay comando; en aportes/ puede haber cambios sin subir"},
		{Nombre: "Historiales", Dato: true, Rutas: en(h, "", historiales...), Quita: "hoy no hay comando"},
		{Nombre: "Otros en QDD_HOME", Dato: true, Rutas: sin(entradas(h), conocidas...), Quita: "hoy no hay comando: qdd no sabe qué son"},
	}
	var plan []Pieza
	for _, p := range piezas {
		if len(p.Rutas) == 0 {
			continue
		}
		p.Bytes = tamano(p.Rutas)
		plan = append(plan, p)
	}
	return plan
}

// barra: la statusLine de settings.json, si la activación la puso.
func barra(e Entorno, reg consola.Registro) Pieza {
	p := Pieza{Nombre: "Barra de Claude Code", Quita: "qdd consola desactivar (deja la barra que había)"}
	if !reg.Barra {
		return p
	}
	p.Rutas = existentes(filepath.Join(e.ClaudeDir, "settings.json"))
	return p
}

func respaldoTUI(reg consola.Registro) string {
	if reg.OpenCodeDir == "" {
		return ""
	}
	return filepath.Join(reg.OpenCodeDir, "tui.json.qdd.bak")
}

// servicio: el de qdd remoto, solo si es de este QDD_HOME (FND-136).
func servicio(e Entorno) Pieza {
	p := Pieza{Nombre: "Servicio de qdd remoto", Quita: "qdd remoto desactivar"}
	s := remoto.Servicio{SO: e.SO, Usuario: e.Home, QDDHome: e.QDDHomeFijado, DirQDD: filepath.Join(e.QDDHome, "remoto")}
	archivo, ok := s.InstaladoDeEsteHome()
	if !ok {
		return p
	}
	p.Rutas = []string{archivo}
	return p
}

// en: las entradas nombradas de base/sub que existen.
func en(base, sub string, nombres ...string) []string {
	var rutas []string
	for _, n := range nombres {
		rutas = append(rutas, filepath.Join(base, sub, n))
	}
	return existentes(rutas...)
}

func existentes(rutas ...string) []string {
	var out []string
	for _, r := range rutas {
		if r == "" {
			continue
		}
		if _, err := os.Lstat(r); err == nil {
			out = append(out, r)
		}
	}
	return out
}

func glob(patron string) []string {
	rutas, _ := filepath.Glob(patron)
	return rutas
}

// entradas: lo que hay directo en una carpeta, ordenado.
func entradas(dir string) []string {
	lista, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, x := range lista {
		out = append(out, filepath.Join(dir, x.Name()))
	}
	return out
}

// sin: las rutas cuyo nombre no está en fuera.
func sin(rutas []string, fuera ...string) []string {
	return slices.DeleteFunc(rutas, func(r string) bool { return slices.Contains(fuera, filepath.Base(r)) })
}

// tamano suma lo que pesan las rutas, carpetas incluidas, sin seguir enlaces.
func tamano(rutas []string) int64 {
	var total int64
	for _, r := range rutas {
		_ = filepath.WalkDir(r, func(_ string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if info, err := d.Info(); err == nil {
				total += info.Size()
			}
			return nil
		})
	}
	return total
}
