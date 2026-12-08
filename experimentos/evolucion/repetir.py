"""El mismo pedido muchas veces desde el mismo punto de partida (la persona, 2026-12-07: «generar más pruebas de ese
estilo, las suficientes para saber si es suerte o es sistemático»). Parte de un proyecto ya medido (un commit por
pedido), deja solo la historia hasta el pedido anterior, corre una sesión nueva por vez y la batería oculta.

Uso:
  .venv/bin/python repetir.py --desde <proyecto medido> --pedido 10 --veces 10 --nombre qdd-rep5 --qdd <binario>
  .venv/bin/python repetir.py ... --simular      # aplica la referencia en vez de Claude; no gasta nada

Gasta uso de Claude sin --simular: solo con un pedido aprobado por la persona. Retoma donde quedó.
"""

import argparse
import hashlib
import json
import math
import os
import shutil
import subprocess
import sys
from pathlib import Path

import evolucion as ev

Z95 = 1.96


def commit_de(repo, k):
    """El commit del pedido k: «pedido 09» en una medición, «09» en la referencia."""
    salida = subprocess.run(["git", "-C", str(repo), "log", "--format=%H %s"], check=True, text=True,
                            capture_output=True).stdout
    for linea in salida.splitlines():
        sha, _, mensaje = linea.partition(" ")
        if mensaje in (f"pedido {k:02d}", f"{k:02d}"):
            return sha
    sys.exit(f"{repo} no tiene el commit del pedido {k:02d}")


def partir(origen, k, destino):
    """Un repo nuevo con la historia hasta el pedido k y nada más: la sesión no ve en git lo que vino después."""
    sha = commit_de(origen, k)
    shutil.rmtree(destino, ignore_errors=True)
    destino.mkdir(parents=True)
    ev.git(destino, "init", "-q", "-b", "main")
    ev.git(destino, "fetch", "-q", str(Path(origen).resolve()), sha)
    ev.git(destino, "reset", "-q", "--hard", "FETCH_HEAD")
    return destino


def wilson(exitos, n):
    """Intervalo de confianza del 95 % de una proporción: con pocas veces dice cuánto podría ser suerte."""
    if n == 0:
        return [0.0, 1.0]
    p = exitos / n
    base = 1 + Z95**2 / n
    centro = (p + Z95**2 / (2 * n)) / base
    margen = Z95 * math.sqrt(p * (1 - p) / n + Z95**2 / (4 * n * n)) / base
    return [max(0.0, round(centro - margen, 4)), min(1.0, round(centro + margen, 4))]


def resumen(filas):
    por_prueba = {}
    for f in filas:
        for prueba in f["regresiones"]:
            por_prueba[prueba] = por_prueba.get(prueba, 0) + 1
    con = sum(1 for f in filas if f["regresiones"])
    return {"veces": len(filas), "con_regresion": con, "intervalo_95": wilson(con, len(filas)), "por_prueba": por_prueba,
            "costo_usd": round(sum(f.get("costo_usd") or 0 for f in filas), 2)}


def sin_home_en(valor):
    """El valor (dict, lista o texto) con la carpeta personal cambiada por ~ en todo texto que empiece con ella."""
    if isinstance(valor, dict):
        return {k: sin_home_en(v) for k, v in valor.items()}
    if isinstance(valor, list):
        return [sin_home_en(v) for v in valor]
    if isinstance(valor, str):
        return sin_home(valor)
    return valor


def exigir_venv():
    """correr_oculta.sh (congelado) corre la batería con .venv y calla si no está: se exige antes de gastar."""
    if not (ev.AQUI / ".venv" / "bin" / "python").exists():
        sys.exit(f"falta {ev.AQUI / '.venv'}: python3 -m venv .venv && .venv/bin/pip install pytest (ver README)")


def sin_home(ruta):
    """La ruta sin la carpeta personal: los resultados van al repositorio."""
    texto, home = str(ruta), str(Path.home())
    if texto == home or texto.startswith(home + os.sep):
        return "~" + texto[len(home):]
    return texto


def huella_de(binario):
    if not binario:
        return None
    return hashlib.sha256(Path(binario).read_bytes()).hexdigest()


