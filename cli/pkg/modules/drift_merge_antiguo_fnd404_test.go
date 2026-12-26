package modules

import "testing"

// FND-404 (2026-12-20): en el PR de una versión a main, el CI audita la mezcla del PR sobre main. Un commit que vive
// solo en la historia de main (un merge antiguo) toca las rutas de la ficha y no es antecesor del commit donde se
// aprobó, así que Drift lo contaba aunque el código de la mezcla fuera idéntico al que se aprobó: 11 fichas «viejas»
// sin ningún cambio. Si el código del módulo es igual al del commit que trajo la aprobación, no hay nada sin revisar.
func TestDrift_ElCodigoIgualAlAprobadoNoEstaViejoAunqueLaHistoriaTraigaOtrosCommits_FND404(t *testing.T) {
	root := gitRepo(t)
	put(t, root, "internal/validador/v.go", "package validador\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "init")
	git(t, root, "branch", "-M", "principal")

	// La rama de trabajo cambia el módulo y aprueba su ficha en el mismo commit.
	git(t, root, "checkout", "-qb", "trabajo")
	put(t, root, "internal/validador/v.go", "package validador\n// version nueva\n")
	if _, problems := Save(root, validador()); len(problems) > 0 {
		t.Fatal(problems)
	}
	m, problems := Approve(root, "validador")
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "cambio con su ficha aprobada")
	if d := Drift(root, m); d != 0 {
		t.Fatalf("recién aprobada: drift=%d", d)
	}

	// principal recibió ese mismo código por otro camino, con commits que solo viven en su historia.
	git(t, root, "checkout", "-q", "principal")
	put(t, root, "internal/validador/v.go", "package validador\n// version nueva\n")
	git(t, root, "commit", "-qam", "el mismo código por otro camino")
	put(t, root, "internal/otro/o.go", "package otro\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "cambio ajeno")

	// El CI audita la mezcla del PR (trabajo) sobre principal.
	git(t, root, "checkout", "-q", "--detach", "principal")
	git(t, root, "merge", "-q", "--no-ff", "-m", "mezcla del PR", "trabajo")
	if d := Drift(root, m); d != 0 {
		t.Fatalf("el código es el que se aprobó: drift=%d", d)
	}

	put(t, root, "internal/validador/v.go", "package validador\n// cambio sin revisar\n")
	git(t, root, "commit", "-qam", "otro cambio")
	if d := Drift(root, m); d < 1 {
		t.Fatalf("un cambio de verdad sigue frenando: drift=%d", d)
	}
}
