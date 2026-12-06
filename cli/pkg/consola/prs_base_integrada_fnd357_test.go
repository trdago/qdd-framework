package consola

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// FND-357 (2026-12-06): la cadena #374 → #387 estaba apilada, cada PR sobre la rama del anterior. Al integrarse uno,
// GitHub no movió la base del siguiente (solo lo hace si la rama se borra), y mergear-pr integró del #376 al #382 cada
// uno en la rama del anterior, ya integrada: a feat/panel-flujo solo llegaron el #374 y el #375. mergear-pr N ve si la
// base de N es la rama de un PR ya integrado; si lo es, mueve N a la base de ese (siguiendo la cadena) y dice «todavía
// no», porque el CI tiene que correr contra la base nueva.

// ghBase responde por el PR 71 (verde, con su base) y por los PR integrados cuya rama es cada clave de integrados. La
// punta de cada rama es la del PR que la integró («h-<rama>»), salvo las de vivas, que recibieron commits después.
func ghBase(llamadas *[]string, base string, integrados map[string]string, fallaLista bool, vivas ...string) gh {
	return func(dir string, args ...string) ([]byte, error) {
		linea := strings.Join(args, " ")
		*llamadas = append(*llamadas, linea)
		if strings.HasPrefix(linea, "pr view 71") {
			return []byte(`{"state":"OPEN","isDraft":false,"baseRefName":"` + base + `","statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`), nil
		}
		if strings.HasPrefix(linea, "pr list") && fallaLista {
			return nil, errors.New("gh: sin red")
		}
		if strings.HasPrefix(linea, "pr list") {
			for rama, destino := range integrados {
				if strings.Contains(linea, "--head "+rama+" ") {
					return []byte(`[{"number":70,"baseRefName":"` + destino + `","headRefOid":"h-` + rama + `"}]`), nil
				}
			}
			return []byte(`[]`), nil
		}
		if strings.HasPrefix(linea, "api repos/{owner}/{repo}/git/ref/heads/") {
			rama := strings.Fields(strings.TrimPrefix(linea, "api repos/{owner}/{repo}/git/ref/heads/"))[0]
			if slices.Contains(vivas, rama) {
				return []byte("otro-commit\n"), nil
			}
			return []byte("h-" + rama + "\n"), nil
		}
		return nil, nil
	}
}

func llamo(llamadas []string, prefijo string) bool {
	for _, l := range llamadas {
		if strings.HasPrefix(l, prefijo) {
			return true
		}
	}
	return false
}

func TestMergearPR_SobreLaRamaDeUnPRIntegradoSeMueveASuBaseYEsperaElCI_FND357(t *testing.T) {
	var llamadas []string
	var salida strings.Builder
	codigo := mergearPRCon(ghBase(&llamadas, "rama-70", map[string]string{"rama-70": "rama-69", "rama-69": "feat/base"}, false), t.TempDir(), 71, &salida)
	if codigo != CodigoTodaviaNo || llamo(llamadas, "pr merge") {
		t.Fatalf("no integra en una rama ya integrada: código %d, %v", codigo, llamadas)
	}
	if !llamo(llamadas, "pr edit 71 --base feat/base") {
		t.Fatalf("mueve el #71 a la base de la cadena: %v", llamadas)
	}
	if !strings.Contains(salida.String(), "feat/base") || !strings.Contains(salida.String(), "#70") {
		t.Fatalf("dice adónde lo movió y por qué: %s", salida.String())
	}
}

func TestMergearPR_SobreUnaRamaVigenteMergeaComoSiempre_FND357(t *testing.T) {
	var llamadas []string
	if codigo := mergearPRCon(ghBase(&llamadas, "feat/base", nil, false), t.TempDir(), 71, &strings.Builder{}); codigo != 0 || !llamo(llamadas, "pr merge 71 --merge") || llamo(llamadas, "pr edit") {
		t.Fatalf("una base vigente no se toca: código %d, %v", codigo, llamadas)
	}
}

func TestMergearPR_SiNoSePuedeVerLaBaseNoIntegra_FND357(t *testing.T) {
	var llamadas []string
	var salida strings.Builder
	if codigo := mergearPRCon(ghBase(&llamadas, "rama-70", nil, true), t.TempDir(), 71, &salida); codigo != 1 || llamo(llamadas, "pr merge") {
		t.Fatalf("sin saber si la base sigue vigente no se integra: código %d, %v %s", codigo, llamadas, salida.String())
	}
}

// FND-361 (2026-12-06): feat/panel-flujo se había integrado a main en noviembre (#362) y siguió recibiendo commits; el
// FND-357 la tomó por muerta, movió el #391 a main y lo integró ahí, con 87 commits de la 2.11. Una rama ya integrada
// solo está muerta si su punta sigue siendo la del PR que la integró.
func TestMergearPR_UnaRamaIntegradaQueSiguioRecibiendoCommitsSigueViva_FND361(t *testing.T) {
	var llamadas []string
	gh := ghBase(&llamadas, "feat/base", map[string]string{"feat/base": "main"}, false, "feat/base")
	if codigo := mergearPRCon(gh, t.TempDir(), 71, &strings.Builder{}); codigo != 0 || llamo(llamadas, "pr edit") || !llamo(llamadas, "pr merge 71 --merge") {
		t.Fatalf("feat/base sigue viva: se integra ahí, sin moverla a main: código %d, %v", codigo, llamadas)
	}
}

func TestMergearPR_EnUnaCadenaSeDetieneEnLaPrimeraRamaViva_FND361(t *testing.T) {
	var llamadas []string
	var salida strings.Builder
	gh := ghBase(&llamadas, "rama-70", map[string]string{"rama-70": "feat/base", "feat/base": "main"}, false, "feat/base")
	if codigo := mergearPRCon(gh, t.TempDir(), 71, &salida); codigo != CodigoTodaviaNo || !llamo(llamadas, "pr edit 71 --base feat/base") || llamo(llamadas, "pr edit 71 --base main") {
		t.Fatalf("se mueve a feat/base, la primera viva, no a main: código %d, %v %s", codigo, llamadas, salida.String())
	}
}
