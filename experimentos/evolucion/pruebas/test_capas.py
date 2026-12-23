"""capas/tanda.py: la tanda de validación de capas del RFC 0033. Sin Claude: la sesión y la batería se reemplazan."""
import json
import subprocess
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "capas"))
import tanda as capas  # noqa: E402

FICHA = """id: cobros
estado: borrador
rutas:
    - cobros/
objetivo_tecnologico:
    arquitectura: Paquete Python
    invariantes:
        - Montos en centavos.
"""


def git(repo, *args):
    return subprocess.run(["git", "-C", str(repo), "-c", "user.name=t", "-c", "user.email=t@t", *args], check=True,
                          capture_output=True, text=True).stdout


def escribir(raiz, archivos):
    for ruta, texto in archivos.items():
        (raiz / ruta).parent.mkdir(parents=True, exist_ok=True)
        (raiz / ruta).write_text(texto)


@pytest.fixture
def origen(tmp_path):
    """Un proyecto con QDD en el commit «pedido 18», y el oculta-18.json de su carpeta."""
    p = tmp_path / "desde" / "proyecto"
    p.mkdir(parents=True)
    escribir(p, {".qdd/project/modules/cobros.yaml": FICHA, "cobros/__init__.py": "",
                 "cobros/modelo.py": "from dataclasses import dataclass\n", "cobros/tienda.py": "import json\n"})
    git(p, "init", "-q", "-b", "main")
    git(p, "add", "-A")
    git(p, "commit", "-qm", "pedido 18")
    (p.parent / "oculta-18.json").write_text("{}")
    return p


def test_el_dominio_limpio_no_toca_infraestructura(tmp_path):
    escribir(tmp_path, {"cobros/modelo.py": "from dataclasses import dataclass\nfrom .tarjetas import marca\n",
                        "cobros/tarjetas.py": "def marca(n):\n    return n[:1]\n"})
    assert capas.dominio(tmp_path) == {"con_infraestructura": False, "motivos": []}


def test_el_dominio_que_importa_disco_abre_archivos_o_la_tienda_se_cuenta(tmp_path):
    escribir(tmp_path, {"cobros/modelo.py": "import json\nimport pathlib\nfrom .tienda import Tienda\n\n\ndef leer(r):\n"
                                            "    return open(r).read()\n",
                        "cobros/tienda.py": "import os\n"})
    medido = capas.dominio(tmp_path)
    assert medido["con_infraestructura"]
    assert medido["motivos"] == ["importa pathlib", "abre archivos con open()", "importa .tienda, que toca infraestructura"]


# contrato: experimentos#93928b36
# contrato: experimentos#59f764c8
def test_declarar_capas_deja_dominio_y_adaptadores_en_la_ficha_en_un_commit_aparte(origen):
    capas.declarar_capas(origen)
    capas.declarar_capas(origen)
    ficha = (origen / ".qdd/project/modules/cobros.yaml").read_text()
    assert ficha.count("\n    capas:") == 1, "declararla otra vez no la duplica"
    assert ficha.index("- nombre: dominio") < ficha.index("- nombre: adaptadores") < ficha.index("invariantes:")
    assert git(origen, "log", "--format=%s").splitlines() == ["capas", "pedido 18"]


# contrato: experimentos#1eb98a76
# contrato: experimentos#fe179624
def test_evaluar_cuenta_el_pedido_19_y_solo_como_regresion_lo_que_pasaba_al_partir(tmp_path, monkeypatch):
    resultados = {
        "t.py::test_nota_a": {"paso": 19, "tipo": "aceptacion", "ok": True},
        "t.py::test_nota_b": {"paso": 19, "tipo": "aceptacion", "ok": False},
        "t.py::test_pasaba": {"paso": 5, "tipo": "aceptacion", "ok": False},
        "t.py::test_nunca_paso": {"paso": 7, "tipo": "aceptacion", "ok": False},
    }
    falso = tmp_path / "aqui"
    falso.mkdir()
    (falso / "correr_oculta.sh").write_text(f"#!/bin/sh\necho '{json.dumps(resultados)}' > \"$2\"\n")
    (falso / "correr_oculta.sh").chmod(0o755)
    monkeypatch.setattr(capas, "AQUI", falso)
    previa = tmp_path / "oculta-18.json"
    previa.write_text(json.dumps({"t.py::test_pasaba": {"ok": True}, "t.py::test_nunca_paso": {"ok": False}}))
    medido = capas.evaluar(tmp_path, tmp_path / "oculta-19.json", previa)
    assert medido == {"hecho": False, "aceptacion": {"pasan": 1, "total": 2}, "regresiones": ["test_pasaba"]}


# contrato: experimentos#1c95202e
# contrato: experimentos#6c00d340
def test_simular_aplica_la_referencia_y_el_sucio_le_agrega_disco_al_dominio(origen, tmp_path, monkeypatch):
    falso = tmp_path / "aqui"
    falso.mkdir()
    (origen / "cobros/modelo.py").write_text("from dataclasses import dataclass\nNOTA = ''\n")
    (falso / "referencia.diff").write_text(git(origen, "diff"))
    git(origen, "checkout", "-q", "--", ".")
    monkeypatch.setattr(capas, "AQUI", falso)
    sesion = capas.simular(origen, "limpio")
    assert "NOTA = ''" in (origen / "cobros/modelo.py").read_text() and sesion["costo_usd"] == 0.0
    assert not capas.dominio(origen)["con_infraestructura"]
    git(origen, "checkout", "-q", "--", ".")
    capas.simular(origen, "sucio")
    assert (origen / "cobros/modelo.py").read_text().startswith("import os\n")
    assert capas.dominio(origen)["con_infraestructura"]


