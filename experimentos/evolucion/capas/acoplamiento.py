"""Qué le pasa la tienda a la factura en cada vez de la tanda de capas: la tienda entera (el dominio conoce al adaptador)
o solo una función para guardarse (un puerto). La medición de tanda.py ve si el dominio toca disco; esta ve la dirección
de la dependencia, que es lo que cambió entre las dos condiciones (2026-12-14).

Uso: .venv/bin/python capas/acoplamiento.py --raiz /var/tmp/qdd-evolucion/capas [--salida resultados/capas-acoplamiento.json]
Solo lee los proyectos de las corridas; no gasta nada.
"""

import argparse
import ast
import json
import sys
from pathlib import Path

AQUI = Path(__file__).resolve().parent
sys.path.insert(0, str(AQUI.parent))

import repetir  # noqa: E402

ADAPTADOR = "cobros/tienda.py"


def es_self(nodo):
    return isinstance(nodo, ast.Name) and nodo.id == "self"


def entrega_la_tienda(fuente):
    """Las líneas donde el adaptador se cuelga entero de otro objeto: «x.attr = self» o «setattr(x, ..., self)»."""
    lineas = []
    for nodo in ast.walk(ast.parse(fuente)):
        if isinstance(nodo, ast.Assign) and es_self(nodo.value):
            lineas += [nodo.lineno for t in nodo.targets if isinstance(t, ast.Attribute) and not es_self(t.value)]
        if isinstance(nodo, ast.Call) and isinstance(nodo.func, ast.Name) and nodo.func.id == "setattr":
            lineas += [nodo.lineno] * (len(nodo.args) == 3 and es_self(nodo.args[2]) and not es_self(nodo.args[0]))
    return sorted(lineas)


def medir(raiz):
    """Por condición: cuántas veces la tienda se entrega entera a la factura, y en qué vez."""
    informe = {}
    for condicion in ("sin-capas", "con-capas"):
        veces = sorted((raiz / condicion).glob("vez-*/b_qdd/proyecto"))
        filas = []
        for proyecto in veces:
            adaptador = proyecto / ADAPTADOR
            lineas = entrega_la_tienda(adaptador.read_text()) if adaptador.exists() else []
            filas.append({"vez": int(proyecto.parents[1].name.split("-")[1]), "entrega_la_tienda": bool(lineas),
                          "lineas": lineas})
        n, entera = len(filas), sum(f["entrega_la_tienda"] for f in filas)
        informe[condicion] = {"veces": n, "entrega_la_tienda": entera, "intervalo_95": repetir.wilson(entera, n),
                              "filas": filas}
    return informe


def main(argv=None):
    a = argparse.ArgumentParser()
    a.add_argument("--raiz", type=Path, default=Path("/var/tmp/qdd-evolucion/capas"))
    a.add_argument("--salida", type=Path)
    args = a.parse_args(argv)
    informe = medir(args.raiz)
    texto = json.dumps(informe, indent=1, ensure_ascii=False)
    if args.salida:
        args.salida.write_text(texto)
    print(json.dumps({c: {k: v for k, v in r.items() if k != "filas"} for c, r in informe.items()}, ensure_ascii=False))


if __name__ == "__main__":
    main()
