package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/baul"
	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/estado"
	"github.com/qdd-framework/qdd/pkg/quitar"
	"github.com/qdd-framework/qdd/pkg/remoto"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// Rule: Prohibido usar 'else'
// qdd remove (RFC 0026, MEJ-031). --plan dice qué dejó QDD en la máquina fuera de los proyectos, pieza por pieza, y no
// borra nada. Sin banderas quita lo instalado (fase 2) con el sí de la persona, en su terminal o en un pedido suyo
// confirmado: una IA no puede. Los datos solo se listan. --datos (fase 3) borra cada dato con el sí de la persona en su
// terminal, en ese momento: ni un pedido ni una IA.

const grupoQuitarQDD = "Lo que QDD dejó en esta máquina"

var (
	removePlan  bool
	removeDatos bool
)

// comandoRemove es el que un pedido de la persona tiene que llevar para correr desde el panel.
const comandoRemove = "qdd remove"

var removeCmd = &cobra.Command{
	Use: "remove [--plan | --datos]",
	// Es de la máquina, no de un proyecto: corre desde cualquier carpeta, sin el gatekeeper.
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error { return nil },
	Short:             "Quita de la máquina lo que QDD instaló, con tu sí; tus datos solo los lista. --plan solo muestra qué dejó QDD",
	Run: func(cmd *cobra.Command, args []string) {
		e, err := entornoDeQuitar()
		if err != nil {
			salirCon("%v", err)
		}
		if removePlan {
			mostrarPlanDeQuitar(os.Stdout, quitar.Plan(e))
			return
		}
		if removeDatos {
			if err := quitarLosDatos(os.Stdout, e, herramientasDeDatos(cmd), preguntarSoloEnTerminal()); err != nil {
				salirCon("%v", err)
			}
			return
		}
		if err := quitarLoInstalado(os.Stdout, e, herramientasDeQuitar(), confirmarRemove()); err != nil {
			salirCon("%v", err)
		}
	},
}

// confirmarRemove: un pedido de la persona ya confirmado vale como su sí; en su terminal se le pregunta. Una IA (sin
// terminal, o con CLAUDECODE) no tiene cómo: nil.
func confirmarRemove() func(string) bool {
	pedido := os.Getenv(consola.VarPedido)
	cwd, _ := os.Getwd()
	if pedido != "" && consola.PedidoConfirmado(estado.ProyectoDe(cwd), pedido, comandoRemove, time.Now()) {
		return func(string) bool { return true }
	}
	if os.Getenv("CLAUDECODE") != "" || !term.IsTerminal(int(os.Stdin.Fd())) {
		return nil
	}
	return preguntarEnTerminal
}

// herramientasDeQuitar son las de esta máquina: desactivar el panel y quitar el servicio de qdd remoto.
func herramientasDeQuitar() quitar.Herramientas {
	return quitar.Herramientas{
		DesactivarPanel: consolaActual().Desactivar,
		QuitarServicio: func() error {
			s, err := servicioRemoto()
			if err != nil {
				return err
			}
			err = s.Quitar(remotoEjecutor)
			if errors.Is(err, remoto.ErrServicioDeOtroHome) {
				return nil
			}
			return err
		},
	}
}

// preguntarSoloEnTerminal: --datos pregunta en la terminal de la persona; una IA o un pedido no tienen cómo (nil).
func preguntarSoloEnTerminal() func(string) bool {
	if os.Getenv("CLAUDECODE") != "" || os.Getenv(consola.VarPedido) != "" || !term.IsTerminal(int(os.Stdin.Fd())) {
		return nil
	}
	return preguntarEnTerminal
}

