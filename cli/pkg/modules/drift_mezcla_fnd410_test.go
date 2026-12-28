package modules

import "testing"

// FND-410 (2026-12-26): la ficha documentacion se aprobó en medio de la mezcla de feat/panel-flujo en release/2.11.0
// (#504). El audit local pasó (FND-392: aprobada sobre el HEAD, lo que falta commitear ya está revisado), pero al
// commitear la mezcla el CI la vio vieja: revisado_en_commit quedó en el primer padre, los commits de la otra rama
// entraban en la cuenta, y el commit de la mezcla no contaba como aprobación porque git log -G no mira el diff de un
// merge. Un commit que trae la aprobación de la ficha (también una mezcla, contra su primer padre) revisó todo lo que
// alcanza.
func TestDrift_LaMezclaQueTraeLaAprobacionRevisoLoQueTrajo_FND410(t *testing.T) {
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
	git(t, root, "checkout", "-q", "principal")
	put(t, root, "internal/otro/o.go", "package otro\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "cambio ajeno en principal")

	git(t, root, "merge", "-q", "--no-ff", "--no-commit", "otra")
	m, problems := Approve(root, "validador")
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	if d := Drift(root, m); d != 0 {
		t.Fatalf("aprobada en medio de la mezcla: drift=%d", d)
	}
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "mezcla con la ficha aprobada")
	if d := Drift(root, m); d != 0 {
		t.Fatalf("la mezcla que trae la aprobación ya revisó lo de la otra rama: drift=%d", d)
	}

	put(t, root, "internal/validador/v.go", "package validador\n// cambio sin revisar\n")
	git(t, root, "commit", "-qam", "otro cambio")
	if d := Drift(root, m); d != 1 {
		t.Fatalf("un cambio después sí cuenta: drift=%d", d)
	}
}

// Lo que entra por el primer padre de la aprobación no queda revisado por ella (FND-410): un cambio commiteado
// después de aprobar y antes de commitear la ficha sigue contando.
func TestDrift_UnCambioCommiteadoDespuesDeAprobarSigueContando_FND410(t *testing.T) {
	root := gitRepo(t)
	put(t, root, "internal/validador/v.go", "package validador\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "init")
	if _, problems := Save(root, validador()); len(problems) > 0 {
		t.Fatal(problems)
	}
	m, problems := Approve(root, "validador")
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	put(t, root, "internal/validador/v.go", "package validador\n// cambio después de aprobar\n")
	git(t, root, "commit", "-qm", "cambio sin la ficha", "--", "internal/validador/v.go")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "la ficha aprobada")
	if d := Drift(root, m); d != 1 {
		t.Fatalf("el cambio de después de aprobar no está revisado: drift=%d", d)
	}
}
