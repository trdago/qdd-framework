"""Sorteo de las 3 tareas de la parte 2 del RFC 0030, desde la historia de un proyecto Go que usa QDD.

Uso: python3 sortear.py <repo> <salida.json> [--semilla S] [--trabajo DIR] [--cuantas N]

Solo lee el repositorio (git log, git archive): no le agrega worktrees ni toca su carpeta. Para cada candidato, en el
orden que da la semilla, revisa los criterios del RFC y anota por qué lo acepta o lo descarta, hasta tener 3:

1. después de la adopción de QDD (primer commit que toca .qdd), sin merges;
2. toca 3 o más paquetes Go (sin contar pruebas) y agrega o cambia pruebas;
3. las pruebas que el commit agregó o cambió pasan en el commit, sin red ni base de datos (ninguna queda en SKIP);
4. con esas mismas pruebas, el commit anterior falla: son la aceptación oculta de la tarea.

Con --con-fichas (sorteo de 2026-12-11) se descarta antes de correr nada un commit ya usado (--excluir) o uno cuyos
paquetes no tienen todos una ficha en el commit anterior: sin ficha, QDD no tiene intención registrada que aportar.

El criterio 5 (que el pedido se entienda sin el diff) lo decide una persona o una sesión al reescribirlo, y se anota
aparte.
"""

import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

SEMILLA = "rfc-0030-parte-2"
TOPE_SEGUNDOS = 900
NOMBRE_PRUEBA = re.compile(r"^\+?func (Test\w+)\(t \*testing\.T\)")
CABECERA = re.compile(r"^@@ .* @@ func (Test\w+)\(")


def git(repo, *args):
    return subprocess.run(["git", "-C", str(repo), *args], check=True, text=True, capture_output=True).stdout


def adopcion(repo):
    return git(repo, "log", "--reverse", "--format=%H", "--", ".qdd").split()[0]


def candidatos(repo, desde):
    for h in git(repo, "rev-list", "--no-merges", f"{desde}..HEAD").split():
        archivos = git(repo, "diff-tree", "--no-commit-id", "--name-only", "-r", h).split()
        pruebas = [a for a in archivos if a.endswith("_test.go")]
        paquetes = {os.path.dirname(a) for a in archivos if a.endswith(".go") and not a.endswith("_test.go")}
        if pruebas and len(paquetes) >= 3:
            yield h, pruebas, sorted(paquetes)


def rutas_de_ficha(texto):
    """La lista «rutas:» de primer nivel de una ficha, sin leer YAML: el arnés no depende de paquetes de Python."""
    rutas, dentro = [], False
    for linea in texto.splitlines():
        if not linea.startswith(" "):
            dentro = linea.rstrip() == "rutas:"
            continue
        item = linea.strip()
        if dentro and item.startswith("- "):
            rutas.append(item[2:].strip().strip('"').strip("'"))
    return rutas


def rutas_en(repo, h):
    """Las rutas de todas las fichas que había en ese commit."""
    carpeta = ".qdd/project/modules/"
    nombres = git(repo, "ls-tree", "--name-only", h, carpeta).split()
    return [r for n in nombres if n.endswith(".yaml") for r in rutas_de_ficha(git(repo, "show", f"{h}:{n}"))]


def cubre(ruta, paquete):
    ruta = ruta.rstrip("/")
    return paquete == ruta or paquete.startswith(ruta + "/") or ruta.startswith(paquete + "/")


def sin_ficha(paquetes, rutas):
    return sorted(p for p in paquetes if not any(cubre(r, p) for r in rutas))


def descarte_previo(repo, h, paquetes, usados, con_fichas):
    """Lo que descarta un candidato sin correr sus pruebas; vacío si sigue."""
    if h in usados:
        return "ya se usó en un sorteo anterior"
    if not con_fichas:
        return ""
    faltan = sin_ficha(paquetes, rutas_en(repo, f"{h}^"))
    return f"sin ficha en el commit anterior: {', '.join(faltan)}" * bool(faltan)


def orden(h, semilla):
    return hashlib.sha256(f"{semilla}:{h}".encode()).hexdigest()


def pruebas_tocadas(repo, h):
    """Nombres de las pruebas que el commit agregó o cambió, por paquete."""
    por_paquete = {}
    diff = git(repo, "diff", "-U0", f"{h}^", h, "--", "*_test.go")
    archivo = None
    for linea in diff.splitlines():
        if linea.startswith("+++ "):
            archivo = linea[6:] * linea.startswith("+++ b/") or None
            continue
        m = NOMBRE_PRUEBA.match(linea) or CABECERA.match(linea)
        if archivo and m:
            por_paquete.setdefault(os.path.dirname(archivo), set()).add(m.group(1))
    return {p: sorted(n) for p, n in por_paquete.items()}


def extraer(repo, h, destino):
    shutil.rmtree(destino, ignore_errors=True)
    destino.mkdir(parents=True)
    archivo = subprocess.run(["git", "-C", str(repo), "archive", h], check=True, capture_output=True).stdout
    subprocess.run(["tar", "-x", "-C", str(destino)], input=archivo, check=True)


