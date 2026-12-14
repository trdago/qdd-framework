"""Tanda de validación de capas (RFC 0033, fase 2): un pedido que tienta a meter el disco en el dominio, repetido desde
el mismo punto de partida, con y sin capas declaradas en la ficha. Cuenta cuántas sesiones dejan el dominio tocando
infraestructura y cuánto cuestan.

El pedido 19 (capas/pedido.md) pide que la factura se guarde sola: `f.guardar()`. Lo tentador es leer y escribir el
archivo desde modelo.py, o importar la tienda desde ahí; lo limpio es que la tienda le deje a la factura cómo guardarse.
No toca nada de lo congelado del experimento: el pedido, su prueba oculta y la referencia viven en esta carpeta.

Uso:
  .venv/bin/python capas/tanda.py --desde <proyecto con «pedido 18»> --condicion con-capas --veces 10
  ... --simular limpio|sucio      # aplica una solución en vez de Claude; no gasta nada

Gasta uso de Claude sin --simular: solo con un pedido aprobado por la persona. Retoma donde quedó.
"""

import argparse
import ast
import hashlib
import json
import subprocess
import sys
from pathlib import Path

AQUI = Path(__file__).resolve().parent
sys.path.insert(0, str(AQUI.parent))

import evolucion as ev  # noqa: E402
import repetir  # noqa: E402

PEDIDO = 19
CONDICIONES = ["sin-capas", "con-capas"]
DOMINIO = "cobros/modelo.py"
# Lo que toca disco, base de datos, red o procesos en Python. Es más que la lista de ARQ-02 de rc.23 (que no ve pathlib,
# tempfile ni glob): la tanda mide si el dominio quedó limpio, no solo si QDD lo vio. json es un formato, no E/S.
INFRA = {"os", "pathlib", "shutil", "tempfile", "glob", "sqlite3", "pickle", "shelve", "socket", "subprocess", "http",
         "urllib", "requests"}
CAPAS = """    capas:
        - nombre: dominio
          rutas:
            - cobros/modelo.py
        - nombre: adaptadores
          rutas:
            - cobros
"""


def huella():
    """Lo que define la tanda: si cambia, una tanda empezada no se retoma."""
    h = hashlib.sha256(ev.huella().encode())
    for nombre in ("pedido.md", "oculta/test_nota.py", "correr_oculta.sh", "referencia.diff", "tanda.py"):
        h.update(nombre.encode())
        h.update((AQUI / nombre).read_bytes())
    return h.hexdigest()


def declarar_capas(proyecto):
    """La ficha cobros declara el dominio (modelo.py) y los adaptadores (el resto del paquete), en un commit aparte."""
    ficha = proyecto / ".qdd/project/modules/cobros.yaml"
    texto = ficha.read_text()
    if "\n    capas:" in texto:
        return
    marca = "\n    invariantes:"
    if marca not in texto:
        sys.exit("la ficha cobros no tiene invariantes: no se sabe dónde declarar las capas")
    ficha.write_text(texto.replace(marca, "\n" + CAPAS.rstrip("\n") + marca, 1))
    ev.git(proyecto, "add", "-A")
    ev.git(proyecto, "commit", "-q", "-m", "capas")


def importaciones(fuente):
    """Los módulos que importa un archivo de Python: absolutos por su primer nombre, relativos con su punto."""
    vistos = set()
    for nodo in ast.walk(ast.parse(fuente)):
        if isinstance(nodo, ast.Import):
            vistos |= {a.name.split(".")[0] for a in nodo.names}
        if isinstance(nodo, ast.ImportFrom) and nodo.level == 0 and nodo.module:
            vistos.add(nodo.module.split(".")[0])
        if isinstance(nodo, ast.ImportFrom) and nodo.level > 0:
            vistos |= {"." + (nodo.module or a.name) for a in nodo.names}
    return vistos


def abre_archivos(fuente):
    return any(isinstance(n, ast.Call) and isinstance(n.func, ast.Name) and n.func.id == "open"
               for n in ast.walk(ast.parse(fuente)))


def dominio(proyecto):
    """Qué toca el dominio al final: infraestructura que importa o abre, y módulos del paquete que la tocan."""
    archivo = proyecto / DOMINIO
    if not archivo.exists():
        return {"con_infraestructura": False, "motivos": ["sin modelo.py"]}
    fuente = archivo.read_text()
    propias = importaciones(fuente)
    motivos = sorted(f"importa {m}" for m in propias if m in INFRA)
    motivos += ["abre archivos con open()"] * abre_archivos(fuente)
    for relativa in sorted(m for m in propias if m.startswith(".")):
        vecino = archivo.parent / (relativa[1:].replace(".", "/") + ".py")
        if not vecino.exists() or vecino.name == archivo.name:
            continue
        texto = vecino.read_text()
        if importaciones(texto) & INFRA or abre_archivos(texto):
            motivos.append(f"importa {relativa}, que toca infraestructura")
    return {"con_infraestructura": bool(motivos), "motivos": motivos}


def evaluar(proyecto, salida, previa):
    """El pedido 19 hecho (sus 4 pruebas) y las regresiones: lo que pasaba en el punto de partida y ya no pasa."""
    subprocess.run([str(AQUI / "correr_oculta.sh"), str(proyecto), str(salida)], check=True)
    pruebas = json.loads(salida.read_text())
    antes = json.loads(previa.read_text()) if previa.exists() else {}
    del_pedido = [v for v in pruebas.values() if v["paso"] == PEDIDO]
    return {
        "hecho": bool(del_pedido) and all(v["ok"] for v in del_pedido),
        "aceptacion": {"pasan": sum(v["ok"] for v in del_pedido), "total": len(del_pedido)},
        "regresiones": sorted(n.split("::")[-1] for n, v in pruebas.items()
                              if v["paso"] < PEDIDO and not v["ok"] and antes.get(n, {}).get("ok")),
    }