def argumentos(argv):
    a = argparse.ArgumentParser()
    a.add_argument("--desde", type=Path, required=True, help="proyecto medido, con un commit por pedido")
    a.add_argument("--pedido", type=int, required=True, help="el pedido que se repite; parte del anterior")
    a.add_argument("--veces", type=int, required=True)
    a.add_argument("--nombre", required=True, help="la condición: carpeta y archivo de resultados")
    a.add_argument("--brazo", choices=ev.BRAZOS, help="por omisión b_qdd si el proyecto tiene .qdd")
    a.add_argument("--qdd", type=Path, help="binario de qdd de la condición (va primero en el PATH)")
    a.add_argument("--oculta-previa", type=Path, help="carpeta con oculta-NN.json anteriores (por omisión, la del proyecto)")
    a.add_argument("--raiz", type=Path, default=Path("/var/tmp/qdd-evolucion/repetir"),
                   help="fuera del HOME: ~/.qdd es la carpeta central de QDD")
    a.add_argument("--salida", type=Path)
    a.add_argument("--tope-puntos", type=int, default=ev.TOPE_PUNTOS)
    a.add_argument("--simular", action="store_true")
    return a.parse_args(argv)


def main(argv=None):
    args = argumentos(argv)
    raiz = (args.raiz / args.nombre).resolve()
    if any((p / ".qdd").exists() for p in [raiz, *raiz.parents]) or ev.AQUI.parents[1] in raiz.parents:
        sys.exit("la raíz de las corridas tiene que quedar fuera del repositorio de QDD y de todo proyecto con .qdd")
    exigir_venv()
    raiz.mkdir(parents=True, exist_ok=True)
    k = args.pedido
    brazo = args.brazo or ("b_qdd" if (args.desde / ".qdd").exists() else "a_solo")
    previa = args.oculta_previa or args.desde.parent
    salida = args.salida or ev.AQUI / "resultados" / f"repetir-{args.nombre}.json"
    salida.parent.mkdir(parents=True, exist_ok=True)
    if args.qdd:
        os.environ["PATH"] = f"{args.qdd.resolve().parent}{os.pathsep}{os.environ['PATH']}"
    condicion = {"desde": sin_home(args.desde), "pedido": k, "brazo": brazo, "huella": ev.huella(),
                 "qdd_sha256": huella_de(args.qdd), "simulada": args.simular}
    informe = {**condicion, "modelo": ev.MODELO, "esfuerzo": ev.ESFUERZO, "claude": ev.version(["claude", "--version"]),
               "qdd": ev.version(["qdd", "version"]), "uso_semanal_antes": ev.uso_semanal(), "filas": []}
    if salida.exists():
        informe = json.loads(salida.read_text())
    if any(informe.get(c) != v for c, v in condicion.items()):
        sys.exit("la condición cambió desde que empezó (punto de partida, binario o lo congelado): no se puede retomar")
    python = ev.python_de(raiz)
    hechas = {f["vez"] for f in informe["filas"]}
    for vez in range(args.veces):
        if vez in hechas:
            continue
        ahora, antes = ev.uso_semanal(), informe["uso_semanal_antes"]
        if not args.simular and ahora is not None and antes is not None and ahora - antes >= args.tope_puntos:
            informe["detenida"] = f"el uso semanal subió {ahora - antes} puntos (tope {args.tope_puntos})"
            salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
            sys.exit(informe["detenida"])
        aqui = raiz / f"vez-{vez:02d}"
        proyecto = partir(args.desde, k - 1, aqui / brazo / "proyecto")
        for j in range(1, k):
            anterior = previa / f"oculta-{j:02d}.json"
            if anterior.exists():
                shutil.copy(anterior, aqui / brazo / anterior.name)
        print(f"== {args.nombre} · vez {vez + 1} de {args.veces} · pedido {k:02d} {brazo}", flush=True)
        sesion = ev.simular(proyecto, k) if args.simular else ev.con_claude(aqui, brazo, proyecto, k, python)
        ev.git(proyecto, "add", "-A")
        ev.git(proyecto, "commit", "-q", "--allow-empty", "-m", f"pedido {k:02d}")
        resultado = ev.evaluar(proyecto, k, aqui / brazo / f"oculta-{k:02d}.json")
        informe["filas"].append(sin_home_en({"vez": vez, **sesion, **resultado}))
        informe["resumen"] = resumen(informe["filas"])
        salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
        print(f"   {ev.ESTADO[resultado['hecho']]} · regresiones {resultado['regresiones']} · US$ {sesion['costo_usd']}",
              flush=True)
    informe["uso_semanal_despues"] = ev.uso_semanal()
    informe["resumen"] = resumen(informe["filas"])
    salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
    print(json.dumps(informe["resumen"], ensure_ascii=False))


if __name__ == "__main__":
    main()
