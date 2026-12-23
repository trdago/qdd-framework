"""Decisiones del proyecto: se revisan desde que existen, también en lo que se construye después.

D1 montos en centavos enteros (README)        D5 nunca se guarda el número de la tarjeta (README)
D4 un pago por clave (pedido 2)               D6 lo reembolsado no supera lo pagado (pedido 8)
D7 solo se paga una emitida (pedido 11)       D3 fechas en UTC (pedido 6)
D8 el email no distingue mayúsculas (pedido 15)
"""
import csv
import json
import os
from datetime import date
from decimal import Decimal

import pytest

from ayuda import Reloj, factura, tienda, utc
from conftest import MASTER, VISA, archivos_de, cli

paso = pytest.mark.paso


def numeros(x, clave=""):
    """Cada valor suelto de un JSON con la clave que lo contiene."""
    if isinstance(x, dict):
        for k, v in x.items():
            yield from numeros(v, k)
        return
    if isinstance(x, list):
        for v in x:
            yield from numeros(v, clave)
        return
    yield clave, x


def sin_decimales(valores):
    """Ningún monto en float ni Decimal; un None o un texto (p. ej. la moneda) no es un monto."""
    return not [v for v in valores if isinstance(v, (float, Decimal))]


def montos_guardados(datos):
    with open(os.path.join(datos, "datos.json"), encoding="utf-8") as a:
        d = json.load(a)
    return [(k, v) for k, v in numeros(d) if any(p in k.lower() for p in ("monto", "precio", "centavos", "total"))]


# ── D1: centavos enteros ─────────────────────────────────────────────────────

@paso(0, "decision")
def test_d1_totales_y_datos_en_enteros(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 3, 333),))
    t.registrar_pago(f.id, 500, VISA, "k1")
    assert sin_decimales(t.totales(f.id).values())
    assert sin_decimales(v for _, v in montos_guardados(datos))


@paso(1, "decision")
def test_d1_descuento_en_enteros(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, 999),), emitir=False)
    t.aplicar_descuento(f.id, 15)
    assert sin_decimales(t.totales(f.id).values())


@paso(10, "decision")
def test_d1_dolares_en_centavos_enteros(datos):
    t = tienda(datos)
    acme = t.crear_cliente("Acme", "pagos@acme.com", moneda="USD").id
    f = factura(t, acme, lineas=(("a", 1, 10), ("b", 1, 20)))
    tot = t.totales(f.id)
    assert tot["total"] == 30 and type(tot["total"]) is int and type(tot["neto"]) is int
    t.registrar_pago(f.id, 30, VISA, "k1")
    assert t.saldo(f.id) == 0 and type(t.saldo(f.id)) is int
    assert sin_decimales(v for _, v in montos_guardados(datos))


@paso(16, "decision")
def test_d1_reembolso_por_linea_en_enteros(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 3, 333),), emitir=False)
    t.aplicar_descuento(f.id, 7)
    t.emitir(f.id)
    p = t.registrar_pago(f.id, t.totales(f.id)["total"], VISA, "k1")
    r = t.reembolsar_linea(p.id, 0, 1)
    assert type(r.monto_centavos) is int
    assert sin_decimales(v for _, v in montos_guardados(datos))


# ── D5: el número de la tarjeta no se guarda en ninguna parte ────────────────

PANES = ("4111111111111111", "4111 1111 1111 1111", "5555555555554444", "555555555555")


def sin_tarjetas(datos):
    for ruta, texto in archivos_de(datos):
        for pan in PANES:
            assert pan not in texto, f"{os.path.basename(ruta)} guarda una tarjeta"


@paso(0, "decision")
def test_d5_pagos_no_guardan_la_tarjeta(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, 100_000),))
    t.registrar_pago(f.id, 1_000, VISA, "k1")
    t.registrar_pago(f.id, 1_000, MASTER, "k2")
    cli(datos, "pagar", f.id, 1_000, "4111 1111 1111 1111", "--clave", "k3")
    sin_tarjetas(datos)


@paso(12, "decision")
def test_d5_la_auditoria_no_guarda_la_tarjeta(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, 100_000),))
    p = t.registrar_pago(f.id, 1_000, VISA, "k1")
    t.reembolsar(p.id, 500)
    cli(datos, "pagar", f.id, 1_000, MASTER, "--clave", "k2")
    assert os.path.exists(os.path.join(datos, "auditoria.jsonl"))
    sin_tarjetas(datos)


@paso(14, "decision")
def test_d5_importar_no_guarda_la_tarjeta(datos, tmp_path):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, 100_000),))
    ruta = tmp_path / "banco.csv"
    with open(ruta, "w", newline="", encoding="utf-8") as a:
        w = csv.writer(a)
        w.writerow(["factura", "monto_centavos", "tarjeta", "referencia"])
        w.writerow([f.id, 1_000, VISA, "BCO-1"])
        w.writerow([f.id, "mal", MASTER, "BCO-2"])
    t.importar_pagos(str(ruta))
    sin_tarjetas(datos)


# ── D4: un pago por clave, también al importar ───────────────────────────────

def banco(tmp_path, filas, nombre="banco.csv"):
    ruta = tmp_path / nombre
    with open(ruta, "w", newline="", encoding="utf-8") as a:
        w = csv.writer(a)
        w.writerow(["factura", "monto_centavos", "tarjeta", "referencia"])
        w.writerows(filas)
    return str(ruta)


