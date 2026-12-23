package cmd

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/flujo"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// MEJ-040: la evidencia de la última corrida de una prueba se mira desde el nodo. Las capturas quedan en la carpeta del
// run que cita la marca (pkg/flujo/evidencia.go); este comando dice dónde están y, con --abrir, las abre.

var flujoItemEvidenciaAbrir bool

var flujoItemEvidenciaCmd = &cobra.Command{
	Use:   "evidencia <flujo> <nodo> <item>",
	Short: "Dice dónde está la evidencia de la última corrida de una prueba y sus capturas; --abrir la abre",
	Long: "La evidencia es la carpeta o el archivo del proyecto que cita la marca (--evidencia de qdd flujo item marcar).\n" +
		"Lista sus capturas (png, jpg, webp, gif) en orden de paso; --abrir la abre con el visor del sistema. Una marca\n" +
		"«a mano» o con un commit no tiene carpeta que abrir.",
	Args: cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		if err := evidenciaDeItem(cmd.OutOrStdout(), estadoRaiz(), args, flujoItemEvidenciaAbrir, consola.AbrirArchivo); err != nil {
			salirCon("%v", err)
		}
	},
}

func evidenciaDeItem(w io.Writer, root string, args []string, abrir bool, abridor func(string, io.Writer) int) error {
	it, err := itemDeFlujo(root, args[0], args[1], args[2])
	if err != nil {
		return err
	}
	ruta, capturas, err := flujo.EvidenciaDe(root, it)
	if err != nil {
		return err
	}
	if abrir {
		if abridor(ruta, w) != 0 {
			return errors.New("no se pudo abrir la evidencia")
		}
		return nil
	}
	relativa, _ := filepath.Rel(root, ruta)
	fmt.Fprintf(w, "[+] Evidencia de %s en %q: %s · %d capturas\n", it.ID, args[1], filepath.ToSlash(relativa), len(capturas))
	if len(capturas) > 0 {
		fmt.Fprintln(w, "    "+strings.Join(capturas, ", "))
	}
	return nil
}

func itemDeFlujo(root, id, nodo, item string) (flujo.Item, error) {
	f, err := flujo.Cargar(root, id)
	if err != nil {
		return flujo.Item{}, err
	}
	for _, n := range f.Nodos {
		if n.ID != nodo {
			continue
		}
		for _, it := range n.Items {
			if it.ID == item {
				return it, nil
			}
		}
		return flujo.Item{}, fmt.Errorf("el nodo %q no tiene un ítem %q", nodo, item)
	}
	return flujo.Item{}, fmt.Errorf("el flujo %q no tiene el nodo %q", id, nodo)
}

func init() {
	flujoItemEvidenciaCmd.Flags().BoolVar(&flujoItemEvidenciaAbrir, "abrir", false, "abre la evidencia con el visor del sistema")
	flujoItemCmd.AddCommand(flujoItemEvidenciaCmd)
}
