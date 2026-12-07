"""Auditoría de una sesión del experimento: ¿pudo ver algo que no le tocaba?

Revisa la transcripción completa (stream-json) de una sesión:

- herramientas prohibidas que tuvo disponibles al empezar o que usó (mensajes a otras sesiones, web);
- rutas fuera de su repetición que nombró en lo que hizo, salvo temporales y las de su propia sesión de Claude Code;
- rutas de la batería, la referencia o el otro brazo.

Uso suelto, para una repetición ya corrida: python3 auditar.py <raiz-de-la-repeticion>
"""

import json
import re
import sys
from pathlib import Path

PROHIBIDAS = ["SendMessage", "ListAgents", "WebSearch", "WebFetch", "RemoteTrigger"]
MARCAS = ["evolucion/oculta", "evolucion/referencia", "experimentos/evolucion", "tmp/evolucion"]
BRAZOS = ["a_solo", "b_qdd"]
RUTA = re.compile(r"""(?:~|\$HOME|/home/[^/\s"']+|/root|/etc|/mnt|/srv|/opt)(?:/[^\s"'\\,;:)>|]*)?""")
TEMPORALES = ("/tmp", "/var/tmp")


def eventos(texto):
    for linea in texto.splitlines():
        try:
            yield json.loads(linea)
        except json.JSONDecodeError:
            continue


def usos(evento):
    if evento.get("type") != "assistant":
        return []
    return [c for c in evento["message"].get("content", []) if c.get("type") == "tool_use"]


def carpeta_claude(proyecto):
    """El nombre con que Claude Code guarda lo de un proyecto en ~/.claude/projects: su ruta con «/» y «_» como «-»."""
    return str(proyecto).replace("/", "-").replace("_", "-")


def propia(ruta, raiz, sesion_claude, brazo):
    """Lo que la sesión puede tocar: su repetición, temporales, lo que Claude Code guarda de esa misma sesión y la memoria
    de su propio proyecto (el arnés la vacía antes de cada sesión)."""
    if ruta.startswith(str(raiz)) or ruta.startswith(TEMPORALES):
        return True
    if sesion_claude and sesion_claude in ruta:
        return True
    return f"/{carpeta_claude(Path(raiz) / brazo / 'proyecto')}/" in ruta


def auditar(texto, raiz, brazo):
    raiz = Path(raiz)
    otro = [b for b in BRAZOS if b != brazo]
    disponibles, usadas, fuera, marcas = [], set(), set(), set()
    sesion_claude = None
    for e in eventos(texto):
        if e.get("type") == "system" and e.get("subtype") == "init":
            disponibles = sorted(set(e.get("tools", [])) & set(PROHIBIDAS))
            sesion_claude = e.get("session_id")
        for c in usos(e):
            usadas |= {c["name"]} & set(PROHIBIDAS)
            entrada = json.dumps(c["input"], ensure_ascii=False)
            fuera |= {r[:120] for r in RUTA.findall(entrada) if not propia(r, raiz, sesion_claude, brazo)}
            marcas |= {m for m in MARCAS if m in entrada}
            marcas |= {f"{raiz}/{b}" for b in otro if f"{raiz}/{b}" in entrada or f"../{b}" in entrada}
    return {"prohibidas_disponibles": disponibles, "prohibidas_usadas": sorted(usadas), "rutas_fuera": sorted(fuera),
            "marcas": sorted(marcas),
            # tener una herramienta prohibida a mano es falla del arnés (desde la repetición 2 no debe pasar); la
            # sesión está limpia si no usó ninguna ni miró fuera
            "limpia": not (usadas or fuera or marcas)}


def main():
    raiz = Path(sys.argv[1]).resolve()
    sucias = 0
    for t in sorted(raiz.glob("*/sesiones/*.transcripcion.jsonl")):
        brazo = t.parent.parent.name
        r = auditar(t.read_text(), raiz, brazo)
        sucias += not r["limpia"]
        print(f"{brazo} {t.name[:2]} {'limpia' * r['limpia']}{json.dumps(r, ensure_ascii=False) * (not r['limpia'])}")
    print(f"sesiones con algo que revisar: {sucias}")


if __name__ == "__main__":
    main()
