package consola

import (
	"io"
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// FND-351: el #371 se apilaba sobre el #370, que traía el #369; al integrar el #371, GitHub dio por integrados los otros
// dos sin que nadie respondiera sus preguntas. mergear-pr N revisa también los PR abiertos con preguntas sin responder
// cuyo último commit viene dentro de N.

// ghApilado responde por el PR 71 (verde, con sus commits) y por el 70 (con su estado y su último commit).
func ghApilado(llamadas *[]string, estado70, cabeza70 string) gh {
	return func(dir string, args ...string) ([]byte, error) {
		linea := strings.Join(args, " ")
		*llamadas = append(*llamadas, linea)
		if strings.HasPrefix(linea, "pr view 71 --json commits") {
			return []byte(`{"commits":[{"oid":"c69"},{"oid":"c70"},{"oid":"c71"}]}`), nil
		}
		if strings.HasPrefix(linea, "pr view 71") {
			return []byte(`{"state":"OPEN","isDraft":false,"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`), nil
		}
		if strings.HasPrefix(linea, "pr view 70") {
			return []byte(`{"state":"` + estado70 + `","headRefOid":"` + cabeza70 + `"}`), nil
		}
		return nil, nil
	}
}

func mergeo(llamadas []string) bool {
	for _, l := range llamadas {
		if strings.HasPrefix(l, "pr merge 71") {
			return true
		}
	}
	return false
}

// contrato: comprension#fa243504
func TestMergearPR_UnPRQueTraeOtroSinResponderEsTodaviaNo_FND351(t *testing.T) {
	root := proyectoConCola(t)
	prepararMergeConPreguntas(t, root, 70)
	var llamadas []string
	var salida strings.Builder
	codigo := mergearPRCon(ghApilado(&llamadas, "OPEN", "c70"), root, 71, &salida)
	if codigo != CodigoTodaviaNo || mergeo(llamadas) || !strings.Contains(salida.String(), "#70") {
		t.Fatalf("integrar el #71 integraría el #70 sin sus respuestas: código %d, %v: %s", codigo, llamadas, salida.String())
	}
}

func TestMergearPR_OtroPRConPreguntasQueNoVieneDentroNoFrena_FND351(t *testing.T) {
	for nombre, c := range map[string][2]string{"otra rama": {"OPEN", "c99"}, "ya integrado": {"MERGED", "c70"}} {
		t.Run(nombre, func(t *testing.T) {
			root := proyectoConCola(t)
			prepararMergeConPreguntas(t, root, 70)
			var llamadas []string
			if codigo := mergearPRCon(ghApilado(&llamadas, c[0], c[1]), root, 71, io.Discard); codigo != 0 || !mergeo(llamadas) {
				t.Fatalf("código %d: %v", codigo, llamadas)
			}
		})
	}
}

func TestMergearPR_SinOtrosPendientesNoPreguntaPorCommits_FND351(t *testing.T) {
	root := proyectoConCola(t)
	var llamadas []string
	if codigo := mergearPRCon(ghApilado(&llamadas, "OPEN", "c70"), root, 71, io.Discard); codigo != 0 {
		t.Fatalf("código %d: %v", codigo, llamadas)
	}
	for _, l := range llamadas {
		if strings.Contains(l, "commits") {
			t.Fatalf("sin preguntas pendientes en otros PR no se gasta una llamada: %v", llamadas)
		}
	}
}
