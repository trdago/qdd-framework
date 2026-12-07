package consola

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-047 (reporte de qdd-movile, 2026-11-08): dos ⏳ con preguntas abiertas («¿Cuándo hacemos la entrevista…?», «¿dónde
// quedó? ¿O tomo el brief…?») recibieron «Ya lo hice», y la IA no tenía nada que verificar. Un ⏳ sin pide que pregunta
// cuándo, dónde, qué, cuál, cómo, quién, cuánto o por qué se responde con texto, como uno que pide decidir.
func TestEsperaSinPide_UnaPreguntaAbiertaNoOfreceYaLoHice_MEJ047(t *testing.T) {
	casos := map[string][]string{
		"¿Cuándo hacemos la entrevista con la clienta?":              {EsperaTodaviaNo, EsperaYaNoVa},
		"Falta el brief: ¿dónde quedó? ¿O tomo el brief del correo?": {EsperaTodaviaNo, EsperaYaNoVa},
		"¿Qué nombre le ponemos al plan?":                            {EsperaTodaviaNo, EsperaYaNoVa},
		"¿Por qué falló el deploy de ayer?":                          {EsperaTodaviaNo, EsperaYaNoVa},
		"¿Corriste la migración en producción?":                      {EsperaHecho, EsperaTodaviaNo, EsperaYaNoVa},
		"¿Funciona el botón nuevo?":                                  {EsperaHecho, EsperaTodaviaNo, EsperaYaNoVa},
	}
	for bloqueo, valores := range casos {
		root := proyectoConTareas(t)
		conEsperaQuePide(t, root, bloqueo, "")
		p := esperaDe(t, root, enCola)
		if got := strings.Join(valoresDe(p), ","); got != strings.Join(valores, ",") || !p.Preguntas[0].Otra {
			t.Errorf("%q: opciones %s, se esperaban %s", bloqueo, got, strings.Join(valores, ","))
		}
	}
}
