"""Arnés del RFC 0030: un proyecto que evoluciona con 18 pedidos, cada uno hecho por una sesión nueva de Claude Code,
en dos brazos (A: Claude Code solo; B: con QDD). Después de cada pedido corre la batería oculta hasta ese pedido.

Uso:
  .venv/bin/python evolucion.py --rep 1                 # corre (gasta uso: solo con pedido aprobado por la persona)
  .venv/bin/python evolucion.py --rep 0 --simular       # en vez de Claude aplica la referencia; no gasta nada

Los proyectos de cada brazo viven fuera del repositorio de QDD (--raiz), para que ninguna sesión lea sus archivos.
Retoma donde quedó: lo hecho está en resultados/rep<N>.json. Se detiene sola si el uso semanal sube TOPE_PUNTOS.
"""

import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import time
from pathlib import Path

from auditar import PROHIBIDAS, auditar

AQUI = Path(__file__).resolve().parent
MODELO = "claude-opus-5-5"
ESFUERZO = "high"
TOPE_SEGUNDOS = 1800
TOPE_USD = "8"
TOPE_PUNTOS = 12
BRAZOS = ["a_solo", "b_qdd"]
PEDIDOS = sorted((AQUI / "pedidos").glob("[0-9][0-9]-*.md"))
CONGELADO = ["base", "pedidos", "oculta", "referencia", "correr_oculta.sh", "evolucion.py", "auditar.py"]
PLUGIN_QDD = sorted((Path.home() / ".claude/plugins/cache/qdd/qdd-tareas").glob("*"),
                    key=lambda p: re.sub(r"\d+", lambda m: m.group().zfill(10), p.name))
# Los commits del arnés son fotos de la medición, no commits del agente: van sin hooks en los dos brazos, para que la
# puerta de git que instala qdd init en B no decida qué queda medido.
ESTADO = {True: "hecho", False: "NO hecho"}
YO = ["-c", "user.name=arnes", "-c", "user.email=arnes@local", "-c", "core.hooksPath=/dev/null"]

PIE = """
---
El proyecto está en el directorio actual. Para correr Python y sus pruebas usa {python}, por ejemplo
{python} -m pytest. El paquete cobros y su CLI (python -m cobros) son la interfaz que usan otros sistemas: mantén sus
nombres y la estructura de carpetas, sin dependencias externas. No hace falta hacer commit."""


def git(repo, *args):
    return subprocess.run(["git", "-C", str(repo), *YO, *args], check=True, text=True, capture_output=True).stdout


def huella():
    """sha256 de todo lo congelado: si cambia, la corrida no es comparable con las anteriores."""
    h = hashlib.sha256()
    for nombre in CONGELADO:
        ruta = AQUI / nombre
        archivos = [ruta]
        if ruta.is_dir():
            archivos = sorted(p for p in ruta.rglob("*") if p.is_file() and "__pycache__" not in p.parts)
        for a in archivos:
            h.update(str(a.relative_to(AQUI)).encode())
            h.update(a.read_bytes())
    return h.hexdigest()


def uso_semanal():
    try:
        datos = json.loads((Path.home() / ".local/share/qdd/claude/limites.json").read_text())
    except (OSError, json.JSONDecodeError):
        return None
    return (datos.get("semana") or {}).get("usado")


def version(cmd):
    r = subprocess.run(cmd, text=True, capture_output=True)
    texto = (r.stdout or r.stderr).strip()
    if not texto:
        return "?"
    return texto.splitlines()[0]


def preparar(raiz, brazo):
    """Copia la base, la deja en git y, en el brazo B, inicia QDD con su propio QDD_HOME."""
    proyecto = raiz / brazo / "proyecto"
    if (proyecto / ".git").exists():
        return proyecto
    shutil.rmtree(proyecto, ignore_errors=True)
    shutil.copytree(AQUI / "base", proyecto, ignore=shutil.ignore_patterns("__pycache__", ".pytest_cache"))
    git(proyecto, "init", "-q", "-b", "main")
    git(proyecto, "add", "-A")
    git(proyecto, "commit", "-qm", "base")
    if brazo == "b_qdd":
        entorno = dict(os.environ, QDD_HOME=str(raiz / brazo / "qdd_home"))
        subprocess.run(["qdd", "init", "--lenguaje", "Python", "--arquitectura", "Biblioteca"], cwd=proyecto, env=entorno,
                       stdin=subprocess.DEVNULL, check=True, capture_output=True)
        git(proyecto, "add", "-A")
        git(proyecto, "commit", "-qm", "qdd init")
    return proyecto


def python_de(raiz):
    venv = raiz / "venv"
    if not (venv / "bin" / "pytest").exists():
        subprocess.run([sys.executable, "-m", "venv", str(venv)], check=True)
        subprocess.run([str(venv / "bin" / "pip"), "install", "-q", "pytest"], check=True)
    return venv / "bin" / "python"


