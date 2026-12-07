"""El sorteo de la parte 2 distingue una prueba que no corrió de una que no compiló, y usa el Go que pide el proyecto."""
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "parte2"))
import sortear  # noqa: E402


def test_pasa_falla_y_skip_salen_de_la_linea_de_go_test():
    salida = "--- PASS: TestA (0.00s)\n--- FAIL: TestB (0.01s)\n--- SKIP: TestC (0.00s)\n"
    assert [sortear.estado_de(salida, n) for n in ("TestA", "TestB", "TestC")] == ["pass", "fail", "skip"]


def test_un_go_que_no_sirve_es_error_y_no_no_corrio():
    # Regresión: el proyecto pedía Go 1.26, el sorteo forzaba el 1.24 local y anotaba «no corrió» en los 371 commits.
    salida = "go: go.work requires go >= 1.26.0 (running go 1.24.13; GOTOOLCHAIN=local)\nsalió con error"
    assert sortear.estado_de(salida, "TestA").startswith("error: go: go.work requires")


def test_nombres_que_faltan_son_no_compila():
    assert sortear.estado_de("./x_test.go:9:2: undefined: ChangeKind\nsalió con error", "TestA") == "no compila"


def test_usa_el_go_que_pide_el_proyecto_sin_descargar(tmp_path):
    e = sortear.entorno(tmp_path)
    assert e["GOTOOLCHAIN"] == "auto" and e["GOPROXY"] == "off"


def test_toma_las_pruebas_del_diff_por_paquete(monkeypatch):
    diff = ("+++ b/internal/a/x_test.go\n+func TestNueva(t *testing.T) {\n@@ -9 +9 @@ func TestVieja(t *testing.T) {\n"
            "+++ /dev/null\n+func TestBorrada(t *testing.T) {\n")
    monkeypatch.setattr(sortear, "git", lambda *a: diff)
    assert sortear.pruebas_tocadas(None, "h") == {"internal/a": ["TestNueva", "TestVieja"]}
