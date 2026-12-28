package terminal

// Rule: Prohibido usar 'else'
// WezTerm es la terminal que qdd deja lista: corre en Windows, Linux y macOS y trae adentro sus fuentes y símbolos,
// así el panel se ve igual en los tres. qdd la abre con una configuración propia y no toca la de la persona.

// Ejecutable es el programa de WezTerm que abre una ventana.
const Ejecutable = "wezterm-gui"

const configComun = `-- Configuración de WezTerm para QDD. La escribe 'qdd terminal' cada vez que abre: no la edites.
-- Tu propia configuración de WezTerm (~/.wezterm.lua) no se toca ni se usa en esta ventana.
local wezterm = require 'wezterm'
local config = wezterm.config_builder()

-- Ancho para el chat y el panel de QDD lado a lado.
config.initial_cols = 160
config.initial_rows = 45
config.hide_tab_bar_if_only_one_tab = true
config.audible_bell = 'Disabled'
`

// En Windows el intérprete por defecto de WezTerm es cmd.exe.
const configWindows = `
config.default_prog = { 'powershell.exe', '-NoLogo' }
`

// ConfigWezTerm es el archivo de configuración de la ventana de QDD. No nombra fuentes: las que WezTerm trae adentro
// son las mismas en los tres sistemas.
func ConfigWezTerm(goos string) string {
	if goos == "windows" {
		return configComun + configWindows + "\nreturn config\n"
	}
	return configComun + "\nreturn config\n"
}

// Argumentos abre una ventana con nuestra configuración en la carpeta dada; con programa, corre eso en vez del
// intérprete.
func Argumentos(config, carpeta string, programa []string) []string {
	args := []string{"--config-file", config, "start", "--cwd", carpeta}
	if len(programa) == 0 {
		return args
	}
	return append(append(args, "--"), programa...)
}

// Candidatos son los lugares donde buscar WezTerm: primero el PATH, después su carpeta de instalación.
func Candidatos(goos string, entorno func(string) string) []string {
	if goos == "windows" {
		return []string{Ejecutable, entorno("ProgramFiles") + `\WezTerm\` + Ejecutable + ".exe"}
	}
	if goos == "darwin" {
		return []string{Ejecutable, "/Applications/WezTerm.app/Contents/MacOS/" + Ejecutable}
	}
	return []string{Ejecutable}
}

// ComoInstalar es lo que la persona corre para tener WezTerm: qdd no instala programas por su cuenta.
func ComoInstalar(goos string) string {
	if goos == "windows" {
		return "winget install --id wez.wezterm -e"
	}
	if goos == "darwin" {
		return "brew install --cask wezterm"
	}
	return "con el gestor de paquetes de tu sistema (https://wezterm.org/installation.html)"
}
