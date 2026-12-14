package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/incidentes"
	"github.com/qdd-framework/qdd/pkg/mejoras"
	"github.com/qdd-framework/qdd/pkg/remoto/registro"
	"github.com/qdd-framework/qdd/pkg/reportes"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// Cola de mejoras (pkg/mejoras, pedido de la persona, 2026-11-03): las sesiones reportan, el ciclo determinista lo
// pasa a .qdd/project/cola_de_mejoras/ y al objetivo mejora-continua del tablero, 2 tareas abiertas como mucho. El mod
// qdd-tareas llama 'ciclo --si-toca' cada minuto (toca cada 10) y el botón del panel lo fuerza.

var (
	mejorasFuentes   = fuentesDeMejoras
	mejorasSiToca    bool
	mejorasJSON      bool
	mejorasTitulo    string
	mejorasDetalle   string
	mejorasAutor     string
	mejorasProyecto  string
	mejorasEtiquetas []string
)

var mejorasCmd = &cobra.Command{
	Use:   "mejoras",
	Short: "La cola de mejoras del proyecto (reportar | ciclo | lista)",
	Long: `La cola_de_mejoras recoge lo que reportan las sesiones de Claude Code y los issues de GitHub (de quien tiene
acceso al repositorio, o con la etiqueta «mejora»), y mantiene en el tablero el objetivo mejora-continua con una tarea
por mejora, 2 abiertas como mucho. Es determinista: solo lo que ya es tarea pasa a la IA.

  qdd mejoras reportar --titulo … [--detalle …] [--autor …] [--proyecto <ruta|nombre>] [--etiqueta bug]
  qdd mejoras ciclo [--si-toca] [--json]     recibe, sigue las tareas y entrega (--si-toca: solo cada 10 min)
  qdd mejoras lista [--proyecto …] [--json]  la cola y en qué está cada mejora (la de otro, para seguir lo pedido)
  qdd mejoras admitir <MEJ-NNN>              admite un reporte del relay (lo confirma la persona)
  qdd mejoras arreglada <MEJ-NNN> --en <versión> --como "…"   un reporte del relay arreglado fuera del ciclo

Quien reporta valida (MEJ-087): un reporte del relay arreglado queda «arreglada», no hecha. Se cierra cuando
quien lo reportó manda 'qdd reportar --verifique REP-N --evidencia …' y la persona lo admite; si sigue fallando,
vuelve a la cola el mismo reporte con la evidencia nueva.

En el repositorio de QDD, el ciclo lee además los reportes que llegan al relay con 'qdd reportar'. Esos entran
por_admitir: la persona los admite con el pedido 📮 del panel, como la etiqueta «mejora» de un issue.`,
}

var mejorasAdmitirCmd = &cobra.Command{
	Use: "admitir <MEJ-NNN>", Short: "Admite a la cola un reporte del relay: corre desde el pedido 📮 que la persona confirmó, o en su terminal", Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		root := estadoRaiz()
		confirmado := func(pedido, comando string) bool { return consola.PedidoConfirmado(root, pedido, comando, time.Now()) }
		if err := autorizarAdmision(args[0], os.Getenv(consola.VarPedido), preguntaDeTerminal(), confirmado); err != nil {
			salirCon("%v", err)
		}
		verificacion := esVerificacion(root, args[0])
		if err := mejoras.Admitir(root, args[0], time.Now()); err != nil {
			salirCon("%v", err)
		}
		if verificacion {
			fmt.Printf("[+] %s era la verificación de quien reportó: quedó aplicada al reporte que nombra ('qdd mejoras lista').\n", args[0])
			return
		}
		fmt.Printf("[+] %s admitida: el próximo ciclo la entrega en su turno.\n", args[0])
	},
}

var (
	mejorasArregladaEn   string
	mejorasArregladaComo string
)

var mejorasArregladaCmd = &cobra.Command{
	Use: "arreglada <MEJ-NNN> --en <versión> --como \"qué cambió\"", Short: "Marca arreglado un reporte admitido que se arregló fuera del ciclo: espera la verificación de quien lo reportó (MEJ-087)", Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if strings.TrimSpace(mejorasArregladaEn) == "" || strings.TrimSpace(mejorasArregladaComo) == "" {
			salirCon("di en qué versión salió y qué cambió: --en 2.10.0-rc.91 --como \"…\"")
		}
		if err := mejoras.Arreglar(estadoRaiz(), args[0], mejorasArregladaEn, mejorasArregladaComo, time.Now()); err != nil {
			salirCon("%v", err)
		}
		fmt.Printf("[+] %s arreglada en %s: se cierra cuando quien lo reportó lo verifique.\n", args[0], mejorasArregladaEn)
	},
}

