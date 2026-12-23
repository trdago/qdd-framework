package flujo

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Rule: Prohibido usar 'else'
// Ver en vivo la corrida de qdd-human sobre el nodo (fase 2 de MEJ-039). La IA anota cada paso con qdd flujo item avance;
// el avance vive en .qdd/working/flujos/<id>.vivo.json, fuera del YAML versionado (un paso no es un cambio del flujo),
// entra en la huella de la lista para que el panel redibuje y el nodo lo dibuja. La marca final de la prueba lo borra.

const (
	// VigenciaAvance: un avance sin noticias por más tiempo ya no se muestra como si corriera.
	VigenciaAvance = 10 * time.Minute
	maxPasoAvance  = 120
	marcaEnVivo    = "▶ "
)

// Avance es el paso en curso de una prueba de un nodo.
type Avance struct {
	Item    string `json:"item"`
	Paso    string `json:"paso"`
	Captura string `json:"captura,omitempty"`
	Cuando  string `json:"cuando"`
}

// AnotarAvance deja el paso en curso de la prueba item del nodo. Un nodo muestra una corrida a la vez: la última.
func AnotarAvance(root, id, nodo, item, paso, captura string, ahora time.Time) error {
	paso = limpiar(paso)
	if paso == "" {
		return fmt.Errorf("el paso va vacío: di qué está haciendo la prueba ahora")
	}
	if largo := len([]rune(paso)); largo > maxPasoAvance {
		return fmt.Errorf("el paso tiene %d caracteres: el tope es %d", largo, maxPasoAvance)
	}
	if captura != "" && !filepath.IsLocal(captura) {
		return fmt.Errorf("la captura %q tiene que ser una ruta dentro del proyecto", captura)
	}
	f, err := Cargar(root, id)
	if err != nil {
		return err
	}
	_, it, err := itemDe(&f, nodo, item)
	if err != nil {
		return err
	}
	if it.Tipo != ItemPrueba {
		return fmt.Errorf("el ítem %s de %q es %s: solo una prueba corre", item, nodo, it.Tipo)
	}
	avances := leerAvances(root, id)
	avances[nodo] = Avance{Item: item, Paso: paso, Captura: captura, Cuando: ahora.UTC().Format(time.RFC3339)}
	return guardarAvances(root, id, avances)
}

// TerminarAvance borra el paso en curso de la prueba item del nodo: la prueba ya se marcó. De mejor esfuerzo.
func TerminarAvance(root, id, nodo, item string) {
	avances := leerAvances(root, id)
	a, ok := avances[nodo]
	if !ok || (item != "" && a.Item != item) {
		return
	}
	delete(avances, nodo)
	_ = guardarAvances(root, id, avances)
}

// EnVivo da, por nodo, la línea que dibuja su paso en curso; uno sin noticias por más de VigenciaAvance lo dice.
func EnVivo(root, id string, ahora time.Time) map[string]string {
	lineas := map[string]string{}
	for nodo, a := range leerAvances(root, id) {
		cuando, err := time.Parse(time.RFC3339, a.Cuando)
		if err != nil {
			continue
		}
		lineas[nodo] = marcaEnVivo + a.Item + " " + a.Paso
		if ahora.Sub(cuando) > VigenciaAvance {
			lineas[nodo] = fmt.Sprintf("⏸ %s sin noticias desde %s: %s", a.Item, cuando.In(ahora.Location()).Format("15:04"), a.Paso)
		}
	}
	return lineas
}

func rutaAvances(root, id string) string {
	return filepath.Join(carpetaLocal(root), id+".vivo.json")
}

func leerAvances(root, id string) map[string]Avance {
	avances := map[string]Avance{}
	datos, err := os.ReadFile(rutaAvances(root, id))
	if err != nil {
		return avances
	}
	_ = json.Unmarshal(datos, &avances)
	return avances
}

func guardarAvances(root, id string, avances map[string]Avance) error {
	if len(avances) == 0 {
		err := os.Remove(rutaAvances(root, id))
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	datos, err := json.Marshal(avances)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(carpetaLocal(root), 0o755); err != nil {
		return err
	}
	return escribirAtomico(rutaAvances(root, id), datos)
}

// huellaConAvance suma el paso en curso a la huella: el panel redibuja cuando cambia.
func huellaConAvance(root, id, base string) string {
	datos, err := os.ReadFile(rutaAvances(root, id))
	if err != nil {
		return base
	}
	return huella([]byte(base + strings.TrimSpace(string(datos))))
}