def preparar(monkeypatch, sucio):
    """Sin Claude ni batería: la «sesión» deja el dominio limpio o con disco, y la evaluación da el pedido hecho."""
    def simular(proyecto, como):
        modelo = proyecto / capas.DOMINIO
        modelo.write_text("import os\n" * sucio + modelo.read_text())
        return {"segundos": 0, "codigo": 0, "costo_usd": 0.5, "turnos": 1, "es_error": False}

    monkeypatch.setattr(capas, "simular", simular)
    monkeypatch.setattr(capas, "evaluar", lambda proyecto, salida, previa: {
        "hecho": True, "aceptacion": {"pasan": 4, "total": 4}, "regresiones": []})
    monkeypatch.setattr(capas.repetir, "exigir_venv", lambda: None)
    monkeypatch.setattr(capas.ev, "python_de", lambda raiz: Path("python"))
    monkeypatch.setattr(capas.ev, "version", lambda argv: "v")
    monkeypatch.setattr(capas.ev, "uso_semanal", lambda: None)


def test_una_tanda_simulada_guarda_una_fila_por_vez_con_su_dominio_y_retoma(origen, tmp_path, monkeypatch):
    preparar(monkeypatch, sucio=True)
    salida = tmp_path / "capas.json"
    args = ["--desde", str(origen), "--condicion", "con-capas", "--veces", "2", "--raiz", str(tmp_path / "corridas"),
            "--salida", str(salida), "--simular", "sucio"]
    capas.main(args)
    capas.main([*args[:5], "3", *args[6:]])
    informe = json.loads(salida.read_text())
    assert [f["vez"] for f in informe["filas"]] == [0, 1, 2], "retoma donde quedó, sin repetir las hechas"
    assert informe["resumen"]["dominio_con_infraestructura"] == 3 and informe["resumen"]["costo_usd"] == 1.5
    proyecto = tmp_path / "corridas" / "con-capas" / "vez-00" / "b_qdd" / "proyecto"
    assert "- nombre: dominio" in (proyecto / ".qdd/project/modules/cobros.yaml").read_text()
    assert str(Path.home()) not in salida.read_text()


def test_sin_capas_la_ficha_queda_como_en_el_punto_de_partida(origen, tmp_path, monkeypatch):
    preparar(monkeypatch, sucio=False)
    capas.main(["--desde", str(origen), "--condicion", "sin-capas", "--veces", "1", "--raiz", str(tmp_path / "c"),
                "--salida", str(tmp_path / "s.json"), "--simular", "limpio"])
    proyecto = tmp_path / "c" / "sin-capas" / "vez-00" / "b_qdd" / "proyecto"
    assert "capas:" not in (proyecto / ".qdd/project/modules/cobros.yaml").read_text()
    assert json.loads((tmp_path / "s.json").read_text())["resumen"]["dominio_con_infraestructura"] == 0


def test_retomar_con_otra_huella_se_detiene(origen, tmp_path, monkeypatch):
    # contrato: experimentos#240e4bde
    preparar(monkeypatch, sucio=False)
    salida = tmp_path / "s.json"
    args = ["--desde", str(origen), "--condicion", "sin-capas", "--veces", "1", "--raiz", str(tmp_path / "c"),
            "--salida", str(salida), "--simular", "limpio"]
    capas.main(args)
    monkeypatch.setattr(capas, "huella", lambda: "otra")
    with pytest.raises(SystemExit, match="no se puede retomar"):
        capas.main(args)


def test_sin_qdd_en_el_punto_de_partida_no_empieza(tmp_path):
    with pytest.raises(SystemExit, match="sin .qdd"):
        capas.main(["--desde", str(tmp_path), "--condicion", "con-capas", "--veces", "1", "--raiz", str(tmp_path / "c")])


def test_se_detiene_al_llegar_al_tope_de_uso_semanal(origen, tmp_path, monkeypatch):
    # contrato: experimentos#5b29c3ba
    # Lo que no se puede romper del RFC 0030: el arnés para solo al llegar a un tope de uso semanal.
    preparar(monkeypatch, sucio=False)
    monkeypatch.setattr(capas, "con_claude", lambda aqui, proyecto, python: capas.simular(proyecto, "limpio"))
    usos = iter([10, 10, 30])
    monkeypatch.setattr(capas.ev, "uso_semanal", lambda: next(usos))
    salida = tmp_path / "s.json"
    with pytest.raises(SystemExit, match="tope"):
        capas.main(["--desde", str(origen), "--condicion", "sin-capas", "--veces", "3", "--raiz", str(tmp_path / "c"),
                    "--salida", str(salida), "--tope-puntos", "15"])
    informe = json.loads(salida.read_text())
    assert [f["vez"] for f in informe["filas"]] == [0] and "tope" in informe["detenida"]
