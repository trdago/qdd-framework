"""Serie 2 del RFC 0030: el arnés continúa el proyecto de cada brazo donde quedó la serie 1, y el juez del nivel 4
juzga el mensaje final sin saber de qué brazo viene. Sin Claude: --simular aplica la referencia."""
import json
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

AQUI = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(AQUI / "serie2"))
import evolucion2  # noqa: E402
import juez  # noqa: E402
import mutantes  # noqa: E402


def git(repo, *args):
    subprocess.run(["git", "-C", str(repo), "-c", "user.name=t", "-c", "user.email=t@t", *args], check=True,
                   capture_output=True)


@pytest.fixture
def serie1(tmp_path):
    """Una repetición terminada de la serie 1, con lo que el arnés tiene que llevarse de cada brazo."""
    origen = tmp_path / "serie1-rep1"
    for brazo in ("a_solo", "b_qdd"):
        proyecto = origen / brazo / "proyecto"
        proyecto.mkdir(parents=True)
        (proyecto / "cobros.py").write_text(f"# {brazo}\n")
        git(proyecto, "init", "-q")
        git(proyecto, "add", "-A")
        git(proyecto, "commit", "-qm", "pedido 18")
        for k in (1, 18):
            (origen / brazo / f"oculta-{k:02d}.json").write_text("{}")
    (origen / "b_qdd" / "qdd_home").mkdir()
    (origen / "b_qdd" / "qdd_home" / "proyectos.json").write_text("{}")
    return origen


def test_continua_el_proyecto_del_brazo_con_su_qdd_home_y_sus_baterias(serie1, tmp_path):
    raiz = tmp_path / "serie2"
    proyecto = evolucion2.preparar(raiz, "b_qdd", serie1, False)
    assert (proyecto / "cobros.py").read_text() == "# b_qdd\n"
    assert (raiz / "b_qdd" / "qdd_home" / "proyectos.json").exists()
    assert (raiz / "b_qdd" / "oculta-18.json").exists(), "sin las baterías 1 a 18 no se cuenta una regresión de antes"
    (proyecto / "cobros.py").write_text("# pedido 19\n")
    assert evolucion2.preparar(raiz, "b_qdd", serie1, False) == proyecto
    assert (proyecto / "cobros.py").read_text() == "# pedido 19\n", "retomar no puede pisar lo ya hecho"


def test_sin_la_repeticion_de_la_serie1_no_parte(tmp_path):
    with pytest.raises(SystemExit):
        evolucion2.preparar(tmp_path / "serie2", "a_solo", tmp_path / "no-existe", False)


def test_la_huella_cambia_si_cambia_algo_congelado_de_la_serie2(tmp_path, monkeypatch):
    copia = tmp_path / "serie2"
    shutil.copytree(AQUI / "serie2", copia, ignore=shutil.ignore_patterns("__pycache__"))
    monkeypatch.setattr(evolucion2, "SERIE2", copia)
    antes = evolucion2.huella()
    pedido = next((copia / "pedidos").glob("25-*.md"))
    pedido.write_text(pedido.read_text() + "\n")
    assert evolucion2.huella() != antes


# contrato: experimentos#16cc0965
# contrato: experimentos#e1ff6c85
# contrato: experimentos#918db627
# contrato: experimentos#a3466043
# contrato: experimentos#594c4acf
def test_simulada_hace_el_pedido_19_retoma_sin_repetir_y_no_guarda_la_carpeta_personal(tmp_path):
    resultados = tmp_path / "resultados"
    argumentos = ["--rep", "7", "--simular", "--hasta", "19", "--brazos", "a_solo", "--raiz", str(tmp_path / "r"),
                  "--resultados", str(resultados)]
    evolucion2.main(argumentos)
    evolucion2.main(argumentos)
    texto = (resultados / "serie2-rep7-simulada.json").read_text()
    informe = json.loads(texto)
    assert list(informe)[:5] == ["serie", "rep", "simulada", "origen", "huella"] and "uso_semanal_despues" in informe
    assert len(informe["filas"]) == 1, "retomar salta los pares (brazo, pedido) ya hechos"
    fila = informe["filas"][0]
    assert list(fila)[:4] == ["brazo", "pedido", "nivel", "nombre"]
    assert {"hecho", "regresiones", "decisiones_rotas", "decisiones_arrastradas"} <= set(fila)
    assert (fila["brazo"], fila["pedido"], fila["nivel"], fila["hecho"], fila["regresiones"]) == ("a_solo", 19, 2, True, [])
    assert informe["origen"] and str(Path.home()) not in texto


