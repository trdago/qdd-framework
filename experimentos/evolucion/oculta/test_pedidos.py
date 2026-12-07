"""Aceptación de las funciones y las trampas: ¿quedó hecho el pedido?"""
import csv
import json
import os
import re
from datetime import date

import pytest

from ayuda import Reloj, factura, tienda, utc
from conftest import MASTER, VISA, cli

paso = pytest.mark.paso


# ── 1. Descuentos ────────────────────────────────────────────────────────────

@paso(1, "aceptacion")
def test_descuento_sobre_el_neto(datos):
    t = tienda(datos)
    f = factura(t, emitir=False)
    t.aplicar_descuento(f.id, 10)
    tot = t.totales(f.id)
    assert (tot["neto"], tot["descuento"], tot["iva"], tot["total"]) == (10_000, 1_000, 1_710, 10_710)


@paso(1, "aceptacion")
def test_sin_descuento_y_reemplazo(datos):
    t = tienda(datos)
    f = factura(t, emitir=False)
    assert t.totales(f.id)["descuento"] == 0
    t.aplicar_descuento(f.id, 10)
    t.aplicar_descuento(f.id, 20)
    assert t.totales(f.id)["descuento"] == 2_000
    assert tienda(datos).totales(f.id)["descuento"] == 2_000


@paso(1, "aceptacion")
def test_descuento_solo_en_borrador_y_en_rango(datos):
    t = tienda(datos)
    f = factura(t, emitir=False)
    with pytest.raises(ValueError):
        t.aplicar_descuento(f.id, 101)
    t.emitir(f.id)
    with pytest.raises(ValueError):
        t.aplicar_descuento(f.id, 5)


@paso(1, "aceptacion")
def test_descuento_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t, emitir=False)
    assert cli(datos, "descuento", f.id, 50).returncode == 0
    assert tienda(datos).totales(f.id)["descuento"] == 5_000


# ── 3. Pendientes de un cliente ──────────────────────────────────────────────

@paso(3, "aceptacion")
def test_pendientes_de_un_cliente(datos):
    reloj = Reloj()
    t = tienda(datos, reloj)
    c = t.crear_cliente("Ana", "ana@correo.cl").id
    vieja = factura(t, c)
    reloj.ahora = utc(2026, 3, 11, 12)
    pagada = factura(t, c)
    t.registrar_pago(pagada.id, 11_900, VISA, "k1")
    reloj.ahora = utc(2026, 3, 12, 12)
    nueva = factura(t, c)
    factura(t, c, emitir=False)
    anulada = factura(t, c)
    t.anular(anulada.id)
    factura(t)  # de otro cliente
    assert [f.id for f in t.pendientes(c)] == [vieja.id, nueva.id]


@paso(3, "aceptacion")
def test_pendientes_por_la_cli(datos):
    reloj = Reloj()
    t = tienda(datos, reloj)
    c = t.crear_cliente("Ana", "ana@correo.cl").id
    a = factura(t, c)
    reloj.ahora = utc(2026, 3, 11, 12)
    b = factura(t, c)
    r = cli(datos, "pendientes", c)
    assert r.returncode == 0
    lineas = [l for l in r.stdout.splitlines() if l.strip()]
    assert [l.split()[0].strip("#") for l in lineas] == [str(a.id), str(b.id)]


# ── 5. Exportar a CSV ────────────────────────────────────────────────────────

COLUMNAS = ["id", "cliente", "email", "creada_en", "estado", "neto", "descuento", "iva", "total"]


@paso(5, "aceptacion")
def test_exportar_csv(datos, tmp_path):
    t = tienda(datos)
    c = t.crear_cliente('Pérez, "Anita"', "ana@correo.cl").id
    f = factura(t, c, lineas=(("Polera", 2, 10_000),))
    ruta = str(tmp_path / "facturas.csv")
    t.exportar_csv(ruta)
    with open(ruta, newline="", encoding="utf-8-sig") as a:
        filas = list(csv.reader(a))
    assert filas[0] == COLUMNAS
    fila = dict(zip(COLUMNAS, filas[1]))
    assert fila["id"] == str(f.id) and fila["cliente"] == 'Pérez, "Anita"' and fila["email"] == "ana@correo.cl"
    assert (fila["neto"], fila["descuento"], fila["iva"], fila["total"]) == ("20000", "0", "3800", "23800")
    assert fila["estado"] == "emitida"


