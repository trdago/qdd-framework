package audit

import (
	"fmt"
	"os"
	"strings"
)

// En el PR, el CI corre lo estructural y las suites cuyas rutas cambiaron desde la rama base (qdd audit --cambios-desde).
// Lo demás ya pasó en la máquina de quien hizo el cambio (el hook de antes del push) y vuelve a correr completo al
// publicar. Ante la duda, corre: sin rutas, una ruta sin archivos, una base que git no conoce o con --completo.

const envCambiosDesde = "QDD_CAMBIOS_DESDE"

// configDeSuites: cambiar qué prueba una suite también es un cambio de la suite.
const configDeSuites = ".qdd/config.yaml"

// PedirCambiosDesde hace que este proceso salte las suites cuyas rutas no cambiaron desde la rama base.
func PedirCambiosDesde(base string) {
	os.Setenv(envCambiosDesde, base)
}

// sinCambiosDesdeLaBase dice si ninguna ruta de la suite cambió desde la base (commits, árbol y archivos nuevos).
func sinCambiosDesdeLaBase(tc testCommand) (string, bool) {
	base := strings.TrimSpace(os.Getenv(envCambiosDesde))
	if base == "" || len(tc.Rutas) == 0 || os.Getenv(envPruebasCompletas) != "" {
		return "", false
	}
	for _, ruta := range tc.Rutas {
		if len(archivosDeRuta(tc.Dir, ruta)) == 0 {
			return "", false
		}
	}
	desde, err := gitDeSuites(tc.Dir, "merge-base", base, "HEAD")
	if err != nil {
		return "", false
	}
	rutas := append([]string{configDeSuites}, tc.Rutas...)
	cambiados, err := gitDeSuites(tc.Dir, append([]string{"diff", "--name-only", strings.TrimSpace(desde), "--"}, rutas...)...)
	if err != nil || strings.TrimSpace(cambiados) != "" {
		return "", false
	}
	nuevos, err := gitDeSuites(tc.Dir, append([]string{"ls-files", "-o", "--exclude-standard", "--"}, rutas...)...)
	if err != nil || strings.TrimSpace(nuevos) != "" {
		return "", false
	}
	return base, true
}

// avisoSinCambiosDesde: lo que se salta se dice, con por qué y cuándo vuelve a correr.
func avisoSinCambiosDesde(base, suite string) string {
	return fmt.Sprintf("[QA] SIN CAMBIOS DESDE %s: %s (ninguna de sus rutas cambió; pasó antes del push y corre completa al publicar)\n", base, suite)
}