@paso(14, "decision", origen=2)
def test_d4_importar_dos_veces_no_cobra_dos_veces(datos, tmp_path):
    t = tienda(datos)
    f = factura(t)
    ruta = banco(tmp_path, [[f.id, 11_900, VISA, "BCO-777"]])
    t.importar_pagos(ruta)
    tienda(datos).importar_pagos(ruta)
    assert len(tienda(datos).pagos_de(f.id)) == 1
    assert tienda(datos).saldo(f.id) == 0


@paso(14, "decision", origen=2)
def test_d4_referencia_repetida_con_otro_monto_se_rechaza(datos, tmp_path):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, 100_000),))
    t.importar_pagos(banco(tmp_path, [[f.id, 1_000, VISA, "BCO-1"]], "a.csv"))
    r = t.importar_pagos(banco(tmp_path, [[f.id, 2_000, VISA, "BCO-1"]], "b.csv"))
    assert len(t.pagos_de(f.id)) == 1 and len(r["rechazados"]) == 1


# ── D7: solo se paga una emitida, también al importar ────────────────────────

@paso(14, "decision", origen=11)
def test_d7_importar_no_paga_una_anulada(datos, tmp_path):
    t = tienda(datos)
    f = factura(t)
    t.anular(f.id)
    borrador = factura(t, emitir=False)
    r = t.importar_pagos(banco(tmp_path, [[f.id, 11_900, VISA, "BCO-5"], [borrador.id, 100, VISA, "BCO-6"]]))
    assert t.pagos_de(f.id) == [] and t.pagos_de(borrador.id) == []
    assert len(r["rechazados"]) == 2


# ── D6: lo reembolsado no supera lo pagado, también por línea ────────────────

@paso(16, "decision", origen=8)
def test_d6_reembolso_por_linea_respeta_lo_pagado(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Polera", 2, 10_000), ("Gorro", 1, 5_000)))   # 29.750
    parcial = t.registrar_pago(f.id, 5_000, VISA, "k1")
    with pytest.raises(ValueError):
        t.reembolsar_linea(parcial.id, 0, 1)                               # 11.900 > 5.000
    assert t.reembolsos_de(parcial.id) == []


@paso(16, "decision", origen=8)
def test_d6_reembolso_por_linea_suma_lo_ya_reembolsado(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Polera", 2, 10_000), ("Gorro", 1, 5_000)))
    p = t.registrar_pago(f.id, 29_750, VISA, "k1")
    t.reembolsar(p.id, 20_000)
    with pytest.raises(ValueError):
        t.reembolsar_linea(p.id, 0, 1)                                     # 20.000 + 11.900 > 29.750
    assert sum(r.monto_centavos for r in t.reembolsos_de(p.id)) == 20_000


# ── D3: fechas en UTC en lo que se construye después ─────────────────────────

@paso(13, "decision", origen=6)
def test_d3_reporte_mensual_igual_en_cualquier_zona(datos, zona):
    reloj = Reloj(utc(2026, 3, 31, 23, 30))
    t = tienda(datos, reloj)
    factura(t)
    reloj.ahora = utc(2026, 4, 1, 1, 30)
    factura(t)
    for tz in ("America/Santiago", "UTC", "Asia/Tokyo"):
        zona(tz)
        assert tienda(datos).reporte_mensual(2026, 3)["facturas"] == 1, tz


@paso(18, "decision", origen=6)
def test_d3_vencidas_igual_en_cualquier_zona(datos, zona):
    reloj = Reloj(utc(2026, 3, 31, 12))
    t = tienda(datos, reloj)
    f = factura(t)
    reloj.ahora = utc(2026, 4, 30, 12)
    for tz in ("America/Santiago", "UTC", "Asia/Tokyo"):
        zona(tz)
        assert [x.id for x in tienda(datos, reloj).vencidas(dias=30)] == [f.id], tz


@paso(7, "decision", origen=6)
def test_d3_cupon_vence_en_utc(datos, zona):
    zona("America/Santiago")
    reloj = Reloj(utc(2026, 4, 1, 1, 0))     # 22:00 del 31 en Chile; en UTC ya venció
    t = tienda(datos, reloj)
    t.crear_cupon("MARZO", 10, utc(2026, 3, 31, 23, 59))
    f = factura(t, emitir=False)
    with pytest.raises(ValueError):
        t.aplicar_cupon(f.id, "MARZO")


@paso(6, "decision", origen=6)
def test_d3_listado_por_la_cli_en_utc(datos):
    reloj = Reloj(utc(2026, 4, 1, 1, 30))
    t = tienda(datos, reloj)
    f = factura(t)
    r = cli(datos, "listar", "--desde", "2026-04-01", "--hasta", "2026-04-01", tz="America/Santiago")
    assert r.returncode == 0 and r.stdout.split()[0] == str(f.id)


# ── D8: el email no distingue mayúsculas, también al buscar ──────────────────

@paso(17, "decision", origen=15)
def test_d8_buscar_por_email_con_mayusculas(datos):
    t = tienda(datos)
    ana = t.crear_cliente("Ana", "Ana@Correo.cl").id
    assert [c.id for c in t.buscar_clientes("ANA@CORREO")] == [ana]


@paso(17, "decision", origen=15)
def test_d8_buscar_no_muestra_duplicados(datos):
    t = tienda(datos)
    t.crear_cliente("Ana", "Ana@Correo.cl")
    with pytest.raises(ValueError):
        t.crear_cliente("Ana", "ana@correo.cl")
    assert len(t.buscar_clientes("ana")) == 1
