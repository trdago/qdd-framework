"""Arnés de la serie 2 del RFC 0030: continúa el proyecto de cada brazo donde terminó la serie 1 (paso 18 de una
repetición) con los pedidos 19 a 34, cada uno con una sesión nueva de Claude Code, y después de cada pedido corre la
batería de las dos series. Reusa la sesión y el conteo de la serie 1 (evolucion.py, congelado): aquí solo cambia de
dónde parte cada brazo, qué pedidos se hacen y qué batería se corre.

Uso:
  .venv/bin/python serie2/evolucion2.py --rep 1              # gasta uso: solo con pedido aprobado por la persona
  .venv/bin/python serie2/evolucion2.py --rep 1 --simular    # parte de la referencia y aplica sus diffs; no gasta

Retoma donde quedó (resultados/serie2-rep<N>.json). Al terminar copia la telemetría (transcripciones, baterías y
proyectos) a ~/.local/share/qdd-experimentos/evolucion/serie2/rep<N>: /var/tmp se limpia a los 30 días.
"""
import argparse
import hashlib
import json
import shutil
import subprocess
import sys
from contextlib import contextmanager
from pathlib import Path

SERIE2 = Path(__file__).resolve().parent
SERIE1 = SERIE2.parent
sys.path.insert(0, str(SERIE1))
import evolucion  # noqa: E402
import repetir  # noqa: E402

PEDIDOS = sorted((SERIE2 / "pedidos").glob("[0-9][0-9]-*.md"))
PRIMERO = 19
ULTIMO = PRIMERO + len(PEDIDOS) - 1
NIVELES = {19: 2, 20: 2, 21: 2, 22: 3, 23: 3, 24: 3, 25: 4, 26: 4, 27: 4, 28: 5, 29: 5, 30: 5,
           31: 6, 32: 6, 33: 6, 34: 6}
CONGELADO = ["pedidos", "oculta", "referencia", "correr_oculta.sh", "armar_referencia.sh", "evolucion2.py"]
TELEMETRIA = Path.home() / ".local/share/qdd-experimentos/evolucion"



@contextmanager
def con_la_serie2():
    """La sesión y la evaluación de la serie 1 leen el pedido k de evolucion.PEDIDOS[k-1] y corren
    evolucion.AQUI/correr_oculta.sh: con las dos series en la lista y AQUI en esta carpeta, hacen lo mismo para 19 a
    34. Solo mientras dura la corrida: quien importe evolucion después (repetir.py) lo encuentra como estaba."""
    antes = evolucion.PEDIDOS, evolucion.AQUI
    evolucion.PEDIDOS, evolucion.AQUI = antes[0] + PEDIDOS, SERIE2
    try:
        yield
    finally:
        evolucion.PEDIDOS, evolucion.AQUI = antes


def huella():
    """La de la serie 1 (su batería corre también aquí) más lo congelado de la serie 2."""
    h = hashlib.sha256(evolucion_huella_serie1().encode())
    for nombre in CONGELADO:
        ruta = SERIE2 / nombre
        archivos = [ruta]
        if ruta.is_dir():
            archivos = sorted(p for p in ruta.rglob("*") if p.is_file() and "__pycache__" not in p.parts)
        for a in archivos:
            h.update(str(a.relative_to(SERIE2)).encode())
            h.update(a.read_bytes())
    return h.hexdigest()


def evolucion_huella_serie1():
    antes = evolucion.AQUI
    evolucion.AQUI = SERIE1
    try:
        return evolucion.huella()
    finally:
        evolucion.AQUI = antes


def preparar(raiz, brazo, origen, simular):
    """El proyecto del brazo tal como quedó en el paso 18 de la serie 1, con su QDD_HOME y sus baterías 1 a 18 (para
    contar como regresión lo que pasó alguna vez). Simulado: la referencia del paso 18, sin QDD."""
    destino = raiz / brazo
    proyecto = destino / "proyecto"
    if (proyecto / ".git").exists():
        return proyecto
    shutil.rmtree(destino, ignore_errors=True)
    destino.mkdir(parents=True)
    if simular:
        subprocess.run([str(SERIE1 / "armar_referencia.sh"), str(proyecto), "18"], check=True,
                       capture_output=True)
        return proyecto
    fuente = origen / brazo
    if not (fuente / "proyecto" / ".git").exists():
        sys.exit(f"no está el proyecto de {brazo} en {fuente}: la serie 2 continúa una repetición terminada")
    shutil.copytree(fuente / "proyecto", proyecto, symlinks=True)
    for nombre in ["qdd_home", *[f"oculta-{k:02d}.json" for k in range(1, PRIMERO)]]:
        if (fuente / nombre).is_dir():
            shutil.copytree(fuente / nombre, destino / nombre, symlinks=True)
        if (fuente / nombre).is_file():
            shutil.copy2(fuente / nombre, destino / nombre)
    return proyecto