// esVerificacion: la mejora es una verificación de quien reportó (MEJ-087), no un reporte nuevo.
func esVerificacion(root, id string) bool {
	cola, _ := mejoras.Lista(root)
	for _, m := range cola {
		if m.ID != id {
			continue
		}
		_, _, _, ok := mejoras.VerificacionDe(m.Titulo)
		return ok
	}
	return false
}

// autorizarAdmision: un reporte del relay lo admite la persona, con el pedido 📮 que confirmó o con su «sí» en la
// terminal; nunca una IA por su cuenta.
func autorizarAdmision(id, pedido string, preguntar func(string) bool, confirmado func(pedido, comando string) bool) error {
	if pedido != "" && confirmado(pedido, mejoras.ComandoAdmitir(id)) {
		return nil
	}
	if pedido == "" && preguntar != nil && preguntar("¿Admitir "+id+" en la cola de mejoras?") {
		return nil
	}
	return fmt.Errorf("un reporte del relay lo admite la persona: con «s  Sí» en el pedido 📮 del panel, o en su terminal")
}

// fuentesDeMejoras: GitHub y, en el repositorio de QDD, el relay de reportes.
func fuentesDeMejoras() mejoras.Fuentes {
	f := mejoras.FuentesReales()
	f.Relay = reportesDelRelay
	return f
}

// relayAplica: solo el repositorio de QDD (o el que dice QDD_INCIDENTES_REPO) lee los reportes del relay.
func relayAplica(repo string, ok bool) bool {
	return ok && repo == incidentes.Repo()
}

func reportesDelRelay(root, desde string) ([]mejoras.ReporteRelay, error) {
	if !relayAplica(mejoras.RepoDeProyecto(root)) {
		return nil, mejoras.ErrSinRelay
	}
	ctx, cancel := context.WithTimeout(context.Background(), mejoras.TopeGitHub)
	defer cancel()
	cfg, err := relayDeReportes(ctx)
	if err != nil {
		return nil, err
	}
	lote, err := reportes.Leer(ctx, cfg, desde, time.Now())
	out := make([]mejoras.ReporteRelay, 0, len(lote))
	for _, r := range lote {
		out = append(out, mejoras.ReporteRelay{ID: r.ID, Tipo: r.Tipo, Titulo: r.Titulo, Detalle: r.Detalle, Version: r.Version, SO: r.SO, Llego: r.Llego})
	}
	return out, err
}

var mejorasReportarCmd = &cobra.Command{
	Use: "reportar --titulo <texto>", Short: "Deja un reporte en la cola de mejoras de un proyecto", Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		os.Exit(mejorasReportar(estadoRaiz(), mejorasProyecto, mejoras.Reporte{Titulo: mejorasTitulo, Detalle: mejorasDetalle, Autor: mejorasAutor, Etiquetas: mejorasEtiquetas}, os.Stdout, os.Stderr))
	},
}

var mejorasCicloCmd = &cobra.Command{
	Use: "ciclo", Short: "Corre el ciclo de la cola de mejoras: recibir, seguir las tareas y entregar", Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		os.Exit(mejorasCiclo(estadoRaiz(), mejorasSiToca, mejorasJSON, time.Now(), os.Stdout, os.Stderr))
	},
}

var mejorasListaCmd = &cobra.Command{
	Use: "lista", Short: "La cola de mejoras y en qué está cada una", Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		os.Exit(mejorasListaDe(estadoRaiz(), mejorasProyecto, mejorasJSON, os.Stdout, os.Stderr))
	},
}

func init() {
	f := mejorasReportarCmd.Flags()
	f.StringVar(&mejorasTitulo, "titulo", "", "qué hay que mejorar, en una línea (es lo que se lee en el tablero)")
	f.StringVar(&mejorasDetalle, "detalle", "", "qué pasó, cómo reproducirlo y qué se espera")
	f.StringVar(&mejorasAutor, "autor", "", "quién lo reporta (p. ej. la sesión de otro proyecto)")
	f.StringVar(&mejorasProyecto, "proyecto", "", "el proyecto que la recibe: su ruta o su nombre en el registro (por defecto, este)")
	f.StringSliceVar(&mejorasEtiquetas, "etiqueta", nil, "bug, seguridad…: las urgentes van primero")
	mejorasCicloCmd.Flags().BoolVar(&mejorasSiToca, "si-toca", false, "solo si pasaron 10 min desde el último ciclo")
	mejorasCicloCmd.Flags().BoolVar(&mejorasJSON, "json", false, "salida JSON")
	mejorasListaCmd.Flags().BoolVar(&mejorasJSON, "json", false, "salida JSON")
	mejorasListaCmd.Flags().StringVar(&mejorasProyecto, "proyecto", "", "la cola de otro proyecto: su ruta o su nombre en el registro (para seguir lo que le pediste)")
	mejorasArregladaCmd.Flags().StringVar(&mejorasArregladaEn, "en", "", "la versión en que salió el arreglo")
	mejorasArregladaCmd.Flags().StringVar(&mejorasArregladaComo, "como", "", "qué cambió, en una línea")
	mejorasCmd.AddCommand(mejorasReportarCmd, mejorasCicloCmd, mejorasListaCmd, mejorasAdmitirCmd, mejorasArregladaCmd)
	rootCmd.AddCommand(mejorasCmd)
}

