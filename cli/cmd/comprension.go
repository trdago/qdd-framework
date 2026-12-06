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
	"github.com/qdd-framework/qdd/pkg/consola"
	"github.com/qdd-framework/qdd/pkg/gitenv"
	"github.com/qdd-framework/qdd/pkg/integration"
	"github.com/spf13/cobra"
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
invariantes, o un título feat), la persona responde una tarjeta: qué cambia (antes y ahora), para qué y la pregunta.

  qdd comprension preparar --pr N <archivo>   revisa y guarda las preguntas que escribió la IA («-» las lee de stdin)
  qdd comprension estado                      los PR de este proyecto con preguntas, sin mostrarlas`,
}

var comprensionPrepararCmd = &cobra.Command{
	Use:   "preparar --pr N <archivo>",
	Short: "Revisa y guarda las preguntas de un PR (YAML o JSON); corre en la rama del PR",
	Long: `El archivo trae el relato y una tarjeta (puntos, con un solo punto): tipo negocio, la ficha del PR de la que
habla, antes y ahora (qué cambia, con un ejemplo; hasta 160 y 200 caracteres), para_que (qué gana la persona, hasta
160) y dos preguntas (principal y reserva), sobre lo que la persona ve o hace: la respuesta está en «Qué cambia»; qdd
pone arriba «Qué espero de ti». La tarjeta se entiende sola en 3 meses: sin «hoy», «ayer» ni «en el chat», y sin
códigos (#N, FND-N, rutas, hashes) fuera de lo citado entre «» o ` + "``" + `; los códigos van en la evidencia.
Cada pregunta tiene texto (hasta 200), 4 alternativas, la correcta (0 a 3), su porqué, su evidencia (una invariante o decisión de una ficha, ficha#id, o una línea que el PR agregó o cambió, ruta:línea) y su
explicacion: el contexto en palabras simples que la persona abre con «Explícame» antes de responder (qué cambió, qué
significan los términos y por qué importa), sin nombrar la correcta.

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

// preguntasDelPedido prepara las preguntas del PR que integra un pedido, antes de dejarlo: si no sirven, el pedido no
// queda (RFC 0028, fase 2). Corre en la carpeta del pedido, que es la rama del PR.
func preguntasDelPedido(root, carpeta, comando string, datos []byte) (string, error) {
	n := consola.PRDeMerge(comando)
	if n == 0 {
		return "", errors.New("las preguntas van con un pedido que integra un PR (qdd consola mergear-pr N)")
	}
	dir := root
	if carpeta != "" {
		dir = carpeta
	}
	return prepararComprension(dir, datos, n, "", "")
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
	banco, err := comprension.LeerBanco(datos)
	if err != nil {
		return "", err
	}
	banco.PR = pr
	d, err := datosDelPR(root, pr, base, titulo)
	if err != nil {
		return "", err
	}
	novedad, err := comprension.Detectar(root, d.Base, "HEAD", d.Titulo)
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
	msg := fmt.Sprintf("[+] PR #%d: la tarjeta quedó lista para la persona, barajada, en %s.", pr, ruta)
	return msg + relatoAlPR(root, pr, d, banco.Relato), nil
}

// relatoAlPR deja el relato en la descripción del PR (lo eligió la persona): el contexto viaja con el código. Solo con
// un PR leído de GitHub; si no se puede, lo dice sin deshacer las preguntas.
func relatoAlPR(root string, pr int, d datosPR, r comprension.Relato) string {
	if !d.DeGitHub {
		return ""
	}
	if _, err := salidaDelPrograma(root, "gh", "pr", "edit", fmt.Sprint(pr), "--body", conRelato(d.Cuerpo, comprension.RelatoMarkdown(r))); err != nil {
		return fmt.Sprintf("\n[!] El relato no quedó en la descripción del PR: %v", err)
	}
	return "\n[+] El relato quedó en la descripción del PR."
}

const (
	marcaRelato    = "<!-- qdd:relato -->"
	finMarcaRelato = "<!-- /qdd:relato -->"
)

// conRelato pone el relato al inicio de la descripción, o reemplaza el que ya había, sin tocar el resto.
func conRelato(cuerpo, relato string) string {
	bloque := marcaRelato + "\n" + strings.TrimSpace(relato) + "\n" + finMarcaRelato
	i, j := strings.Index(cuerpo, marcaRelato), strings.Index(cuerpo, finMarcaRelato)
	if i >= 0 && j > i {
		return cuerpo[:i] + bloque + cuerpo[j+len(finMarcaRelato):]
	}
	if strings.TrimSpace(cuerpo) == "" {
		return bloque + "\n"
	}
	return bloque + "\n\n" + cuerpo
}

// datosPR es lo que hace falta del PR: base, título y, si se leyó de GitHub, su descripción.
type datosPR struct {
	Base, Titulo, Cuerpo string
	DeGitHub             bool
}

// datosDelPR completa lo que falte con gh, y entonces exige estar en el último commit del PR: lo que se pregunta es
// lo que se integra.
func datosDelPR(root string, pr int, base, titulo string) (datosPR, error) {
	if base != "" && titulo != "" {
		return datosPR{Base: base, Titulo: titulo}, nil
	}
	salida, err := salidaDelPrograma(root, "gh", "pr", "view", fmt.Sprint(pr), "--json", "title,body,baseRefName,headRefOid")
	if err != nil {
		return datosPR{}, fmt.Errorf("no se pudo leer el PR #%d con gh (o pasa --base y --titulo): %w", pr, err)
	}
	var datos struct {
		Title       string `json:"title"`
		Body        string `json:"body"`
		BaseRefName string `json:"baseRefName"`
		HeadRefOid  string `json:"headRefOid"`
	}
	if err := json.Unmarshal([]byte(salida), &datos); err != nil {
		return datosPR{}, fmt.Errorf("gh pr view %d: %w", pr, err)
	}
	head, err := salidaDelPrograma(root, "git", "rev-parse", "HEAD")
	if err != nil {
		return datosPR{}, err
	}
	if strings.TrimSpace(head) != datos.HeadRefOid {
		return datosPR{}, fmt.Errorf("HEAD (%.12s) no es el último commit del PR #%d (%.12s): corre esto en su rama, con todo subido", strings.TrimSpace(head), pr, datos.HeadRefOid)
	}
	d := datosPR{Base: base, Titulo: titulo, Cuerpo: datos.Body, DeGitHub: true}
	if d.Base == "" {
		d.Base = "origin/" + datos.BaseRefName
	}
	if d.Titulo == "" {
		d.Titulo = datos.Title
	}
	return d, nil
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
