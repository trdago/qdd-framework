package audit

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/qdd-framework/qdd/pkg/arquitectura"
	"github.com/qdd-framework/qdd/pkg/modules"
)

// Rule: Prohibido usar 'else'
// Clean Architecture y hexagonal (RFC 0033; la persona, 2026-12-08). Bloquean con la política arquitectura_limpia,
// encendida aunque policies.yaml no la nombre; con false, recomiendan:
//   - ARQ-01-DEPENDENCIA-HACIA-AFUERA: una capa importa otra más externa del mismo módulo.
//   - ARQ-02-DOMINIO-CON-INFRAESTRUCTURA: el dominio o la aplicación importan base de datos, HTTP, disco o entorno.
//   - ARQ-03-MODULO-SIN-CAPAS: una ficha nueva con código no declara sus capas.
// ARQ-01 y ARQ-02 miran solo las capas que declara la ficha, nunca nombres de carpeta (medición previa del RFC).

// capasInternas son los nombres de capa que no tocan infraestructura (ARQ-02).
var capasInternas = map[string]bool{"dominio": true, "domain": true, "aplicacion": true, "aplicación": true, "application": true,
	"casos_de_uso": true, "casos-de-uso": true, "usecases": true, "use_cases": true, "entidades": true, "entities": true}

// RunArquitecturaCheck revisa las capas de cada ficha. exigir es la política arquitectura_limpia.
func RunArquitecturaCheck(cwd string, exigir bool) []Violation {
	mods, _ := modules.Load(cwd)
	var out []Violation
	for _, m := range mods {
		out = append(out, revisarCapas(cwd, m)...)
		out = append(out, fichaNuevaSinCapas(cwd, m)...)
	}
	for i := range out {
		out[i].Recomendacion = !exigir
	}
	return out
}

func revisarCapas(cwd string, m modules.Module) []Violation {
	var out []Violation
	for i, capa := range m.ObjetivoTecnologico.Capas {
		for _, archivo := range archivosDeCapa(cwd, capa) {
			out = append(out, revisarArchivo(cwd, m, i, archivo)...)
		}
	}
	return out
}

func revisarArchivo(cwd string, m modules.Module, capa int, archivo string) []Violation {
	datos, err := os.ReadFile(filepath.Join(cwd, archivo))
	if err != nil {
		return nil
	}
	nombre := m.ObjetivoTecnologico.Capas[capa].Nombre
	var out []Violation
	for _, imp := range arquitectura.Importaciones(archivo, string(datos)) {
		if capasInternas[strings.ToLower(nombre)] && arquitectura.EsInfraestructura(archivo, imp.Destino) {
			out = append(out, Violation{Category: "ARQUITECTURA", RuleID: "ARQ-02-DOMINIO-CON-INFRAESTRUCTURA", File: archivo, Line: imp.Linea, Description: fmt.Sprintf(
				"«%s» está en la capa %s de %s e importa «%s», que es infraestructura (base de datos, HTTP, disco o entorno). Define un puerto (una interfaz) en la capa interna y deja la implementación en un adaptador.",
				archivo, nombre, m.ID, imp.Destino)})
			continue
		}
		destino, ok := arquitectura.Resolver(cwd, archivo, imp.Destino)
		if !ok {
			continue
		}
		if otra := m.CapaDe(destino); otra > capa {
			out = append(out, Violation{Category: "ARQUITECTURA", RuleID: "ARQ-01-DEPENDENCIA-HACIA-AFUERA", File: archivo, Line: imp.Linea, Description: fmt.Sprintf(
				"«%s» está en la capa %s de %s e importa «%s», de la capa %s, que está más afuera. Una capa solo importa las de más adentro: declara adentro la interfaz que necesitas y que %s la implemente.",
				archivo, nombre, m.ID, imp.Destino, m.ObjetivoTecnologico.Capas[otra].Nombre, m.ObjetivoTecnologico.Capas[otra].Nombre)})
		}
	}
	return out
}

// archivosDeCapa son los archivos de código de la capa (sin pruebas), relativos a cwd.
func archivosDeCapa(cwd string, capa modules.Capa) []string {
	var out []string
	for _, r := range capa.Rutas {
		filepath.WalkDir(filepath.Join(cwd, r), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || arquitectura.LenguajeDe(p) == "" || modules.EsArchivoDePruebas(p) {
				return nil
			}
			rel, _ := filepath.Rel(cwd, p)
			out = append(out, filepath.ToSlash(rel))
			return nil
		})
	}
	return out
}

// fichaNuevaSinCapas: solo una ficha que el cambio agrega (no está en HEAD), para que un proyecto existente no se
// llene de bloqueos de golpe.
func fichaNuevaSinCapas(cwd string, m modules.Module) []Violation {
	if len(m.ObjetivoTecnologico.Capas) > 0 || m.File == "" {
		return nil
	}
	rel, _ := filepath.Rel(cwd, m.File)
	cmd := exec.Command("git", "cat-file", "-e", "HEAD:"+filepath.ToSlash(rel))
	cmd.Dir = cwd
	if cmd.Run() == nil || !tieneCodigo(cwd, m.Rutas) {
		return nil
	}
	return []Violation{{Category: "ARQUITECTURA", RuleID: "ARQ-03-MODULO-SIN-CAPAS", File: filepath.ToSlash(rel), Description: fmt.Sprintf(
		"La ficha nueva «%s» tiene código y no declara sus capas. Agrega objetivo_tecnologico.capas, de adentro hacia afuera (dominio, aplicacion, puertos, adaptadores), cada una con sus rutas.", m.ID)}}
}

func tieneCodigo(cwd string, rutas []string) bool {
	for _, r := range rutas {
		if len(archivosDeCapa(cwd, modules.Capa{Rutas: []string{r}})) > 0 {
			return true
		}
	}
	return false
}
