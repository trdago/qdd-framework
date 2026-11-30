package comprension

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Rule: Prohibido usar 'else'

// ErrNadaNuevo: el PR no trae nada nuevo y se integra como siempre, sin preguntas.
var ErrNadaNuevo = errors.New("el PR no trae nada nuevo (ni fichas nuevas o con otro objetivo, ni un título feat): se integra sin preguntas")

// Rechazo dice por qué un banco no sirve.
type Rechazo struct{ Motivos []string }

func (r *Rechazo) Error() string {
	return "las preguntas no sirven todavía:\n  - " + strings.Join(r.Motivos, "\n  - ")
}

// Registro es lo guardado de un PR. Vive en la carpeta central de QDD, fuera del repositorio: el panel y el relay no
// lo leen hasta que la persona responde (fase 2).
type Registro struct {
	Proyecto  string    `json:"proyecto"`
	Banco     Banco     `json:"banco"`
	Preparado time.Time `json:"preparado"`
}

// Preparar revisa el banco contra lo que trae el PR, lo baraja y lo guarda en <raiz>/comprension/<proyecto>/<pr>.json.
// Devuelve la ruta.
func Preparar(raiz, proyecto string, b Banco, n Novedad, r *rand.Rand, ahora time.Time) (string, error) {
	if b.PR <= 0 {
		return "", errors.New("falta el número del PR")
	}
	if !n.Nueva() {
		return "", ErrNadaNuevo
	}
	if motivos := Revisar(b, n); len(motivos) > 0 {
		return "", &Rechazo{Motivos: motivos}
	}
	dir := filepath.Join(raiz, "comprension", proyecto)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	datos, err := json.MarshalIndent(Registro{Proyecto: proyecto, Banco: Barajar(b, r), Preparado: ahora}, "", "  ")
	if err != nil {
		return "", err
	}
	ruta := filepath.Join(dir, strconv.Itoa(b.PR)+".json")
	return ruta, os.WriteFile(ruta, datos, 0o600)
}

// Listar devuelve los registros de un proyecto, del PR más reciente al más antiguo.
func Listar(raiz, proyecto string) ([]Registro, error) {
	archivos, err := filepath.Glob(filepath.Join(raiz, "comprension", proyecto, "*.json"))
	if err != nil {
		return nil, err
	}
	var registros []Registro
	for _, a := range archivos {
		datos, err := os.ReadFile(a)
		if err != nil {
			return nil, err
		}
		var r Registro
		if err := json.Unmarshal(datos, &r); err != nil {
			return nil, fmt.Errorf("%s: %w", a, err)
		}
		registros = append(registros, r)
	}
	sort.Slice(registros, func(i, j int) bool { return registros[i].Banco.PR > registros[j].Banco.PR })
	return registros, nil
}

// Resumen es una línea por PR, sin preguntas, alternativas ni correctas.
func Resumen(r Registro) string {
	negocio := 0
	for _, p := range r.Banco.Puntos {
		if p.Tipo == TipoNegocio {
			negocio++
		}
	}
	tecnicos := len(r.Banco.Puntos) - negocio
	return fmt.Sprintf("#%d · %d puntos (%d de negocio, %d %s) · preparado %s · sin responder",
		r.Banco.PR, len(r.Banco.Puntos), negocio, tecnicos, plural(tecnicos, "técnico", "técnicos"), r.Preparado.Local().Format("2006-01-02 15:04"))
}

func plural(n int, uno, varios string) string {
	if n == 1 {
		return uno
	}
	return varios
}

// ClaveProyecto nombra la carpeta de un proyecto: su nombre y 8 hexadecimales de su ruta, para que dos carpetas con
// el mismo nombre no se mezclen.
func ClaveProyecto(dirAbs string) string {
	suma := sha256.Sum256([]byte(filepath.Clean(dirAbs)))
	return filepath.Base(dirAbs) + "-" + hex.EncodeToString(suma[:4])
}