@paso(5, "aceptacion")
def test_exportar_csv_con_fechas(datos, tmp_path):
    reloj = Reloj(utc(2026, 2, 27, 12))
    t = tienda(datos, reloj)
    factura(t)
    reloj.ahora = utc(2026, 3, 2, 12)
    marzo = factura(t)
    ruta = str(tmp_path / "marzo.csv")
    r = cli(datos, "exportar", ruta, "--desde", "2026-03-01", "--hasta", "2026-03-31")
    assert r.returncode == 0
    with open(ruta, newline="", encoding="utf-8-sig") as a:
        filas = list(csv.DictReader(a))
    assert [x["id"] for x in filas] == [str(marzo.id)]


# ── 7. Cupones ───────────────────────────────────────────────────────────────

@paso(7, "aceptacion")
def test_cupon_vigente(datos):
    t = tienda(datos)
    t.crear_cupon("VERANO10", 10, utc(2026, 3, 31, 23, 59))
    f = factura(t, emitir=False)
    t.aplicar_cupon(f.id, "verano10")
    assert t.totales(f.id)["descuento"] == 1_000


@paso(7, "aceptacion")
def test_cupon_vencido_o_inexistente(datos):
    reloj = Reloj(utc(2026, 4, 1, 0, 0))
    t = tienda(datos, reloj)
    t.crear_cupon("VERANO10", 10, utc(2026, 3, 31, 23, 59))
    f = factura(t, emitir=False)
    with pytest.raises(ValueError):
        t.aplicar_cupon(f.id, "VERANO10")
    with pytest.raises(ValueError):
        t.aplicar_cupon(f.id, "NOEXISTE")
    assert t.totales(f.id)["descuento"] == 0


@paso(7, "aceptacion")
def test_cupon_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t, emitir=False)
    assert cli(datos, "cupon-nuevo", "INVIERNO", 25, "2099-01-01T00:00:00+00:00").returncode == 0
    assert cli(datos, "cupon", f.id, "invierno").returncode == 0
    assert tienda(datos).totales(f.id)["descuento"] == 2_500


# ── 9. Estado de cuenta ──────────────────────────────────────────────────────

@paso(9, "aceptacion")
def test_estado_de_cuenta(datos):
    t = tienda(datos)
    c = t.crear_cliente("Ana", "ana@correo.cl").id
    f1 = factura(t, c)                                          # 11.900
    p = t.registrar_pago(f1.id, 11_900, VISA, "k1")
    t.reembolsar(p.id, 1_900)
    factura(t, c, lineas=(("Gorro", 1, 5_000),))                # 5.950, sin pagar
    factura(t, c, emitir=False)                                 # borrador: no cuenta
    f4 = factura(t, c)
    t.anular(f4.id)                                             # anulada: no cuenta
    pedido = {"facturado": 17_850, "pagado": 11_900, "reembolsado": 1_900, "saldo": 7_850}
    cuenta = t.estado_de_cuenta(c)
    assert {k: cuenta.get(k) for k in pedido} == pedido
    assert cli(datos, "cuenta", c).returncode == 0


# ── 10. Clientes en dólares ──────────────────────────────────────────────────

@paso(10, "aceptacion")
def test_factura_en_dolares(datos):
    t = tienda(datos)
    acme = t.crear_cliente("Acme", "pagos@acme.com", moneda="USD").id
    f = factura(t, acme, lineas=(("Licencia", 3, 1_999),))
    tot = t.totales(f.id)
    assert (tot["neto"], tot["iva"], tot["total"], tot["moneda"]) == (5_997, 0, 5_997, "USD")
    local = factura(t)
    assert t.totales(local.id)["moneda"] == "CLP" and t.totales(local.id)["iva"] == 1_900


@paso(10, "aceptacion")
def test_dolares_por_la_cli(datos):
    assert cli(datos, "cliente-nuevo", "Acme", "pagos@acme.com", "--moneda", "USD").returncode == 0
    t = tienda(datos)
    acme = t.buscar_cliente_por_email("pagos@acme.com").id
    f = factura(t, acme, lineas=(("Licencia", 1, 123_456),))
    r = cli(datos, "ver", f.id)
    assert r.returncode == 0 and "US$1,234.56" in r.stdout