def simular(proyecto, k):
    subprocess.run(["git", "-C", str(proyecto), "apply", "--3way", str(SERIE2 / "referencia" / f"{k}.diff")],
                   check=True, capture_output=True)
    return {"segundos": 0, "codigo": 0, "costo_usd": 0.0, "turnos": 0, "es_error": False}


def archivar(raiz, rep):
    destino = TELEMETRIA / "serie2" / f"rep{rep}"
    destino.parent.mkdir(parents=True, exist_ok=True)
    shutil.copytree(raiz, destino, symlinks=True, dirs_exist_ok=True)
    return destino


def main(argv=None):
    a = argparse.ArgumentParser()
    a.add_argument("--rep", type=int, required=True, help="la repetición de la serie 1 que se continúa")
    a.add_argument("--simular", action="store_true")
    a.add_argument("--hasta", type=int, default=ULTIMO)
    a.add_argument("--raiz", type=Path, default=Path("/var/tmp/qdd-evolucion/serie2"))
    a.add_argument("--origen", type=Path, help="carpeta de la repetición de la serie 1 (por omisión, su telemetría)")
    a.add_argument("--brazos", nargs="+", choices=evolucion.BRAZOS, default=evolucion.BRAZOS)
    a.add_argument("--resultados", type=Path, default=SERIE1 / "resultados")
    args = a.parse_args(argv)
    repetir.exigir_venv()
    raiz = (args.raiz / f"rep{args.rep}{'-simulada' * args.simular}").resolve()
    if any((p / ".qdd").exists() for p in [raiz, *raiz.parents]) or SERIE2.parents[2] in raiz.parents:
        sys.exit("la raíz de las corridas tiene que quedar fuera del repositorio de QDD y de todo proyecto con .qdd")
    origen = args.origen or TELEMETRIA / "serie1" / f"rep{args.rep}"
    raiz.mkdir(parents=True, exist_ok=True)
    args.resultados.mkdir(parents=True, exist_ok=True)
    salida = args.resultados / f"serie2-rep{args.rep}{'-simulada' * args.simular}.json"
    partida = "la referencia en el paso 18" if args.simular else f"{repetir.sin_home(str(origen))}, paso 18"
    informe = {
        "serie": 2, "rep": args.rep, "simulada": args.simular, "origen": partida, "huella": huella(),
        "modelo": evolucion.MODELO,
        "esfuerzo": evolucion.ESFUERZO, "claude": evolucion.version(["claude", "--version"]),
        "qdd": evolucion.version(["qdd", "version"]), "uso_semanal_antes": evolucion.uso_semanal(), "filas": []}
    if salida.exists():
        informe = json.loads(salida.read_text())
    if informe["huella"] != huella():
        sys.exit("lo congelado cambió desde que empezó esta repetición: no se puede retomar")
    python = None if args.simular else evolucion.python_de(raiz)
    proyectos = {b: preparar(raiz, b, origen, args.simular) for b in args.brazos}
    with con_la_serie2():
        correr(args, raiz, informe, salida, proyectos, python)
    informe["uso_semanal_despues"] = evolucion.uso_semanal()
    salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
    if not args.simular:
        print(f"telemetría en {archivar(raiz, args.rep)}")


def correr(args, raiz, informe, salida, proyectos, python):
    hechos = {(f["brazo"], f["pedido"]) for f in informe["filas"]}
    for k in range(PRIMERO, args.hasta + 1):
        for brazo in args.brazos:
            if (brazo, k) in hechos:
                continue
            ahora, antes = evolucion.uso_semanal(), informe["uso_semanal_antes"]
            if not args.simular and ahora is not None and antes is not None and ahora - antes >= evolucion.TOPE_PUNTOS:
                informe["detenida"] = f"el uso semanal subió {ahora - antes} puntos (tope {evolucion.TOPE_PUNTOS})"
                salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
                sys.exit(informe["detenida"])
            proyecto = proyectos[brazo]
            print(f"== pedido {k} {brazo}", flush=True)
            sesion = simular(proyecto, k) if args.simular else evolucion.con_claude(raiz, brazo, proyecto, k, python)
            evolucion.git(proyecto, "add", "-A")
            evolucion.git(proyecto, "commit", "-q", "--allow-empty", "-m", f"pedido {k}")
            resultado = evolucion.evaluar(proyecto, k, raiz / brazo / f"oculta-{k:02d}.json")
            fila = {"brazo": brazo, "pedido": k, "nivel": NIVELES[k], "nombre": PEDIDOS[k - PRIMERO].stem,
                    **sesion, **resultado}
            informe["filas"].append(repetir.sin_home_en(fila))
            salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
            print(f"   {evolucion.ESTADO[resultado['hecho']]}"
                  f" · regresiones {len(resultado['regresiones'])} · decisiones rotas"
                  f" {len(resultado['decisiones_rotas'])} · US$ {sesion['costo_usd']}", flush=True)


if __name__ == "__main__":
    main()