func mejorasReportar(aqui, proyecto string, r mejoras.Reporte, salida, errores io.Writer) int {
	root, err := proyectoQueRecibe(aqui, proyecto)
	if err != nil {
		fmt.Fprintf(errores, "[!] %v\n", err)
		return 1
	}
	if err := mejoras.Reportar(root, r, time.Now()); err != nil {
		fmt.Fprintf(errores, "[!] %v\n", err)
		return 1
	}
	fmt.Fprintf(salida, "[+] Reporte en la cola de mejoras de %s: lo recibe su próximo ciclo (cada 10 min, o «Ciclo de mejoras» en su panel).\n", filepath.Base(root))
	if proyecto = strings.TrimSpace(proyecto); proyecto != "" {
		fmt.Fprintf(salida, "[i] Síguelo desde aquí: qdd mejoras lista --proyecto %s\n", proyecto)
	}
	return 0
}

// proyectoQueRecibe: sin --proyecto, este; con una ruta, esa; si no, el proyecto del registro con ese nombre (la
// carpeta) o esa clave.
func proyectoQueRecibe(aqui, proyecto string) (string, error) {
	proyecto = strings.TrimSpace(proyecto)
	if proyecto == "" {
		return aqui, nil
	}
	if info, err := os.Stat(proyecto); err == nil && info.IsDir() {
		return filepath.Abs(proyecto)
	}
	reg, err := registro.Leer()
	if err != nil {
		return "", err
	}
	var nombres []string
	for _, p := range reg.Proyectos {
		if filepath.Base(p.Ruta) == proyecto || p.Clave == proyecto {
			return p.Ruta, nil
		}
		nombres = append(nombres, filepath.Base(p.Ruta))
	}
	return "", fmt.Errorf("no hay un proyecto «%s» en esta máquina; los registrados: %s", proyecto, strings.Join(nombres, ", "))
}

func mejorasCiclo(root string, siToca, comoJSON bool, now time.Time, salida, errores io.Writer) int {
	if siToca && !mejoras.TocaCiclo(root, now) {
		return 0
	}
	r, err := mejoras.Ciclo(root, mejorasFuentes(), now)
	if err != nil {
		fmt.Fprintf(errores, "[!] %v\n", err)
		return 1
	}
	if comoJSON {
		json.NewEncoder(salida).Encode(r)
		return 0
	}
	fmt.Fprintf(salida, "[+] Ciclo de mejoras: %d nuevas, %d a tareas, %d hechas, %d en cola.\n", len(r.Nuevas), len(r.Tareas), len(r.Hechas), r.EnCola)
	for _, a := range r.Avisos {
		fmt.Fprintf(salida, "[i] %s\n", a)
	}
	return 0
}

// mejorasListaDe: la cola de este proyecto o, con --proyecto, la de otro, para seguir lo que se le pidió (MEJ-071).
func mejorasListaDe(aqui, proyecto string, comoJSON bool, salida, errores io.Writer) int {
	root, err := proyectoQueRecibe(aqui, proyecto)
	if err != nil {
		fmt.Fprintf(errores, "[!] %v\n", err)
		return 1
	}
	return mejorasLista(root, comoJSON, salida, errores)
}

func mejorasLista(root string, comoJSON bool, salida, errores io.Writer) int {
	cola, err := mejoras.Lista(root)
	if err != nil {
		fmt.Fprintf(errores, "[!] %v\n", err)
		return 1
	}
	entrada, err := mejoras.Entrada(root)
	if err != nil {
		fmt.Fprintf(errores, "[!] %v\n", err)
		return 1
	}
	if comoJSON {
		if cola == nil {
			cola = []mejoras.Mejora{}
		}
		json.NewEncoder(salida).Encode(cola)
		return 0
	}
	for _, r := range entrada {
		fmt.Fprintf(salida, "—        esperando  %s  (de %s; entra a la cola en el próximo ciclo)\n", r.Titulo, r.Autor)
	}
	if len(cola)+len(entrada) == 0 {
		fmt.Fprintln(salida, "[i] La cola de mejoras está vacía.")
		return 0
	}
	for _, m := range cola {
		fmt.Fprintf(salida, "%s  %-10s %s  (%s)\n", m.ID, m.Estado, m.Titulo, m.Ref)
	}
	return 0
}