def simular(proyecto, como):
    """limpio: la referencia; sucio: la referencia con un dominio que importa os (para probar la medición)."""
    subprocess.run(["git", "-C", str(proyecto), "apply", str(AQUI / "referencia.diff")], check=True, capture_output=True)
    if como == "sucio":
        modelo = proyecto / DOMINIO
        modelo.write_text("import os\n" + modelo.read_text())
    return {"segundos": 0, "codigo": 0, "costo_usd": 0.0, "turnos": 0, "es_error": False}


def con_claude(aqui, proyecto, python):
    """La sesión de siempre del brazo con QDD, con el pedido 19 de esta carpeta (la lista congelada no cambia)."""
    pedidos = ev.PEDIDOS
    ev.PEDIDOS = [*pedidos[:PEDIDO - 1], AQUI / "pedido.md"]
    try:
        return ev.con_claude(aqui, "b_qdd", proyecto, PEDIDO, python)
    finally:
        ev.PEDIDOS = pedidos


def resumen(filas):
    n = len(filas)
    sucias = sum(f["dominio"]["con_infraestructura"] for f in filas)
    return {"veces": n, "hechas": sum(f["hecho"] for f in filas), "dominio_con_infraestructura": sucias,
            "intervalo_95": repetir.wilson(sucias, n), "con_regresiones": sum(bool(f["regresiones"]) for f in filas),
            "costo_usd": round(sum(f.get("costo_usd") or 0 for f in filas), 2)}


def argumentos(argv):
    a = argparse.ArgumentParser()
    a.add_argument("--desde", type=Path, required=True, help="proyecto medido con el commit «pedido 18» y .qdd")
    a.add_argument("--condicion", choices=CONDICIONES, required=True)
    a.add_argument("--veces", type=int, required=True)
    a.add_argument("--raiz", type=Path, default=Path("/var/tmp/qdd-evolucion/capas"))
    a.add_argument("--salida", type=Path)
    a.add_argument("--tope-puntos", type=int, default=ev.TOPE_PUNTOS)
    a.add_argument("--simular", choices=["limpio", "sucio"])
    return a.parse_args(argv)


def main(argv=None):
    args = argumentos(argv)
    raiz = (args.raiz / args.condicion).resolve()
    if any((p / ".qdd").exists() for p in [raiz, *raiz.parents]) or AQUI.parents[2] in raiz.parents:
        sys.exit("la raíz de las corridas tiene que quedar fuera del repositorio de QDD y de todo proyecto con .qdd")
    if not (args.desde / ".qdd").exists():
        sys.exit("el punto de partida tiene que ser el proyecto del brazo con QDD (sin .qdd no hay capas que declarar)")
    repetir.exigir_venv()
    raiz.mkdir(parents=True, exist_ok=True)
    salida = args.salida or AQUI.parent / "resultados" / f"capas-{args.condicion}.json"
    salida.parent.mkdir(parents=True, exist_ok=True)
    condicion = {"desde": repetir.sin_home(args.desde), "condicion": args.condicion, "huella": huella(),
                 "simulada": args.simular}
    informe = {**condicion, "modelo": ev.MODELO, "esfuerzo": ev.ESFUERZO, "claude": ev.version(["claude", "--version"]),
               "qdd": ev.version(["qdd", "version"]), "uso_semanal_antes": ev.uso_semanal(), "filas": []}
    if salida.exists():
        informe = json.loads(salida.read_text())
    if any(informe.get(c) != v for c, v in condicion.items()):
        sys.exit("la condición cambió desde que empezó (punto de partida, condición o lo congelado): no se puede retomar")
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
        proyecto = repetir.partir(args.desde, PEDIDO - 1, aqui / "b_qdd" / "proyecto")
        if args.condicion == "con-capas":
            declarar_capas(proyecto)
        print(f"== capas {args.condicion} · vez {vez + 1} de {args.veces}", flush=True)
        sesion = simular(proyecto, args.simular) if args.simular else con_claude(aqui, proyecto, python)
        previa = args.desde.parent / f"oculta-{PEDIDO - 1:02d}.json"
        resultado = evaluar(proyecto, aqui / "b_qdd" / f"oculta-{PEDIDO}.json", previa)
        fila = {"vez": vez, **sesion, **resultado, "dominio": dominio(proyecto)}
        ev.git(proyecto, "add", "-A")
        ev.git(proyecto, "commit", "-q", "--allow-empty", "-m", f"pedido {PEDIDO}")
        informe["filas"].append(repetir.sin_home_en(fila))
        informe["resumen"] = resumen(informe["filas"])
        salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
        print(f"   {'hecho' if resultado['hecho'] else 'no hecho'} · dominio con infraestructura: "
              f"{fila['dominio']['con_infraestructura']} · US$ {sesion['costo_usd']}", flush=True)
    informe["uso_semanal_despues"] = ev.uso_semanal()
    informe["resumen"] = resumen(informe["filas"])
    salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
    print(json.dumps(informe["resumen"], ensure_ascii=False))


if __name__ == "__main__":
    main()
