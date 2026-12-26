package audit

import (
	"path/filepath"
	"strings"
	"testing"
)

// En el PR, el CI corre lo estructural y las suites de lo que cambió: lo demás ya pasó en la máquina de quien lo hizo y
// vuelve a correr completo al publicar. Ante la duda, corre.

// repoConBase deja la suite de repoConSuite commiteada en la rama base.
func repoConBase(t *testing.T) repoDeSuites {
	t.Helper()
	r := repoConSuite(t, "true")
	gitDePrueba(t, r.raiz, "commit", "-q", "-m", "base")
	gitDePrueba(t, r.raiz, "branch", "base")
	t.Setenv("CI", "1")
	return r
}

// contrato: gate-pruebas#c9a0b6be
func TestCambiosDesde_UnPRQueNoTocaSusRutasNoLaCorreNiEnElCI(t *testing.T) {
	r := repoConBase(t)
	writeFile(t, filepath.Join(r.raiz, "reglas", "negocio.go"), "package reglas // cambio\n")
	gitDePrueba(t, r.raiz, "commit", "-q", "-am", "pr")
	t.Setenv(envCambiosDesde, "base")
	r.auditar(t)
	if n := r.corridas(t); n != 0 {
		t.Fatalf("la suite de ui no tiene nada nuevo en el PR y corrió %d veces", n)
	}
}

// contrato: gate-pruebas#c9a0b6be
func TestCambiosDesde_UnPRQueTocaSusRutasLaCorre(t *testing.T) {
	r := repoConBase(t)
	writeFile(t, filepath.Join(r.raiz, "ui", "boton.css"), "color: blue\n")
	gitDePrueba(t, r.raiz, "commit", "-q", "-am", "pr")
	t.Setenv(envCambiosDesde, "base")
	r.auditar(t)
	if n := r.corridas(t); n != 1 {
		t.Fatalf("la suite de ui cambió en el PR y corrió %d veces", n)
	}
}

// Un archivo sin commitear también es un cambio: la comparación es contra el árbol, no contra el último commit.
// contrato: gate-pruebas#c9a0b6be
func TestCambiosDesde_UnCambioSinCommitearLaCorre(t *testing.T) {
	r := repoConBase(t)
	writeFile(t, filepath.Join(r.raiz, "ui", "nuevo.css"), "color: blue\n")
	t.Setenv(envCambiosDesde, "base")
	r.auditar(t)
	if n := r.corridas(t); n != 1 {
		t.Fatalf("un archivo nuevo en ui y la suite corrió %d veces", n)
	}
}

// contrato: gate-pruebas#c9a0b6be
// contrato: gate-pruebas#4f848f67
func TestCambiosDesde_SinRutasSiempreCorre(t *testing.T) {
	r := repoConBase(t)
	writeFile(t, filepath.Join(r.raiz, ".qdd", "config.yaml"), `test_commands:
  - 'echo x >> "`+r.cuenta+`"'
`)
	gitDePrueba(t, r.raiz, "commit", "-q", "-am", "pr")
	t.Setenv(envCambiosDesde, "base")
	r.auditar(t)
	if n := r.corridas(t); n != 1 {
		t.Fatalf("una suite sin rutas corrió %d veces", n)
	}
}

// Una rama base que no existe no puede decir qué cambió: corre.
// contrato: gate-pruebas#c9a0b6be
// contrato: gate-pruebas#4f848f67
func TestCambiosDesde_UnaBaseQueNoExisteLaCorre(t *testing.T) {
	r := repoConBase(t)
	t.Setenv(envCambiosDesde, "origin/no-existe")
	r.auditar(t)
	if n := r.corridas(t); n != 1 {
		t.Fatalf("con una base desconocida la suite corrió %d veces", n)
	}
}

// Cambiar qué prueba una suite (su comando o sus rutas en .qdd/config.yaml) la corre, aunque sus archivos no cambien.
// contrato: gate-pruebas#c9a0b6be
func TestCambiosDesde_CambiarLaConfiguracionDeLasSuitesLasCorre(t *testing.T) {
	r := repoConBase(t)
	writeFile(t, filepath.Join(r.raiz, ".qdd", "config.yaml"), `test_commands:
  - comando: 'echo x >> "`+r.cuenta+`"; true; true'
    rutas: [ui]
`)
	gitDePrueba(t, r.raiz, "commit", "-q", "-am", "pr")
	t.Setenv(envCambiosDesde, "base")
	r.auditar(t)
	if n := r.corridas(t); n != 1 {
		t.Fatalf("cambió la configuración de las suites y la suite corrió %d veces", n)
	}
}

// --completo gana: al publicar o certificar corre todo aunque alguien haya dejado la variable puesta.
// contrato: gate-pruebas#c9a0b6be
// contrato: gate-pruebas#4f848f67
func TestCambiosDesde_ConCompletoCorreTodo(t *testing.T) {
	r := repoConBase(t)
	t.Setenv(envCambiosDesde, "base")
	t.Setenv(envPruebasCompletas, "1")
	r.auditar(t)
	if n := r.corridas(t); n != 1 {
		t.Fatalf("con --completo la suite corrió %d veces", n)
	}
}

// --verificar-rutas en el PR comprueba solo las suites que el PR toca: una dependencia sin declarar llega cuando cambian
// los archivos de la suite; las demás se comprueban completas al publicar.
// contrato: gate-pruebas#c9a0b6be
func TestCambiosDesde_VerificarRutasSaltaLasSuitesSinCambios(t *testing.T) {
	r := repoConBase(t)
	t.Setenv(envCambiosDesde, "base")
	res := VerificarRutas(r.raiz)
	if len(res) != 1 || res[0].Estado != RutasSinCambios || r.corridas(t) != 0 {
		t.Fatalf("una suite sin cambios en el PR no se comprueba: %+v (corridas %d)", res, r.corridas(t))
	}
	writeFile(t, filepath.Join(r.raiz, "ui", "boton.css"), "color: blue\n")
	if res := VerificarRutas(r.raiz); len(res) != 1 || res[0].Estado != RutasCompletas {
		t.Fatalf("una suite que el PR toca se comprueba: %+v", res)
	}
	var salida strings.Builder
	if InformeDeRutas(&salida, []ResultadoRutas{{Suite: "s", Estado: RutasSinCambios}}) {
		t.Fatalf("sin cambios no bloquea:\n%s", salida.String())
	}
}
