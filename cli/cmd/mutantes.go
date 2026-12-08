package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/qdd-framework/qdd/pkg/modules"
	"github.com/qdd-framework/qdd/pkg/mutantes"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// RFC 0031, fase 1: mete errores pequeños en las líneas que cambiaron y mira si las pruebas los atrapan. No usa IA ni
// gasta uso; deja cada archivo como estaba.

type opcionesMutantes struct {
	base, comando string
	rutas         []string
	max           int
	tope          time.Duration
	json          bool
}

var mutantesOpc opcionesMutantes

var mutantesCmd = &cobra.Command{
	Use:   "mutantes [rutas...]",
	Short: "Mete errores pequeños en las líneas que cambiaron y dice cuáles no atrapan las pruebas (RFC 0031)",
	Long: "Por cada línea de código que cambió desde --base (HEAD: lo que no está commiteado), cambia un operador\n" +
		"(< por <=, == por !=, + por -, true por false, && por ||) o suma 1 a un número, corre las pruebas de la ficha\n" +
		"del archivo (o --comando) y vuelve a dejar el archivo como estaba. Un mutante que sobrevive es una línea que\n" +
		"las pruebas no protegen. Antes corre las pruebas sin mutantes: si ya fallan, no mide nada.",
	Run: func(cmd *cobra.Command, args []string) {
		ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer parar()
		cwd, err := os.Getwd()
		if err != nil {
			salirCon("%v", err)
		}
		mutantesOpc.rutas = args
		if err := mutantesEn(ctx, cmd.OutOrStdout(), cwd, mutantesOpc); err != nil {
			salirCon("%v", err)
		}
	},
}

func mutantesEn(ctx context.Context, w io.Writer, cwd string, o opcionesMutantes) error {
	root, err := raizGit(cwd)
	if err != nil {
		return err
	}
	todos, err := mutantes.DelCambio(root, o.base, o.rutas)
	if err != nil {
		return err
	}
	desde := o.base
	if desde == "" {
		desde = "HEAD"
	}
	if len(todos) == 0 {
		fmt.Fprintf(w, "Nada que mutar: ninguna línea de código cambió desde %s.\n", desde)
		return nil
	}
	elegidos := mutantes.Elegir(todos, o.max)
	inf, err := mutantes.Correr(ctx, root, elegidos, comandoDeFicha(root, o.comando), o.tope)
	if err != nil {
		return err
	}
	if o.json {
		return json.NewEncoder(w).Encode(inf)
	}
	escribirInforme(w, inf, len(todos), desde)
	return nil
}

func raizGit(cwd string) (string, error) {
	c := exec.Command("git", "rev-parse", "--show-toplevel")
	c.Dir = cwd
	out, err := c.Output()
	if err != nil {
		return "", errors.New("qdd mutantes necesita un repositorio git: mide las líneas que cambiaron")
	}
	return strings.TrimSpace(string(out)), nil
}

// comandoDeFicha: --comando si viene; si no, las pruebas de la primera ficha que cubre el archivo.
func comandoDeFicha(root, comando string) func(string) string {
	if comando != "" {
		return func(string) string { return comando }
	}
	mods, _ := modules.Load(root)
	return func(archivo string) string {
		for _, m := range modules.Covering(mods, filepath.ToSlash(archivo)) {
			if len(m.Pruebas.Comandos) > 0 {
				return strings.Join(m.Pruebas.Comandos, " && ")
			}
		}
		return ""
	}
}

func escribirInforme(w io.Writer, inf mutantes.Informe, total int, desde string) {
	fmt.Fprintf(w, "qdd mutantes: %d mutante(s) de %d posibles en las líneas que cambiaron desde %s\n", len(inf.Resultados), total, desde)
	fmt.Fprintf(w, "  atrapados %d · sobrevivieron %d · no compilan %d · sin pruebas %d", inf.Atrapados, inf.Sobrevivieron, inf.NoCompilan, inf.SinPruebas)
	if inf.Puntaje >= 0 {
		fmt.Fprintf(w, " → puntaje %d %%", inf.Puntaje)
	}
	fmt.Fprintln(w)
	escribirGrupo(w, inf, mutantes.Sobrevivio, "Sobrevivieron (las pruebas no ven estas líneas):")
	escribirGrupo(w, inf, mutantes.SinPruebas, "Sin comando de pruebas (ni ficha con pruebas ni --comando):")
}

func escribirGrupo(w io.Writer, inf mutantes.Informe, estado, titulo string) {
	primero := true
	for _, r := range inf.Resultados {
		if r.Estado != estado {
			continue
		}
		if primero {
			fmt.Fprintln(w, titulo)
			primero = false
		}
		fmt.Fprintf(w, "  %s:%d  «%s» → «%s»", r.Archivo, r.Linea, strings.TrimSpace(r.Antes), strings.TrimSpace(r.Despues))
		if r.Comando != "" {
			fmt.Fprintf(w, "  (%s)", r.Comando)
		}
		fmt.Fprintln(w)
	}
}

func init() {
	f := mutantesCmd.Flags()
	f.StringVar(&mutantesOpc.base, "base", "", "desde dónde se miden los cambios (por omisión HEAD: lo no commiteado)")
	f.StringVar(&mutantesOpc.comando, "comando", "", "comando de pruebas para todos los archivos, en vez del de su ficha")
	f.IntVar(&mutantesOpc.max, "max", 20, "cuántos mutantes como mucho, repartidos parejo (0: todos)")
	f.DurationVar(&mutantesOpc.tope, "tope", 0, "tiempo de cada corrida (por omisión tres veces lo que tardan sin mutantes, mínimo 10 s)")
	f.BoolVar(&mutantesOpc.json, "json", false, "el informe en JSON")
	rootCmd.AddCommand(mutantesCmd)
}
