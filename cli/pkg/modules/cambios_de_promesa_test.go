package modules

import (
	"strings"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0030, parte 2 con fichas (la persona eligió «Frena y tú apruebas», 2026-12-12): en la tarea de marca, dos brazos
// con QDD quitaron la marca de un mensaje de sonda y editaron la prueba existente que la exigía. Una prueba que cita un
// invariante de una ficha aprobada demuestra una intención ya prometida: cambiar lo que espera es cambiar la promesa, y
// eso lo aprueba la persona, igual que un contrato de datos (DATA-02).

const promesaSonda = "La sonda empieza con su marca: separa un sondeo del sistema de una publicación real."

func proyectoConPromesaSonda(t *testing.T, aprobar bool) string {
	t.Helper()
	root, m := proyectoConFichaCobros(t)
	m.ObjetivoTecnologico.Invariantes = []string{promesaSonda}
	if _, problemas := Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	put(t, root, "tests/test_aviso.py", "def test_normal():\n    assert aviso(False) == 'Aviso'\n\n\n# "+CitaInvariante("cobros", IDInvariante(promesaSonda))+"\ndef test_sonda():\n    assert aviso(True).startswith('🧪 [SONDA]')\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "promesa")
	if !aprobar {
		return root
	}
	if _, problemas := Approve(root, "cobros"); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "aprobada")
	return root
}

// contrato: fichas#1f288d13
func TestCambiosDeContrato_UnaPruebaQueCitaUnaPromesaAprobadaYCambia(t *testing.T) {
	root := proyectoConPromesaSonda(t, true)
	put(t, root, "tests/test_aviso.py", "def test_normal():\n    assert aviso(False) == 'Aviso'\n\n\n# x\ndef test_sonda():\n    assert aviso(True).startswith('[SONDA]')\n")
	got := CambiosDeContrato(root, modulosDe(t, root))
	if len(got) != 1 || got[0].Tipo != TipoPromesa || got[0].Ficha != "cobros" || got[0].Superficie != promesaSonda {
		t.Fatalf("la prueba que cita la promesa cambió: es un cambio de promesa de la ficha cobros: %+v", got)
	}
	if !strings.Contains(strings.Join(got[0].Antes, "\n"), "🧪 [SONDA]") || len(got[0].Huella) != 12 {
		t.Fatalf("muestra lo que la prueba esperaba antes: %+v", got[0])
	}
}

// contrato: fichas#1f288d13
func TestCambiosDeContrato_CambiarElTextoDeLaPromesaNoLaEsquiva(t *testing.T) {
	root := proyectoConPromesaSonda(t, true)
	m, _ := Find(root, "cobros")
	m.ObjetivoTecnologico.Invariantes = []string{"La sonda lleva el texto [SONDA]."}
	if _, problemas := Save(root, m); len(problemas) > 0 {
		t.Fatal(problemas)
	}
	put(t, root, "tests/test_aviso.py", "def test_normal():\n    assert aviso(False) == 'Aviso'\n\n\n# x\ndef test_sonda():\n    assert aviso(True).startswith('[SONDA]')\n")
	got := CambiosDeContrato(root, modulosDe(t, root))
	if len(got) != 1 || got[0].Superficie != promesaSonda {
		t.Fatalf("la promesa que vale es la aprobada en HEAD, aunque la ficha ahora diga otra cosa: %+v", got)
	}
}

func TestCambiosDeContrato_UnaPromesaDeUnaFichaEnBorradorNoPregunta(t *testing.T) {
	root := proyectoConPromesaSonda(t, false)
	put(t, root, "tests/test_aviso.py", "def test_normal():\n    assert aviso(False) == 'Aviso'\n\n\n# x\ndef test_sonda():\n    assert aviso(True).startswith('[SONDA]')\n")
	if got := CambiosDeContrato(root, modulosDe(t, root)); len(got) > 0 {
		t.Fatalf("una ficha en borrador todavía no promete nada que la persona haya aprobado: %+v", got)
	}
}

func TestCambiosDeContrato_OtraPruebaDelArchivoNoTocaLaPromesa(t *testing.T) {
	root := proyectoConPromesaSonda(t, true)
	put(t, root, "tests/test_aviso.py", "def test_normal():\n    assert aviso(False) == 'Aviso nuevo'\n\n\n# "+CitaInvariante("cobros", IDInvariante(promesaSonda))+"\ndef test_sonda():\n    assert aviso(True).startswith('🧪 [SONDA]')\n    assert len(aviso(True)) > 3\n")
	if got := CambiosDeContrato(root, modulosDe(t, root)); len(got) > 0 {
		t.Fatalf("cambiar otra prueba o sumar una aserción no cambia la promesa: %+v", got)
	}
}
