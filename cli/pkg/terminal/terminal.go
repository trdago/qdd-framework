// Package terminal dice en qué ventana de terminal corre qdd, por las variables que cada una deja en el entorno.
package terminal

// Rule: Prohibido usar 'else'

// Terminal es la ventana donde corre qdd.
type Terminal struct {
	Nombre  string // vacío: no la reconozco
	Antigua bool   // la ventana de consola de Windows anterior a Windows Terminal: dibuja mal el panel
}

// senales son las variables que deja cada terminal, en el orden en que se miran.
var senales = []struct{ variable, nombre string }{
	{"WT_SESSION", "Windows Terminal"},
	{"WEZTERM_EXECUTABLE", "WezTerm"},
	{"ALACRITTY_WINDOW_ID", "Alacritty"},
	{"KITTY_WINDOW_ID", "kitty"},
	{"GHOSTTY_RESOURCES_DIR", "Ghostty"},
	{"ConEmuPID", "ConEmu"},
}

// programas da el nombre de las que se anuncian en TERM_PROGRAM con otro texto.
var programas = map[string]string{"vscode": "VS Code", "iTerm.app": "iTerm2", "Apple_Terminal": "Terminal de macOS"}

// Detectar reconoce la terminal por su entorno. En Windows, sin ninguna señal y sin SSH, es la consola antigua: las
// terminales que dibujan bien el panel (Windows Terminal, WezTerm, Alacritty…) dejan la suya.
func Detectar(goos string, entorno func(string) string) Terminal {
	if p := entorno("TERM_PROGRAM"); p != "" {
		return Terminal{Nombre: nombreDe(p)}
	}
	for _, s := range senales {
		if entorno(s.variable) != "" {
			return Terminal{Nombre: s.nombre}
		}
	}
	return Terminal{Antigua: goos == "windows" && entorno("SSH_CONNECTION") == ""}
}

func nombreDe(programa string) string {
	if n, ok := programas[programa]; ok {
		return n
	}
	return programa
}

// Aviso es qué hacer en una terminal donde el panel se ve mal; vacío en las demás.
func (t Terminal) Aviso() string {
	if !t.Antigua {
		return ""
	}
	return "parece la consola antigua de Windows, que dibuja mal los símbolos y colores del panel: abre qdd y tu asistente en Windows Terminal o en WezTerm (qdd terminal abre WezTerm ya configurado)"
}
