package cmd

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/flujo"
	"github.com/spf13/cobra"
)

// Rule: Prohibido usar 'else'
// Imagen por nodo (propuesta de qdd-movile-42): qdd flujo imagen la pone, la muestra, la abre o la quita. El archivo se
// copia al proyecto; el nodo guarda solo su nombre (pkg/flujo/imagenes.go).

var (
	flujoImagenAbrir  bool
	flujoImagenQuitar bool
)

var flujoImagenCmd = &cobra.Command{
	Use:   "imagen <flujo> <nodo> [archivo]",
	Short: "Pone, muestra, abre (--abrir) o quita (--quitar) la imagen de un nodo",
	Long: "Con un archivo png, jpg, webp o gif lo copia a " + flujo.CarpetaImagenes + "/<flujo>/ como <nodo>.<tipo> y el panel\n" +
		"marca el nodo con 📷. Sin archivo dice dónde está; --abrir la abre con el visor del sistema y --quitar la saca.",
	Args: cobra.RangeArgs(2, 3),
	Run: func(cmd *cobra.Command, args []string) {
		if err := imagenDeNodo(cmd.OutOrStdout(), estadoRaiz(), args, flujoImagenAbrir, flujoImagenQuitar, consola.AbrirArchivo); err != nil {
			salirCon("%v", err)
		}
	},
}

func imagenDeNodo(w io.Writer, root string, args []string, abrir, quitar bool, abridor func(string, io.Writer) int) error {
	id, nodo := args[0], args[1]
	if len(args) == 3 && (abrir || quitar) {
		return errors.New("con un archivo, la imagen se pone: --abrir y --quitar van sin archivo")
	}
	if quitar {
		if err := flujo.QuitarImagen(root, id, nodo); err != nil {
			return err
		}
		fmt.Fprintf(w, "[+] El nodo %q quedó sin imagen.\n", nodo)
		return nil
	}
	if len(args) == 3 {
		if err := flujo.PonerImagen(root, id, nodo, args[2]); err != nil {
			return err
		}
	}
	ruta, err := rutaDeImagen(root, id, nodo)
	if err != nil {
		return err
	}
	if abrir {
		if abridor(ruta, w) != 0 {
			return errors.New("no se pudo abrir la imagen")
		}
		return nil
	}
	relativa, _ := filepath.Rel(root, ruta)
	fmt.Fprintf(w, "[+] Imagen del nodo %q: %s\n", nodo, relativa)
	return nil
}

func rutaDeImagen(root, id, nodo string) (string, error) {
	f, err := flujo.Cargar(root, id)
	if err != nil {
		return "", err
	}
	for _, n := range f.Nodos {
		if n.ID == nodo {
			return flujo.RutaDeImagen(root, id, n)
		}
	}
	return "", fmt.Errorf("el flujo %q no tiene el nodo %q", id, nodo)
}

func init() {
	flujoImagenCmd.Flags().BoolVar(&flujoImagenAbrir, "abrir", false, "abre la imagen con el visor del sistema")
	flujoImagenCmd.Flags().BoolVar(&flujoImagenQuitar, "quitar", false, "saca la imagen del nodo y borra su archivo")
	flujoCmd.AddCommand(flujoImagenCmd)
}