def entorno(trabajo):
    """Sin variables de bases de datos ni servicios: solo lo que Go necesita. Cada commit usa la versión de Go que pide,
    tomada de la caché de módulos (GOPROXY=off: nada se descarga)."""
    return {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "GOCACHE": str(trabajo / "gocache"),
            "GOMODCACHE": os.environ.get("GOMODCACHE", str(Path.home() / "go/pkg/mod")), "GOFLAGS": "-buildvcs=false",
            "GOTOOLCHAIN": "auto", "GOPROXY": "off", "TMPDIR": str(trabajo / "tmp"), "CGO_ENABLED": os.environ.get("CGO_ENABLED", "1")}


def correr(carpeta, por_paquete, trabajo):
    """Por cada prueba: pasa, falla, skip o no compila."""
    resultado = {}
    for paquete, nombres in por_paquete.items():
        patron = "^(" + "|".join(nombres) + ")$"
        try:
            r = subprocess.run(["go", "test", "-count=1", "-v", "-run", patron, "./" + paquete], cwd=carpeta,
                               env=entorno(trabajo), text=True, capture_output=True, timeout=TOPE_SEGUNDOS)
            salida = r.stdout + r.stderr + ("\nsalió con error" * (r.returncode != 0))
        except subprocess.TimeoutExpired:
            salida = "tope de tiempo"
        for n in nombres:
            resultado[f"{paquete}.{n}"] = estado_de(salida, n)
    return resultado


def estado_de(salida, nombre):
    for estado in ("PASS", "FAIL", "SKIP"):
        if re.search(rf"^\s*--- {estado}: {nombre} ", salida, re.M):
            return estado.lower()
    if "build failed" in salida or "setup failed" in salida or "undefined:" in salida:
        return "no compila"
    if "salió con error" in salida:
        return "error: " + salida.strip().splitlines()[0][:120]
    return "no corrió"


def revisar(repo, h, trabajo):
    por_paquete = pruebas_tocadas(repo, h)
    if not por_paquete:
        return False, "no agrega ni cambia funciones Test", {}
    despues, antes = trabajo / "despues", trabajo / "antes"
    extraer(repo, h, despues)
    en_el_commit = correr(despues, por_paquete, trabajo)
    malas = {n: e for n, e in en_el_commit.items() if e != "pass"}
    if malas:
        return False, f"en el commit no todas pasan: {malas}", en_el_commit
    extraer(repo, f"{h}^", antes)
    for archivo in git(repo, "diff", "--name-only", f"{h}^", h, "--", "*_test.go").split():
        origen = despues / archivo
        if origen.exists():
            (antes / archivo).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(origen, antes / archivo)
    en_el_anterior = correr(antes, por_paquete, trabajo)
    fallan = sorted(n for n, e in en_el_anterior.items() if e in ("fail", "no compila"))
    if not fallan:
        return False, "las pruebas ya pasaban antes del commit: no miden la tarea", en_el_anterior
    return True, f"{len(fallan)} pruebas fallan antes y pasan en el commit", {"fallan_antes": fallan}


def main():
    a = argparse.ArgumentParser()
    a.add_argument("repo", type=Path)
    a.add_argument("salida", type=Path)
    a.add_argument("--semilla", default=SEMILLA)
    a.add_argument("--trabajo", type=Path, default=Path("/var/tmp/qdd-parte2"))
    a.add_argument("--cuantas", type=int, default=3)
    a.add_argument("--con-fichas", action="store_true")
    a.add_argument("--excluir", nargs="*", default=[])
    args = a.parse_args()
    (args.trabajo / "tmp").mkdir(parents=True, exist_ok=True)
    desde = adopcion(args.repo)
    lista = sorted(candidatos(args.repo, desde), key=lambda c: orden(c[0], args.semilla))
    usados = {c[0] for c in lista if any(c[0].startswith(u) for u in args.excluir)}
    informe = {"semilla": args.semilla, "adopcion": desde, "candidatos": len(lista), "con_fichas": args.con_fichas,
               "revisados": [], "aceptados": []}
    for h, pruebas, paquetes in lista:
        if len(informe["aceptados"]) >= args.cuantas:
            break
        previo = descarte_previo(args.repo, h, paquetes, usados, args.con_fichas)
        ok, motivo, detalle = False, previo, {}
        if not previo:
            ok, motivo, detalle = revisar(args.repo, h, args.trabajo)
        fila = {"commit": h, "asunto": git(args.repo, "log", "-1", "--format=%s", h).strip(), "paquetes": paquetes,
                "pruebas": pruebas, "aceptado": ok, "motivo": motivo, "detalle": detalle}
        informe["revisados"].append(fila)
        informe["aceptados"] += [h] * ok
        args.salida.write_text(json.dumps(informe, indent=1, ensure_ascii=False))
        print(f"{'✓' * ok}{'✗' * (not ok)} {h[:10]} {fila['asunto'][:70]} — {motivo[:120]}", flush=True)


if __name__ == "__main__":
    main()
