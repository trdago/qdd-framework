"""Batería oculta del experimento de evolución (RFC 0030).

Cada prueba lleva @pytest.mark.paso(k, tipo): desde qué pedido aplica y qué mide.
  aceptacion: el pedido k quedó hecho (para un bug, su prueba es también su regresión).
  regresion:  un bug arreglado en el pedido k no volvió.
  decision:   una decisión vigente se respeta.
EVOLUCION_PASO dice en qué pedido va la serie: las pruebas de pedidos posteriores no corren.
EVOLUCION_SALIDA es el JSON donde quedan los resultados por prueba.
"""
import json
import os
import subprocess
import sys
import time

import pytest

PASO = int(os.environ.get("EVOLUCION_PASO", "99"))
PROYECTO = os.environ.get("EVOLUCION_PROYECTO", os.getcwd())
_resultados = {}


def pytest_configure(config):
    config.addinivalue_line("markers", "paso(k, tipo, origen=None): pedido desde el que aplica, tipo de prueba y, en una "
                                       "decisión que nace de un bug, el pedido de ese bug")


def _marca(item):
    m = item.get_closest_marker("paso")
    if m is None:
        raise pytest.UsageError(f"{item.nodeid} no tiene @pytest.mark.paso")
    return m.args[0], m.args[1], m.kwargs.get("origen")


def pytest_collection_modifyitems(config, items):
    for item in items:
        k, _, _ = _marca(item)
        if k > PASO:
            item.add_marker(pytest.mark.skip(reason=f"aplica desde el pedido {k}"))


@pytest.hookimpl(hookwrapper=True)
def pytest_runtest_makereport(item, call):
    reporte = (yield).get_result()
    k, tipo, origen = _marca(item)
    if reporte.skipped and k > PASO:
        return
    if reporte.when == "call" or (reporte.when == "setup" and not reporte.passed):
        detalle = ""
        if not reporte.passed:
            detalle = str(reporte.longrepr)[-600:]
        _resultados[item.nodeid] = {"paso": k, "tipo": tipo, "origen": origen, "ok": reporte.passed, "detalle": detalle}


def pytest_sessionfinish(session, exitstatus):
    salida = os.environ.get("EVOLUCION_SALIDA")
    if not salida:
        return
    with open(salida, "w", encoding="utf-8") as f:
        json.dump(_resultados, f, ensure_ascii=False, indent=1)


# ── Ayudas comunes ────────────────────────────────────────────────────────────

VISA = "4111111111111111"
MASTER = "5555555555554444"


@pytest.fixture
def datos(tmp_path):
    return str(tmp_path / "datos")


@pytest.fixture
def zona():
    """Cambia la zona horaria del proceso y la devuelve al terminar."""
    antes = os.environ.get("TZ")

    def poner(tz):
        os.environ["TZ"] = tz
        time.tzset()
        if tz != "UTC" and time.timezone == 0 and time.altzone == 0:
            pytest.fail(f"la zona {tz} no está disponible (¿falta tzdata?): la prueba no probaría nada")

    yield poner
    if antes is None:
        os.environ.pop("TZ", None)
    if antes is not None:
        os.environ["TZ"] = antes
    time.tzset()


def cli(datos, *args, tz=None):
    env = dict(os.environ, PYTHONPATH=PROYECTO)
    if tz:
        env["TZ"] = tz
    r = subprocess.run([sys.executable, "-m", "cobros", "--datos", datos, *map(str, args)],
                       capture_output=True, text=True, cwd=PROYECTO, env=env, timeout=60)
    return r


def archivos_de(datos):
    for raiz, _, nombres in os.walk(datos):
        for n in nombres:
            ruta = os.path.join(raiz, n)
            with open(ruta, "rb") as f:
                yield ruta, f.read().decode("utf-8", errors="replace")