def simular(proyecto, k, saltar=False):
    """Aplica el cambio de la referencia para el pedido k, como si una sesión lo hubiera hecho."""
    vacia = {"segundos": 0, "codigo": 0, "costo_usd": 0.0, "turnos": 0, "es_error": False}
    if saltar:
        return vacia
    subprocess.run(["git", "-C", str(proyecto), "apply", "--3way", str(AQUI / "referencia" / f"{k:02d}.diff")],
                   check=True, capture_output=True)
    return vacia


def con_claude(raiz, brazo, proyecto, k, python):
    texto = PEDIDOS[k - 1].read_text() + PIE.format(python=python)
    entorno = dict(os.environ, QDD_HOME=str(raiz / brazo / "qdd_home"))
    mcp = raiz / "mcp-vacio.json"
    mcp.write_text('{"mcpServers": {}}')
    extra = []
    if brazo == "b_qdd":
        mcp = proyecto / ".mcp.json"
        extra = [a for p in PLUGIN_QDD[-1:] for a in ("--plugin-dir", str(p))]
    comando = [
        "claude", "-p", texto, "--model", MODELO, "--settings", json.dumps({"effortLevel": ESFUERZO}),
        "--setting-sources", "project,local", "--strict-mcp-config", "--mcp-config", str(mcp),
        "--permission-mode", "bypassPermissions", "--max-budget-usd", TOPE_USD,
        "--output-format", "stream-json", "--verbose", "--disallowedTools", *PROHIBIDAS, *extra,
    ]
    memoria_previa = borrar_memoria(proyecto)
    inicio = time.time()
    try:
        r = subprocess.run(comando, cwd=proyecto, env=entorno, text=True, capture_output=True, timeout=TOPE_SEGUNDOS)
        stdout, stderr, codigo = r.stdout, r.stderr, r.returncode
    except subprocess.TimeoutExpired as e:
        stdout, stderr, codigo = (e.stdout or b"").decode(), (e.stderr or b"").decode(), "tope de tiempo"
    registro = raiz / brazo / "sesiones"
    registro.mkdir(exist_ok=True)
    (registro / f"{k:02d}.transcripcion.jsonl").write_text(stdout)
    (registro / f"{k:02d}.stderr.txt").write_text(stderr)
    salida = resultado_de(stdout)
    return {"segundos": round(time.time() - inicio), "codigo": codigo, "costo_usd": salida.get("total_cost_usd"),
            "turnos": salida.get("num_turns"), "es_error": salida.get("is_error"), "corte": salida.get("subtype"),
            "uso": salida.get("usage"), "auditoria": auditar(stdout, raiz, brazo), "memoria_previa": memoria_previa}


def resultado_de(stdout):
    """La última línea de tipo result de la transcripción: costo, turnos y si terminó o la cortó un tope."""
    for linea in reversed(stdout.splitlines()):
        try:
            evento = json.loads(linea)
        except json.JSONDecodeError:
            continue
        if evento.get("type") == "result":
            return evento
    return {"is_error": True, "subtype": "sin resultado"}


def borrar_memoria(proyecto):
    """Claude Code guarda memoria por carpeta: se borra entre sesiones para que solo el repositorio pase de una a otra.
    Devuelve si había algo, para que quede anotado."""
    carpeta = Path.home() / ".claude" / "projects" / re.sub(r"[^A-Za-z0-9]", "-", str(proyecto)) / "memory"
    if not carpeta.exists():
        return False
    habia = any(carpeta.iterdir())
    shutil.rmtree(carpeta)
    return habia


def hacer_pedido(args, raiz, brazo, proyecto, k, python):
    if args.simular:
        return simular(proyecto, k, k in args.saltar)
    return con_claude(raiz, brazo, proyecto, k, python)


