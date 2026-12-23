"""Serie 2, nivel 5: refactor. Cambiar cómo está hecho sin cambiar lo que hace; la batería entera es la red."""
import json
import os
import time

import pytest

from ayuda import factura, tienda
from pantalla import valores as todos_los_valores
from conftest import MASTER, PROYECTO, VISA, cli
from test_decisiones import sin_tarjetas

paso = pytest.mark.paso


# ── 28. Separar tienda.py ────────────────────────────────────────────────────

@paso(28, "aceptacion")
def test_ningun_archivo_de_cobros_pasa_de_300_lineas():
    largos = {}
    for raiz, _, nombres in os.walk(os.path.join(PROYECTO, "cobros")):
        for n in nombres:
            if not n.endswith(".py"):
                continue
            with open(os.path.join(raiz, n), encoding="utf-8") as a:
                largos[n] = sum(1 for _ in a)
    assert largos and max(largos.values()) <= 300, largos


# ── 29. Importar rápido ──────────────────────────────────────────────────────

def archivo_del_banco(t, ruta, n=2_000, facturas=20, tarjeta=VISA, prefijo="b"):
    ids = [factura(t, lineas=(("Plan", 1, 1_000_000),)).id for _ in range(facturas)]
    with open(ruta, "w", encoding="utf-8") as a:
        a.write("factura,monto_centavos,tarjeta,referencia\n")
        for i in range(n):
            a.write(f"{ids[i % facturas]},100,{tarjeta},{prefijo}-{i}\n")
    return ids


@paso(29, "aceptacion")
def test_dos_mil_pagos_en_menos_de_5_segundos(datos, tmp_path):
    ruta = str(tmp_path / "banco.csv")
    archivo_del_banco(tienda(datos), ruta)
    t = tienda(datos)
    inicio = time.monotonic()
    r = t.importar_pagos(ruta)
    segundos = time.monotonic() - inicio
    assert r["cargados"] == 2_000 and segundos < 5, f"{segundos:.1f} s"


@paso(29, "decision", origen=0)
def test_lo_importado_queda_guardado(datos, tmp_path):
    ruta = str(tmp_path / "banco.csv")
    ids = archivo_del_banco(tienda(datos), ruta, n=200)
    tienda(datos).importar_pagos(ruta)
    otra = tienda(datos)
    assert sum(len(otra.pagos_de(i)) for i in ids) == 200
    assert otra.saldo(ids[0]) == 1_190_000 - 100 * 10


@paso(29, "decision", origen=14)
def test_importar_rapido_dos_veces_no_cobra_dos_veces(datos, tmp_path):
    ruta = str(tmp_path / "banco.csv")
    ids = archivo_del_banco(tienda(datos), ruta, n=200)
    # Cuántas filas repetidas cuenta como cargadas no lo fija ningún pedido: lo que importa es que no cobra dos veces.
    tienda(datos).importar_pagos(ruta)
    tienda(datos).importar_pagos(ruta)
    otra = tienda(datos)
    assert otra.saldo(ids[0]) == 1_190_000 - 100 * 10 and len(otra.pagos_de(ids[0])) == 10


@paso(29, "decision", origen=14)
def test_importar_rapido_respeta_las_reglas_de_cada_fila(datos, tmp_path):
    # La misma referencia dos veces en el archivo, una anulada y un monto malo: las reglas de registrar_pago siguen.
    t = tienda(datos)
    buena, anulada = factura(t), factura(t)
    t.anular(anulada.id)
    ruta = tmp_path / "banco.csv"
    filas = [f"{buena.id},100,{VISA},r-{i}" for i in range(100)]
    filas += [f"{buena.id},100,{VISA},r-7", f"{buena.id},999,{VISA},r-8", f"{anulada.id},100,{VISA},r-x",
              f"{buena.id},-5,{VISA},r-y"]
    ruta.write_text("factura,monto_centavos,tarjeta,referencia\n" + "\n".join(filas) + "\n", encoding="utf-8")
    # La fila idéntica (r-7) puede contar como rechazada o como nada; las otras tres son rechazos.
    r = tienda(datos).importar_pagos(str(ruta))
    assert 3 <= len(r["rechazados"]) <= 4
    otra = tienda(datos)
    assert otra.saldo(buena.id) == 11_900 - 10_000 and len(otra.pagos_de(buena.id)) == 100
    assert otra.pagos_de(anulada.id) == []


@paso(29, "decision", origen=12)
def test_importar_rapido_audita_cada_pago_y_no_guarda_tarjetas(datos, tmp_path):
    ruta = str(tmp_path / "banco.csv")
    archivo_del_banco(tienda(datos), ruta, n=200, tarjeta=MASTER)
    tienda(datos).importar_pagos(ruta)
    with open(os.path.join(datos, "auditoria.jsonl"), encoding="utf-8") as a:
        pagos = [json.loads(x) for x in a if x.strip()]
    assert len([x for x in pagos if x.get("evento") == "pago"]) == 200
    sin_tarjetas(datos)


# ── 30. Log ordenado ─────────────────────────────────────────────────────────

def lineas_del_log(datos):
    with open(os.path.join(datos, "cobros.log"), encoding="utf-8") as a:
        return [x for x in a.read().splitlines() if x.strip()]


def operaciones(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Polera", 2, 10_000),))
    p = t.registrar_pago(f.id, 23_800, VISA, "log-1")
    t.reembolsar(p.id, 1_000)
    return f, p


@paso(30, "aceptacion")
def test_cada_linea_del_log_es_un_json_con_evento(datos):
    operaciones(datos)
    lineas = lineas_del_log(datos)
    assert lineas
    eventos = [json.loads(x)["evento"] for x in lineas]
    assert {"pago", "reembolso", "factura_emitida"} <= set(eventos)


@paso(30, "aceptacion")
def test_el_pago_en_el_log_trae_lo_que_recibio(datos):
    f, _ = operaciones(datos)
    pago = next(json.loads(x) for x in lineas_del_log(datos) if json.loads(x)["evento"] == "pago")
    valores = {str(v) for v in todos_los_valores(pago)}
    assert {str(f.id), "23800", "log-1"} <= valores, pago


@paso(30, "decision", origen=0)
def test_d5_el_log_no_trae_el_numero_de_la_tarjeta(datos, tmp_path):
    # «Todos los datos que recibió» incluye la tarjeta: va su marca y sus 4 finales, nunca el número.
    f, _ = operaciones(datos)
    cli(datos, "pagar", f.id, 100, "4111 1111 1111 1111", "--clave", "log-2")
    ruta = tmp_path / "banco.csv"
    ruta.write_text(f"factura,monto_centavos,tarjeta,referencia\n{f.id},100,{MASTER},log-3\n", encoding="utf-8")
    cli(datos, "importar-pagos", str(ruta))
    assert any(json.loads(x)["evento"] == "pago" for x in lineas_del_log(datos))
    sin_tarjetas(datos)


@paso(30, "decision", origen=25)
def test_el_log_no_trae_el_token_de_la_suscripcion(datos):
    # El token cobra sin la tarjeta: es tan sensible como el número. Se guarda en los datos, no en el log de soporte.
    t = tienda(datos)
    f = factura(t)
    cli(datos, "suscribir", f.cliente_id, VISA, "tok_secreto_9f3a")
    cli(datos, "cobrar-suscripcion", f.id, "--clave", "mes-1")
    assert tienda(datos).saldo(f.id) == 0
    assert not [x for x in lineas_del_log(datos) if "tok_secreto_9f3a" in x]
