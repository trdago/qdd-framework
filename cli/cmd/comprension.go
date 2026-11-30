package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/qdd-framework/qdd/pkg/blueprints"
	"github.com/qdd-framework/qdd/pkg/comprension"
	"github.com/qdd-framework/qdd/pkg/gitenv"
	"github.com/qdd-framework/qdd/pkg/integration"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// Rule: Prohibido usar 'else'
// qdd comprension (RFC 0028, fase 1): antes de integrar un PR que trae algo nuevo, la IA deja las preguntas socráticas
// que la persona responde para mostrar que entendió lo que se construyó, de negocio y técnico.

var (
	comprensionPR     int
	comprensionBase   string
	comprensionTitulo string
)

var comprensionCmd = &cobra.Command{
	Use:   "comprension",
	Short: "Preguntas para la persona antes de integrar algo nuevo (RFC 0028)",
	Long: `Antes de integrar a main un PR que trae algo nuevo (una ficha nueva, una ficha con otro objetivo, decisiones o
invariantes, o un título feat), la persona responde de 3 a 5 puntos de alternativas sobre lo que se construyó.

  qdd comprension preparar --pr N <archivo>   revisa y guarda las preguntas que escribió la IA («-» las lee de stdin)
  qdd comprension estado                      los PR de este proyecto con preguntas, sin mostrarlas`,
}

var comprensionPrepararCmd = &cobra.Command{
	Use:   "preparar --pr N <archivo>",
	Short: "Revisa y guarda las preguntas de un PR (YAML o JSON); corre en la rama del PR",
	Long: `El archivo trae los puntos del PR: cada uno con su tipo (negocio o tecnico), la ficha de la que habla y dos
preguntas (principal y reserva). Cada pregunta tiene texto, 4 alternativas, la correcta (0 a 3), su porqué y su
evidencia: una invariante o decisión de una ficha (ficha#id) o una línea que el PR agregó o cambió (ruta:línea).

Sin --base y --titulo, los lee del PR con gh y comprueba que HEAD sea su último commit. QDD baraja las alternativas y
lo guarda en su carpeta central, fuera del repositorio. Sale con 1 si las preguntas no sirven, con cada motivo.`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		datos, err := leerArchivoOStdin(args[0], os.Stdin)
		if err != nil {
			salirCon("%v", err)
		}
		cwd, _ := os.Getwd()
		msg, err := prepararComprension(integration.FindProjectRoot(cwd), datos, comprensionPR, comprensionBase, comprensionTitulo)
		if err != nil {
			salirCon("%v", err)
		}
		fmt.Println(msg)
	},
}

var comprensionEstadoCmd = &cobra.Command{
	Use:   "estado",
	Short: "Los PR de este proyecto con preguntas preparadas, sin mostrar las preguntas",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		cwd, _ := os.Getwd()
		texto, err := estadoComprension(integration.FindProjectRoot(cwd))
		if err != nil {
			salirCon("%v", err)
		}
		fmt.Println(texto)
	},
}

func init() {
	comprensionPrepararCmd.Flags().IntVar(&comprensionPR, "pr", 0, "número del PR")
	comprensionPrepararCmd.Flags().StringVar(&comprensionBase, "base", "", "rama o commit base (sin ella, la del PR en GitHub)")
	comprensionPrepararCmd.Flags().StringVar(&comprensionTitulo, "titulo", "", "título del PR (sin él, el de GitHub)")
	comprensionCmd.AddCommand(comprensionPrepararCmd, comprensionEstadoCmd)
	rootCmd.AddCommand(comprensionCmd)
}

func leerArchivoOStdin(ruta string, stdin io.Reader) ([]byte, error) {
	if ruta == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(ruta)
}

// prepararComprension lee el banco, ve qué trae el PR y lo guarda. La fase 2 lo llama también desde el pedido de merge.
func prepararComprension(root string, datos []byte, pr int, base, titulo string) (string, error) {
	if pr <= 0 {
		return "", errors.New("falta --pr con el número del PR")
	}
	var banco comprension.Banco
	if err := yaml.Unmarshal(datos, &banco); err != nil {
		return "", fmt.Errorf("las preguntas no son YAML ni JSON válido: %w", err)
	}
	banco.PR = pr
	base, titulo, err := baseYTituloDelPR(root, pr, base, titulo)
	if err != nil {
		return "", err
	}
	novedad, err := comprension.Detectar(root, base, "HEAD", titulo)
	if err != nil {
		return "", err
	}
	home, err := blueprints.Home()
	if err != nil {
		return "", err
	}
	ruta, err := comprension.Preparar(home, comprension.ClaveDelRepositorio(root), banco, novedad, rand.New(rand.NewSource(time.Now().UnixNano())), time.Now())
	if errors.Is(err, comprension.ErrNadaNuevo) {
		return fmt.Sprintf("[i] PR #%d: %v.", pr, err), nil
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("[+] PR #%d: %d puntos listos para la persona, barajados, en %s.", pr, len(banco.Puntos), ruta), nil
}

// baseYTituloDelPR completa lo que falte con gh, y entonces exige estar en el último commit del PR: lo que se pregunta
// es lo que se integra.
func baseYTituloDelPR(root string, pr int, base, titulo string) (string, string, error) {
	if base != "" && titulo != "" {
		return base, titulo, nil
	}
	salida, err := salidaDelPrograma(root, "gh", "pr", "view", fmt.Sprint(pr), "--json", "title,baseRefName,headRefOid")
	if err != nil {
		return "", "", fmt.Errorf("no se pudo leer el PR #%d con gh (o pasa --base y --titulo): %w", pr, err)
	}
	var datos struct {
		Title       string `json:"title"`
		BaseRefName string `json:"baseRefName"`
		HeadRefOid  string `json:"headRefOid"`
	}
	if err := json.Unmarshal([]byte(salida), &datos); err != nil {
		return "", "", fmt.Errorf("gh pr view %d: %w", pr, err)
	}
	head, err := salidaDelPrograma(root, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(head) != datos.HeadRefOid {
		return "", "", fmt.Errorf("HEAD (%.12s) no es el último commit del PR #%d (%.12s): corre esto en su rama, con todo subido", strings.TrimSpace(head), pr, datos.HeadRefOid)
	}
	if base == "" {
		base = "origin/" + datos.BaseRefName
	}
	if titulo == "" {
		titulo = datos.Title
	}
	return base, titulo, nil
}

func salidaDelPrograma(dir, programa string, args ...string) (string, error) {
	cmd := exec.Command(programa, args...)
	cmd.Dir = dir
	cmd.Env = gitenv.Limpio(os.Environ())
	out, err := cmd.Output()
	if ee, ok := err.(*exec.ExitError); ok {
		return "", fmt.Errorf("%s: %s", programa, strings.TrimSpace(string(ee.Stderr)))
	}
	return string(out), err
}

func estadoComprension(root string) (string, error) {
	home, err := blueprints.Home()
	if err != nil {
		return "", err
	}
	registros, err := comprension.Listar(home, comprension.ClaveDelRepositorio(root))
	if err != nil {
		return "", err
	}
	if len(registros) == 0 {
		return "[i] Ningún PR de este proyecto tiene preguntas preparadas.", nil
	}
	lineas := make([]string, 0, len(registros))
	for _, r := range registros {
		lineas = append(lineas, "  "+comprension.Resumen(r))
	}
	return "Preguntas antes de integrar (RFC 0028):\n" + strings.Join(lineas, "\n"), nil
}