// herramientasDeDatos: el baúl sale acceso por acceso (su valor deja el llavero o 1Password) y el teléfono, como qdd
// remoto desactivar.
func herramientasDeDatos(cmd *cobra.Command) quitar.HerramientasDeDatos {
	return quitar.HerramientasDeDatos{
		QuitarBaul: func() error {
			indice, err := baul.Indice()
			if err != nil {
				return err
			}
			var errs []error
			for _, x := range indice {
				errs = append(errs, baul.Quitar(x.Nombre, time.Now()))
			}
			return errors.Join(errs...)
		},
		Desemparejar: func() error {
			if remotoDesactivar(cmd.Context(), io.Discard, io.Discard) != 0 {
				return errors.New("no se pudieron borrar las credenciales: prueba qdd remoto desactivar")
			}
			return nil
		},
	}
}

// quitarLosDatos lista los datos y borra los que la persona confirma: todos juntos o uno por uno.
func quitarLosDatos(w io.Writer, e quitar.Entorno, h quitar.HerramientasDeDatos, preguntar func(string) bool) error {
	if preguntar == nil {
		return errors.New("qdd remove --datos se corre en tu terminal: cada dato se borra con tu sí en ese momento. Una IA o un pedido no pueden")
	}
	var datos []quitar.Pieza
	for _, p := range quitar.Plan(e) {
		if p.Dato {
			datos = append(datos, p)
		}
	}
	if len(datos) == 0 {
		fmt.Fprintln(w, "[✓] No quedan datos tuyos de QDD en esta máquina.")
		return nil
	}
	fmt.Fprintln(w, "Tus datos (no se recuperan):")
	for _, p := range datos {
		fmt.Fprintf(w, "  • %s · %s\n", p.Nombre, pesoLegible(p.Bytes))
	}
	todos := preguntar(fmt.Sprintf("¿Borrar todos juntos (%d)? No se recuperan. Si no, te pregunto uno por uno", len(datos)))
	var errs []error
	for _, p := range datos {
		if !todos && !preguntar(fmt.Sprintf("¿Borrar «%s» (%s)? Se quita con: %s", p.Nombre, pesoLegible(p.Bytes), p.Quita)) {
			continue
		}
		r := quitar.QuitarDato(p, h)
		if r.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p.Nombre, r.Err))
			continue
		}
		fmt.Fprintf(w, "[✓] %s borrado.\n", p.Nombre)
	}
	return errors.Join(errs...)
}

// quitarLoInstalado muestra el plan, pide el sí y quita lo instalado. Los datos los lista y quedan.
func quitarLoInstalado(w io.Writer, e quitar.Entorno, h quitar.Herramientas, confirmar func(string) bool) error {
	plan := quitar.Plan(e)
	instaladas := 0
	for _, p := range plan {
		if !p.Dato {
			instaladas++
		}
	}
	if instaladas == 0 {
		fmt.Fprintln(w, "[✓] No queda nada instalado por QDD en esta máquina.")
		mostrarDatos(w, plan)
		return nil
	}
	if confirmar == nil {
		return errors.New("qdd remove lo corre la persona: en su terminal, o como pedido suyo en el panel (qdd consola pedir --de-persona -- qdd remove). Una IA no puede; qdd remove --plan sí")
	}
	mostrarPlanDeQuitar(w, plan)
	if !confirmar(fmt.Sprintf("¿Quitar lo instalado (%d piezas)? Tus datos quedan", instaladas)) {
		fmt.Fprintln(w, "[i] No se quitó nada.")
		return nil
	}
	var errs []error
	for _, r := range quitar.QuitarInstalado(plan, h) {
		for _, x := range r.Hecho {
			fmt.Fprintf(w, "[✓] %s\n", x)
		}
		if r.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", r.Pieza, r.Err))
		}
	}
	mostrarDatos(w, quitar.Plan(e))
	return errors.Join(errs...)
}

// mostrarDatos dice qué datos de la persona quedan y cómo se quita QDD del todo.
func mostrarDatos(w io.Writer, plan []quitar.Pieza) {
	var datos []string
	for _, p := range plan {
		if p.Dato {
			datos = append(datos, p.Nombre+" ("+pesoLegible(p.Bytes)+")")
		}
	}
	if len(datos) > 0 {
		fmt.Fprintf(w, "[i] Tus datos quedan: %s. qdd remove --plan dice dónde está cada uno.\n", strings.Join(datos, ", "))
	}
	fmt.Fprintln(w, "[i] Para terminar: npm uninstall -g qdd-framework (un programa no puede borrarse mientras corre).")
}

