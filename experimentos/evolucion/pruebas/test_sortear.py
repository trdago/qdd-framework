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


FICHA = """id: cobros
nombre: Cobros
rutas:
    - internal/cobros
    - internal/avisos/correo.go
    - "internal/comillas/x.go"
objetivo_operativo: |
    rutas: esto no es una ruta
    - tampoco esto
"""


def test_rutas_de_una_ficha_salen_solo_de_su_lista_rutas():
    assert sortear.rutas_de_ficha(FICHA) == ["internal/cobros", "internal/avisos/correo.go", "internal/comillas/x.go"]


def test_un_paquete_queda_cubierto_por_su_carpeta_o_por_un_archivo_suyo():
    # contrato: experimentos#f2a0bb3d
    rutas = ["internal/cobros", "internal/avisos/correo.go"]
    assert sortear.sin_ficha(["internal/cobros", "internal/cobros/sub", "internal/avisos"], rutas) == []
    assert sortear.sin_ficha(["internal/cobrosx", "cmd/bot"], rutas) == ["cmd/bot", "internal/cobrosx"]


def test_un_commit_ya_usado_o_sin_ficha_se_descarta_antes_de_correr_pruebas(monkeypatch, tmp_path):
    # contrato: experimentos#5cb97100
    monkeypatch.setattr(sortear, "rutas_en", lambda repo, h: ["internal/a"])
    assert sortear.descarte_previo(None, "h1", ["internal/a"], {"h1"}, True) == "ya se usó en un sorteo anterior"
    assert sortear.descarte_previo(None, "h2", ["internal/a", "internal/b"], set(), True).startswith("sin ficha en el commit anterior: internal/b")
    assert sortear.descarte_previo(None, "h3", ["internal/a"], set(), True) == ""
    assert sortear.descarte_previo(None, "h4", ["internal/b"], set(), False) == ""
