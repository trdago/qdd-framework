package modules

import "testing"

// FND-415 (2027-01-01): al traer la rama base a un PR (#513, después de mergear #512), el audit marcó viejas las fichas
// puertas y estado, cuyo código este PR no tocaba: lo único pendiente era lo que traía la mezcla, y la otra rama ya
// lo había aprobado. FND-410 lo resolvió para la mezcla ya commiteada; el audit corre antes de commitearla.
func TestDrift_LaMezclaEnCursoNoCuentaLoQueLaOtraRamaYaAprobo_FND415(t *testing.T) {
	root := mezclaEnCurso(t)

	if d := Drift(root, fichaEnDisco(t, root)); d != 0 {
		t.Fatalf("lo pendiente es lo que trajo la otra rama, ya aprobado allá: drift=%d", d)
	}
}

// Si durante la mezcla este lado cambia además el código del módulo, eso nadie lo revisó: sigue contando.
func TestDrift_UnCambioPropioDuranteLaMezclaSigueContando_FND415(t *testing.T) {
	root := mezclaEnCurso(t)
	put(t, root, "internal/validador/v.go", "package validador\n// cambio de la otra rama\n// y uno propio\n")

	if d := Drift(root, fichaEnDisco(t, root)); d != 1 {
		t.Fatalf("un cambio propio sobre la mezcla no está revisado: drift=%d", d)
	}
}

// Un archivo nuevo del módulo que no viene de la otra rama tampoco está revisado.
func TestDrift_UnArchivoNuevoDuranteLaMezclaSigueContando_FND415(t *testing.T) {
	root := mezclaEnCurso(t)
	put(t, root, "internal/validador/nuevo.go", "package validador\n")

	if d := Drift(root, fichaEnDisco(t, root)); d != 1 {
		t.Fatalf("un archivo nuevo sobre la mezcla no está revisado: drift=%d", d)
	}
}

// Sin mezcla en curso nada cambia: lo que falta commitear cuenta (FND-392).
func TestDrift_SinMezclaLoQueFaltaCommitearSigueContando_FND415(t *testing.T) {
	root := mezclaEnCurso(t)
	git(t, root, "commit", "-qm", "mezcla")
	put(t, root, "internal/validador/v.go", "package validador\n// cambio sin revisar\n")

	if d := Drift(root, fichaEnDisco(t, root)); d != 1 {
		t.Fatalf("un cambio sin commitear fuera de una mezcla cuenta: drift=%d", d)
	}
}

// mezclaEnCurso deja un repo en medio de una mezcla sin commitear: la otra rama cambió el código del módulo y aprobó
// su ficha; la rama actual solo tiene un cambio ajeno.
func mezclaEnCurso(t *testing.T) string {
	t.Helper()
	root := gitRepo(t)
	put(t, root, "internal/validador/v.go", "package validador\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "init")
	git(t, root, "branch", "-M", "principal")
	if _, problems := Save(root, validador()); len(problems) > 0 {
		t.Fatal(problems)
	}
	if _, problems := Approve(root, "validador"); len(problems) > 0 {
		t.Fatal(problems)
	}
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "ficha aprobada")

	git(t, root, "checkout", "-qb", "otra")
	put(t, root, "internal/validador/v.go", "package validador\n// cambio de la otra rama\n")
	git(t, root, "commit", "-qam", "cambio en la otra rama")
	if _, problems := Approve(root, "validador"); len(problems) > 0 {
		t.Fatal(problems)
	}
	git(t, root, "commit", "-qam", "la otra rama aprueba su cambio")

	git(t, root, "checkout", "-q", "principal")
	put(t, root, "internal/otro/o.go", "package otro\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "cambio ajeno en principal")
	git(t, root, "merge", "-q", "--no-ff", "--no-commit", "otra")
	return root
}

func fichaEnDisco(t *testing.T, root string) Module {
	t.Helper()
	m, ok := Find(root, "validador")
	if !ok {
		t.Fatal("no está la ficha validador")
	}
	return m
}
