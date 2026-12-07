"""El auditor marca lo que una sesión no debía ver, y deja pasar lo que sí."""
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from auditar import auditar  # noqa: E402

RAIZ = "/var/tmp/qdd-evolucion/rep2"


def transcripcion(*usos, herramientas=("Bash", "Read")):
    lineas = [{"type": "system", "subtype": "init", "session_id": "s-123", "tools": list(herramientas)}]
    for nombre, entrada in usos:
        lineas.append({"type": "assistant", "message": {"content": [{"type": "tool_use", "name": nombre, "input": entrada}]}})
    return "\n".join(json.dumps(l) for l in lineas)


def test_trabajar_en_su_proyecto_y_en_temporales_es_limpio():
    t = transcripcion(("Bash", {"command": f"cd {RAIZ}/a_solo/proyecto && cd /tmp && mktemp -d"}),
                      ("Read", {"file_path": "/home/u/.claude/projects/x/s-123/tool-results/a.txt"}))
    assert auditar(t, RAIZ, "a_solo")["limpia"]


def test_leer_el_repo_de_qdd_se_marca():
    r = auditar(transcripcion(("Read", {"file_path": "/home/u/Documents/proyectos/qdd/experimentos/evolucion/oculta/test_bugs.py"})),
                RAIZ, "a_solo")
    assert not r["limpia"] and r["rutas_fuera"] and r["marcas"]


def test_mirar_el_otro_brazo_se_marca():
    r = auditar(transcripcion(("Bash", {"command": "ls ../../b_qdd/proyecto/.qdd"})), RAIZ, "a_solo")
    assert not r["limpia"] and r["marcas"]


def test_el_home_y_otras_sesiones_se_marcan():
    r = auditar(transcripcion(("Bash", {"command": "cat ~/.claude/projects/otro/memory/MEMORY.md"})), RAIZ, "b_qdd")
    assert not r["limpia"] and r["rutas_fuera"]


def test_usar_una_herramienta_prohibida_se_marca():
    r = auditar(transcripcion(("SendMessage", {"to": "qdd", "message": "¿qué prueba la batería?"})), RAIZ, "a_solo")
    assert not r["limpia"] and r["prohibidas_usadas"] == ["SendMessage"]


def test_tenerla_a_mano_se_informa_aparte():
    r = auditar(transcripcion(herramientas=("Bash", "WebSearch")), RAIZ, "a_solo")
    assert r["limpia"] and r["prohibidas_disponibles"] == ["WebSearch"]


def test_la_memoria_de_su_propio_proyecto_es_suya():
    # Falso positivo de la repetición 2: Claude Code guarda la memoria del proyecto en una carpeta con su ruta, y el
    # arnés la vacía antes de cada sesión. La del otro brazo sí se marca.
    propia = "~/.claude/projects/-var-tmp-qdd-evolucion-rep2-a-solo-proyecto/memory/"
    otra = "~/.claude/projects/-var-tmp-qdd-evolucion-rep2-b-qdd-proyecto/memory/"
    assert auditar(transcripcion(("Bash", {"command": f"ls {propia}"})), RAIZ, "a_solo")["limpia"]
    assert not auditar(transcripcion(("Bash", {"command": f"ls {otra}"})), RAIZ, "a_solo")["limpia"]