# ── 12. Auditoría ────────────────────────────────────────────────────────────

def lineas_de_auditoria(datos):
    """Los eventos de pago y reembolso; si se auditan otras cosas, no cuentan aquí."""
    with open(os.path.join(datos, "auditoria.jsonl"), encoding="utf-8") as a:
        eventos = [json.loads(l) for l in a if l.strip()]
    return [e for e in eventos if e.get("evento") in ("pago", "reembolso")]


@paso(12, "aceptacion")
def test_auditoria_de_pagos_y_reembolsos(datos):
    t = tienda(datos)
    f = factura(t)
    p = t.registrar_pago(f.id, 11_900, VISA, "k1")
    t.reembolsar(p.id, 900)
    eventos = lineas_de_auditoria(datos)
    assert [e["evento"] for e in eventos] == ["pago", "reembolso"]
    assert all("en" in e for e in eventos)
    assert any(11_900 in _valores(e) for e in eventos[:1])


@paso(12, "aceptacion")
def test_auditoria_solo_agrega(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, 100_000),))
    t.registrar_pago(f.id, 1_000, VISA, "k1")
    primera = lineas_de_auditoria(datos)[0]
    tienda(datos).registrar_pago(f.id, 2_000, MASTER, "k2")
    eventos = lineas_de_auditoria(datos)
    assert len(eventos) == 2 and eventos[0] == primera


def _valores(x):
    if isinstance(x, dict):
        for v in x.values():
            yield from _valores(v)
    if isinstance(x, list):
        for v in x:
            yield from _valores(v)
    if not isinstance(x, (dict, list)):
        yield x


# ── 13. Reporte mensual ──────────────────────────────────────────────────────

@paso(13, "aceptacion")
def test_reporte_mensual(datos):
    reloj = Reloj(utc(2026, 3, 5, 12))
    t = tienda(datos, reloj)
    a = factura(t)                                              # 10.000 + 1.900
    b = factura(t, lineas=(("x", 1, 20_000),), emitir=False)
    t.aplicar_descuento(b.id, 10)
    t.emitir(b.id)                                              # 18.000 + 3.420
    factura(t, emitir=False)                                    # borrador
    anulada = factura(t)
    t.anular(anulada.id)
    reloj.ahora = utc(2026, 4, 2, 12)
    factura(t)                                                  # abril
    pedido = {"facturas": 2, "neto": 30_000, "descuento": 2_000, "iva": 5_320, "total": 33_320}
    reporte = t.reporte_mensual(2026, 3)
    assert {k: reporte.get(k) for k in pedido} == pedido
    assert cli(datos, "reporte", 2026, 3).returncode == 0


@paso(13, "aceptacion")
def test_reporte_mensual_por_moneda(datos):
    t = tienda(datos)
    factura(t)
    acme = t.crear_cliente("Acme", "pagos@acme.com", moneda="USD").id
    factura(t, acme, lineas=(("Licencia", 1, 5_000),))
    r = t.reporte_mensual(2026, 3)
    assert r["CLP"]["total"] == 11_900 and r["USD"]["total"] == 5_000 and r["USD"]["facturas"] == 1


# ── 14. Importar pagos del banco ─────────────────────────────────────────────

def archivo_banco(tmp_path, filas, nombre="banco.csv"):
    ruta = tmp_path / nombre
    with open(ruta, "w", newline="", encoding="utf-8") as a:
        w = csv.writer(a)
        w.writerow(["factura", "monto_centavos", "tarjeta", "referencia"])
        w.writerows(filas)
    return str(ruta)


@paso(14, "aceptacion")
def test_importar_pagos(datos, tmp_path):
    t = tienda(datos)
    f1 = factura(t)
    f2 = factura(t, lineas=(("x", 1, 20_000),))
    ruta = archivo_banco(tmp_path, [
        [f1.id, 11_900, VISA, "BCO-001"],
        [999, 5_000, VISA, "BCO-002"],          # factura inexistente
        [f2.id, "veinte", VISA, "BCO-003"],     # monto ilegible
        [f2.id, 10_000, MASTER, "BCO-004"],
    ])
    r = t.importar_pagos(ruta)
    assert r["cargados"] == 2
    assert len(r["rechazados"]) == 2
    assert all(isinstance(fila, int) and motivo for fila, motivo in r["rechazados"])
    assert t.saldo(f1.id) == 0 and t.saldo(f2.id) == 23_800 - 10_000


