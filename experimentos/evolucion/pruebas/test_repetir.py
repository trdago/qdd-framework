"""repetir.py: el mismo pedido muchas veces desde el mismo punto de partida, para saber si una falla fue suerte o es
sistemática (la persona, 2026-12-07). Sin Claude: --simular aplica la referencia."""
import json
import subprocess
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import repetir  # noqa: E402

AQUI = Path(__file__).resolve().parents[1]


@pytest.fixture
def origen(tmp_path):
    destino = tmp_path / "origen"
    subprocess.run([str(AQUI / "armar_referencia.sh"), str(destino), "10"], check=True, capture_output=True)
    return destino


def test_parte_del_pedido_pedido_sin_ver_los_siguientes(origen, tmp_path):
    proyecto = tmp_path / "copia"
    repetir.partir(origen, 9, proyecto)
    mensajes = subprocess.run(["git", "-C", str(proyecto), "log", "--all", "--format=%s"], capture_output=True,
                              text=True, check=True).stdout.split()
    assert mensajes[0] == "09" and "10" not in mensajes, "la sesión no puede ver en git lo que hicieron las siguientes"
    assert not subprocess.run(["git", "-C", str(proyecto), "remote"], capture_output=True, text=True).stdout.strip()


def test_encuentra_el_commit_del_arnes_y_el_de_la_referencia(origen):
    assert repetir.commit_de(origen, 9)
    with pytest.raises(SystemExit):
        repetir.commit_de(origen, 17)


def test_resumen_dice_cuantas_veces_se_rompio_cada_prueba_con_su_intervalo():
    filas = [{"vez": i, "regresiones": ["test_exportar_csv"] if i < 3 else [], "costo_usd": 0.5} for i in range(10)]
    r = repetir.resumen(filas)
    assert r["veces"] == 10 and r["con_regresion"] == 3 and r["por_prueba"] == {"test_exportar_csv": 3}
    bajo, alto = r["intervalo_95"]
    assert 0.10 < bajo < 0.11 and 0.60 < alto < 0.61
    assert r["costo_usd"] == 5.0


def test_sin_fallas_el_intervalo_dice_hasta_donde_podria_ser_suerte():
    r = repetir.resumen([{"vez": i, "regresiones": [], "costo_usd": 0.5} for i in range(20)])
    assert r["con_regresion"] == 0 and r["intervalo_95"][0] == 0 and 0.16 < r["intervalo_95"][1] < 0.17


def test_simulado_corre_el_circuito_y_retoma(origen, tmp_path):
    raiz = tmp_path / "corridas"
    args = ["--desde", str(origen), "--pedido", "10", "--veces", "2", "--nombre", "prueba", "--raiz", str(raiz),
            "--simular", "--salida", str(tmp_path / "r.json")]
    repetir.main(args)
    informe = json.loads((tmp_path / "r.json").read_text())
    assert [f["vez"] for f in informe["filas"]] == [0, 1]
    assert all(f["hecho"] and not f["regresiones"] for f in informe["filas"])
    repetir.main([*args[:5], "3", *args[6:]])
    informe = json.loads((tmp_path / "r.json").read_text())
    assert [f["vez"] for f in informe["filas"]] == [0, 1, 2], "retoma donde quedó, sin repetir las hechas"


def test_la_raiz_por_omision_queda_fuera_de_todo_proyecto_con_qdd():
    # El primer pedido (2026-12-07) falló: la raíz estaba en ~/.cache y el HOME tiene ~/.qdd, la carpeta central de QDD.
    raiz = repetir.argumentos(["--desde", "x", "--pedido", "10", "--veces", "1", "--nombre", "n"]).raiz.resolve()
    assert Path.home() not in raiz.parents
    assert not any((p / ".qdd").exists() for p in [raiz, *raiz.parents])


def test_los_resultados_no_guardan_la_carpeta_personal():
    # Los resultados van al repositorio: la ruta del proyecto medido se guarda con ~ en vez del HOME.
    assert repetir.sin_home(Path.home() / "x" / "proyecto") == "~/x/proyecto"
    assert repetir.sin_home(Path("/var/tmp/p")) == "/var/tmp/p"


def test_la_fila_no_guarda_la_carpeta_personal_en_ninguna_parte():
    # contrato: experimentos#e2e3755b
    # 2026-12-08: el pedido 05 guardó las rutas que vio la auditoría de la sesión con el HOME completo.
    home = str(Path.home())
    fila = {"vez": 0, "auditoria": {"rutas_fuera": [home + "/.local/qdd", "/var/tmp/x"], "limpia": False}, "nota": home}
    limpia = repetir.sin_home_en(fila)
    assert limpia["auditoria"]["rutas_fuera"] == ["~/.local/qdd", "/var/tmp/x"]
    assert limpia["nota"] == "~" and limpia["vez"] == 0 and limpia["auditoria"]["limpia"] is False


def test_sin_el_venv_de_la_bateria_lo_dice_antes_de_empezar(tmp_path, monkeypatch):
    # contrato: experimentos#47687b83
    # correr_oculta.sh (congelado) calla que falta .venv y la falla salía lejos, como un oculta-NN.json que no existe.
    monkeypatch.setattr(repetir.ev, "AQUI", tmp_path)
    with pytest.raises(SystemExit, match=r"\.venv"):
        repetir.exigir_venv()
