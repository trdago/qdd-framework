package estado

import (
	"strings"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'

// FND-347 (MEJ-124, auditoría de las consolas, 2026-12-04): EPF-C07 rechazaba con «parece una credencial o un dato
// personal» sin decir qué ni dónde, y las consolas reescribían el texto a ciegas. También rechazaba textos sin nada de
// eso: el nombre de una variable (GEMINI_API_KEY=/d en un sed), «secret: hecho», una
// prueba TestToken=ok, un git@github.com o un número de build con forma de RUT cuyo dígito verificador no calza.
func TestCheck_EPFC07_TextosSinDatosNoSonRechazados_FND347(t *testing.T) {
	inocentes := []string{
		`sed -i "/^GEMINI_API_KEY=/d" .env`,
		"rota el secret: hecho en el panel",
		"api-key: rotada por la persona",
		"password= en .env, rotada",
		"go test -run TestToken=ok",
		"token=$NPM_TOKEN en el workflow",
		"build 20261204-1",
		"remoto git@github.com:org/repo.git",
		"Co-Authored-By: Claude <noreply@anthropic.com>",
	}
	for _, texto := range inocentes {
		s := strings.Replace(valido, `bloqueo: "ver un análisis con imagen"`, `bloqueo: '`+texto+`'`, 1)
		if vs := Check(mustParse(t, s), nil); tieneViolacion(vs, "EPF-C07") {
			t.Errorf("%q no trae credenciales ni datos personales: %v", texto, vs)
		}
	}
}

func TestSet_EPFC07_DiceQueEncontroYEnQueCampoSinRepetirlo_FND347(t *testing.T) {
	root := t.TempDir()
	if err := Init(root, []string{"Código", "Producción"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	c := Cambio{Frente: "correo", Nombre: "Correo", Etapa: "Código", Estado: "espera", DeQuien: "persona",
		Bloqueo: "¿Le escribo a juan.perez@empresa.cl o a su jefa?"}
	err := Set(root, c, time.Now())
	if err == nil || !strings.Contains(err.Error(), "EPF-C07") {
		t.Fatalf("un correo no va en la tabla: %v", err)
	}
	for _, quiere := range []string{"un correo", "bloqueo"} {
		if !strings.Contains(err.Error(), quiere) {
			t.Errorf("el rechazo dice qué encontró y dónde (%q): %v", quiere, err)
		}
	}
	if strings.Contains(err.Error(), "juan.perez@empresa.cl") {
		t.Errorf("el rechazo no repite el dato: %v", err)
	}
}