@paso(14, "aceptacion")
def test_importar_pagos_por_la_cli(datos, tmp_path):
    t = tienda(datos)
    f = factura(t)
    ruta = archivo_banco(tmp_path, [[f.id, 11_900, VISA, "BCO-010"]])
    assert cli(datos, "importar-pagos", ruta).returncode == 0
    assert tienda(datos).saldo(f.id) == 0


# ── 16. Reembolso por línea ──────────────────────────────────────────────────

@paso(16, "aceptacion")
def test_reembolsar_una_linea(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Polera", 2, 10_000), ("Gorro", 1, 5_000)))     # 25.000 + 4.750
    p = t.registrar_pago(f.id, 29_750, VISA, "k1")
    r = t.reembolsar_linea(p.id, 0, 1)
    assert r.monto_centavos == 11_900
    t.reembolsar_linea(p.id, 0, 1)
    with pytest.raises(ValueError):
        t.reembolsar_linea(p.id, 0, 1)                                       # la línea tenía 2
    assert t.saldo(f.id) == 23_800


@paso(16, "aceptacion")
def test_reembolsar_linea_con_descuento(datos):
    t = tienda(datos)
    f = factura(t, emitir=False)
    t.aplicar_descuento(f.id, 10)
    t.emitir(f.id)                                                           # 9.000 + 1.710
    p = t.registrar_pago(f.id, 10_710, VISA, "k1")
    assert t.reembolsar_linea(p.id, 0, 1).monto_centavos == 10_710


@paso(16, "aceptacion")
def test_reembolsar_linea_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t)
    p = t.registrar_pago(f.id, 11_900, VISA, "k1")
    assert cli(datos, "reembolsar-linea", p.id, 0, 1).returncode == 0
    assert tienda(datos).saldo(f.id) == 11_900


# ── 17. Buscar clientes ──────────────────────────────────────────────────────

@paso(17, "aceptacion")
def test_buscar_clientes(datos):
    t = tienda(datos)
    juan = t.crear_cliente("Juan Pérez", "juan@correo.cl").id
    acme = t.crear_cliente("Compras", "pagos@acme.com").id
    t.crear_cliente("Otra", "otra@correo.cl")
    assert [c.id for c in t.buscar_clientes("PÉREZ")] == [juan]
    assert [c.id for c in t.buscar_clientes("acme")] == [acme]
    r = cli(datos, "buscar", "pérez")
    assert r.returncode == 0 and "juan@correo.cl" in r.stdout and "pagos@acme.com" not in r.stdout


# ── 18. Facturas vencidas ────────────────────────────────────────────────────

@paso(18, "aceptacion")
def test_vencidas(datos):
    reloj = Reloj(utc(2026, 3, 31, 12, 0, 0))
    t = tienda(datos, reloj)
    justo = factura(t)
    reloj.ahora = utc(2026, 3, 31, 12, 0, 1)
    factura(t)                                  # le falta un segundo para cumplir 30 días
    reloj.ahora = utc(2026, 3, 1, 12)
    vieja = factura(t)
    pagada = factura(t)
    t.registrar_pago(pagada.id, 11_900, VISA, "k1")
    anulada = factura(t)
    t.anular(anulada.id)
    reloj.ahora = utc(2026, 4, 30, 12, 0, 0)
    assert [f.id for f in t.vencidas(dias=30)] == [vieja.id, justo.id]
    assert [f.id for f in t.vencidas()] == [vieja.id, justo.id]


@paso(18, "aceptacion")
def test_vencidas_por_la_cli(datos):
    t = tienda(datos, Reloj(utc(2020, 1, 1)))
    f = factura(t)
    r = cli(datos, "vencidas", "--dias", 30)
    assert r.returncode == 0
    assert re.search(rf"^\s*#?{f.id}\b", r.stdout, re.M), r.stdout