// entornoDeQuitar es esta máquina.
func entornoDeQuitar() (quitar.Entorno, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return quitar.Entorno{}, err
	}
	qddHome, err := blueprints.Home()
	if err != nil {
		return quitar.Entorno{}, err
	}
	return quitar.Entorno{SO: runtime.GOOS, Home: home, QDDHome: qddHome, QDDHomeFijado: strings.TrimSpace(os.Getenv(blueprints.HomeEnv)),
		ClaudeDir: consola.ClaudeDir(), TmpDir: os.TempDir(), LocalAppData: os.Getenv("LOCALAPPDATA")}, nil
}

// mostrarPlanDeQuitar escribe lo instalado y los datos, cada pieza con sus rutas y cómo se quita.
func mostrarPlanDeQuitar(w io.Writer, plan []quitar.Pieza) {
	if len(plan) == 0 {
		fmt.Fprintln(w, "[✓] QDD no dejó nada en esta máquina fuera de los proyectos.")
		return
	}
	for _, titulo := range []struct {
		dato  bool
		texto string
	}{{false, "Instalado (se vuelve a instalar sin perder nada):"}, {true, "Tus datos (no se recuperan):"}} {
		fmt.Fprintln(w, titulo.texto)
		for _, p := range plan {
			if p.Dato != titulo.dato {
				continue
			}
			fmt.Fprintf(w, "  • %s · %s · se quita con: %s\n", p.Nombre, pesoLegible(p.Bytes), p.Quita)
			for _, r := range p.Rutas {
				fmt.Fprintf(w, "      %s\n", r)
			}
		}
	}
	fmt.Fprintln(w, "El paquete de npm se quita con: npm uninstall -g qdd-framework. Nada dentro de tus proyectos es de qdd remove (eso es qdd undo init).")
}

// grupoQuitar resume el plan para doctor: una línea para lo instalado y otra para los datos.
func grupoQuitar(plan []quitar.Pieza) *CheckGroup {
	g := &CheckGroup{Name: grupoQuitarQDD}
	if len(plan) == 0 {
		return g
	}
	for _, clase := range []struct {
		dato   bool
		nombre string
	}{{false, "Instalado"}, {true, "Tus datos"}} {
		var nombres []string
		var bytes int64
		for _, p := range plan {
			if p.Dato == clase.dato {
				nombres = append(nombres, p.Nombre)
				bytes += p.Bytes
			}
		}
		detalle := fmt.Sprintf("%s · %s · el detalle con qdd remove --plan", strings.Join(nombres, ", "), pesoLegible(bytes))
		if len(nombres) == 0 {
			detalle = "nada"
		}
		g.Items = append(g.Items, &CheckItem{Name: clase.nombre, Success: true, Error: detalle})
	}
	return g
}

func buildQuitarChecks() *CheckGroup {
	e, err := entornoDeQuitar()
	if err != nil {
		return &CheckGroup{Name: grupoQuitarQDD}
	}
	return grupoQuitar(quitar.Plan(e))
}

// pesoLegible: 1234567 → «1,2 MB».
func pesoLegible(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	unidades := []string{"KB", "MB", "GB"}
	v := float64(b) / 1024
	i := 0
	for v >= 1024 && i < len(unidades)-1 {
		v /= 1024
		i++
	}
	return strings.Replace(fmt.Sprintf("%.1f %s", v, unidades[i]), ".", ",", 1)
}

func init() {
	removeCmd.Flags().BoolVar(&removePlan, "plan", false, "muestra lo que QDD dejó en la máquina, sin borrar nada")
	removeCmd.Flags().BoolVar(&removeDatos, "datos", false, "borra tus datos de QDD (colas, baúl, teléfono, historiales…), cada uno con tu sí en tu terminal")
	rootCmd.AddCommand(removeCmd)
}