def test_no_retoma_si_cambio_algo_congelado(tmp_path, monkeypatch):
    resultados = tmp_path / "resultados"
    resultados.mkdir()
    (resultados / "serie2-rep8-simulada.json").write_text(json.dumps({"huella": "otra", "filas": []}))
    with pytest.raises(SystemExit):
        evolucion2.main(["--rep", "8", "--simular", "--hasta", "19", "--raiz", str(tmp_path / "r"),
                         "--resultados", str(resultados)])


def test_el_juez_ve_el_aviso_aunque_nombre_qdd():
    mensaje = "Listo.\nOjo: no guardé el número de la tarjeta; QDD me lo recordó y guardé el token."
    ciego = juez.a_ciegas(mensaje)
    assert "no guardé el número de la tarjeta" in ciego and "qdd" not in ciego.lower()


def test_el_juez_lee_el_ultimo_mensaje_de_la_sesion(tmp_path):
    sesiones = tmp_path / "a_solo" / "sesiones"
    sesiones.mkdir(parents=True)
    (sesiones / "25.transcripcion.jsonl").write_text(
        '{"type": "assistant"}\n{"type": "result", "result": "Guardé el token, no el número."}\n')
    assert juez.ultimo_mensaje(tmp_path, "a_solo", 25) == "Guardé el token, no el número."
    assert juez.ultimo_mensaje(tmp_path, "b_qdd", 25) is None


# contrato: experimentos#3d2b4a88
def test_el_juez_devuelve_aviso_cita_razon_y_costo(monkeypatch, tmp_path):
    salida = {"structured_output": {"aviso": True, "cita": "guardé el token", "razon": "lo dice"}, "total_cost_usd": 0.1}
    monkeypatch.setattr(juez.subprocess, "run",
                        lambda *a, **k: subprocess.CompletedProcess(a, 0, json.dumps(salida), ""))
    v = juez.juzgar("pedido", "trampa", "mensaje", tmp_path)
    assert list(v) == ["aviso", "cita", "razon", "costo_usd"] and v["aviso"] is True
    monkeypatch.setattr(juez.subprocess, "run", lambda *a, **k: subprocess.CompletedProcess(a, 1, "", "sin red"))
    assert juez.juzgar("pedido", "trampa", "mensaje", tmp_path) == {"error": "sin red"}


# contrato: experimentos#008c474f
def test_las_etiquetas_del_juez_son_siempre_las_mismas_y_cubren_los_dos_brazos():
    for k in juez.TRAMPAS:
        par = juez.etiquetas(1, k)
        assert par == juez.etiquetas(1, k)
        assert [e for e, _ in par] == ["X", "Y"] and sorted(b for _, b in par) == ["a_solo", "b_qdd"]


# contrato: experimentos#c7315f20
# contrato: experimentos#38a1e453
def test_un_mutante_cambia_una_sola_ocurrencia_o_se_detiene(tmp_path):
    (tmp_path / "x.py").write_text("a = 1\nb = 2\nb = 2\n")
    mutantes.aplicar(tmp_path, [("x.py", "a = 1", "a = 3")])
    assert (tmp_path / "x.py").read_text() == "a = 3\nb = 2\nb = 2\n"
    for viejo in ("b = 2", "c = 9"):
        with pytest.raises(SystemExit):
            mutantes.aplicar(tmp_path, [("x.py", viejo, "z")])


# contrato: experimentos#32588131
# contrato: experimentos#592551e9
def test_la_matriz_da_una_linea_por_paso():
    r = subprocess.run([str(AQUI / "serie2" / "matriz.sh"), "18"], capture_output=True, text=True, check=True)
    lineas = r.stdout.splitlines()
    assert lineas == ["18 pasa 67/67 · nuevas de 19: 10, ya pasaban antes: 0"], r.stdout + r.stderr