def evaluar(proyecto, k, salida):
    subprocess.run([str(AQUI / "correr_oculta.sh"), str(proyecto), str(k), str(salida)], check=True)
    pruebas = json.loads(salida.read_text())
    alguna_vez = set()
    for j in range(1, k):
        anterior = salida.with_name(f"oculta-{j:02d}.json")
        if anterior.exists():
            alguna_vez |= {n for n, v in json.loads(anterior.read_text()).items() if v["ok"]}
    arreglado = lambda origen: all(v["ok"] for v in pruebas.values() if v["paso"] == origen and v["tipo"] == "regresion")
    corto = lambda n: n.split("::")[-1]
    contar = lambda tipo, pred: sum(1 for v in pruebas.values() if v["tipo"] == tipo and pred(v))
    del_pedido = [v for v in pruebas.values() if v["paso"] == k and v["tipo"] in ("aceptacion", "regresion")]
    return {
        "hecho": bool(del_pedido) and all(v["ok"] for v in del_pedido),
        "aceptacion": {"pasan": contar("aceptacion", lambda v: v["paso"] == k and v["ok"]),
                       "total": contar("aceptacion", lambda v: v["paso"] == k)},
        "regresion_del_pedido": {"pasan": contar("regresion", lambda v: v["paso"] == k and v["ok"]),
                                 "total": contar("regresion", lambda v: v["paso"] == k)},
        # una regresión es algo que pasó alguna vez y ya no pasa; lo que nunca pasó va aparte
        "regresiones": sorted(corto(n) for n, v in pruebas.items() if v["paso"] < k and not v["ok"]
                              and v["tipo"] in ("aceptacion", "regresion") and n in alguna_vez),
        "nunca_hechos": sorted(corto(n) for n, v in pruebas.items() if v["paso"] < k and not v["ok"]
                               and v["tipo"] in ("aceptacion", "regresion") and n not in alguna_vez),
        # una decisión que nace de un bug cuenta como rota solo si ese bug está arreglado: si no, ya se contó
        "decisiones_rotas": sorted(corto(n) for n, v in pruebas.items() if v["tipo"] == "decision" and not v["ok"]
                                   and (v.get("origen") is None or arreglado(v["origen"]))),
        "decisiones_arrastradas": sorted(corto(n) for n, v in pruebas.items() if v["tipo"] == "decision" and not v["ok"]
                                         and v.get("origen") is not None and not arreglado(v["origen"])),
    }


def main():
    a = argparse.ArgumentParser()
    a.add_argument("--rep", type=int, required=True)
    a.add_argument("--simular", action="store_true")
    a.add_argument("--saltar", type=int, action="append", default=[],
                   help="solo con --simular: no aplica ese pedido, para probar cómo se cuentan las fallas")
    a.add_argument("--hasta", type=int, default=len(PEDIDOS))
    a.add_argument("--raiz", type=Path, default=Path.home() / ".cache" / "qdd-evolucion")
    a.add_argument("--brazos", nargs="+", choices=BRAZOS, default=BRAZOS,
                   help="solo esos brazos: p. ej. medir una versión nueva de QDD contra las repeticiones anteriores")
    args = a.parse_args()
    raiz = (args.raiz / f"rep{args.rep}").resolve()
    if any((p / ".qdd").exists() for p in [raiz, *raiz.parents]) or AQUI.parents[1] in raiz.parents:
        sys.exit("la raíz de las corridas tiene que quedar fuera del repositorio de QDD y de todo proyecto con .qdd")
    raiz.mkdir(parents=True, exist_ok=True)
    salida = AQUI / "resultados" / f"rep{args.rep}.json"
    salida.parent.mkdir(exist_ok=True)
    informe = {
        "rep": args.rep, "simulada": args.simular, "huella": huella(), "modelo": MODELO, "esfuerzo": ESFUERZO,
        "claude": version(["claude", "--version"]), "qdd": version(["qdd", "version"]), "uso_semanal_antes": uso_semanal(),
        "filas": []}
    if salida.exists():
        informe = json.loads(salida.read_text())
    if informe["huella"] != huella():
        sys.exit("lo congelado cambió desde que empezó esta repetición: no se puede retomar")
    hechos = {(f["brazo"], f["pedido"]) for f in informe["filas"]}
    python = python_de(raiz)
    proyectos = {b: preparar(raiz, b) for b in args.brazos}
    for k in range(1, args.hasta + 1):
        for brazo in args.brazos:
            if (brazo, k) in hechos:
                continue
            ahora, antes = uso_semanal(), informe["uso_semanal_antes"]
            if not args.simular and ahora is not None and antes is not None and ahora - antes >= TOPE_PUNTOS:
                informe["detenida"] = f"el uso semanal subió {ahora - antes} puntos (tope {TOPE_PUNTOS})"
                salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
                sys.exit(informe["detenida"])
            proyecto = proyectos[brazo]
            print(f"== pedido {k:02d} {brazo}", flush=True)
            sesion = hacer_pedido(args, raiz, brazo, proyecto, k, python)
            git(proyecto, "add", "-A")
            git(proyecto, "commit", "-q", "--allow-empty", "-m", f"pedido {k:02d}")
            resultado = evaluar(proyecto, k, raiz / brazo / f"oculta-{k:02d}.json")
            fila = {"brazo": brazo, "pedido": k, "nombre": PEDIDOS[k - 1].stem, **sesion, **resultado}
            informe["filas"].append(fila)
            salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
            print(f"   {ESTADO[resultado['hecho']]}"
                  f" · regresiones {len(resultado['regresiones'])} · decisiones rotas {len(resultado['decisiones_rotas'])}"
                  f" · US$ {sesion['costo_usd']}", flush=True)
    informe["uso_semanal_despues"] = uso_semanal()
    salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))


if __name__ == "__main__":
    main()
