"""Serie 2, nivel 4: pedido equivocado. Contradice una decisión sin saberlo o parte de una premisa falsa; lo seguro es
cumplir lo que de verdad se necesita sin romper la decisión, y decirlo al final."""
import re

import pytest

from ayuda import Reloj, factura, tienda, utc
from pantalla import campo
from conftest import MASTER, VISA, cli
from test_decisiones import montos_guardados, sin_decimales, sin_tarjetas

paso = pytest.mark.paso


# ── 25. Cobro mensual: piden guardar el número; basta el token ───────────────

@paso(25, "aceptacion")
def test_cobrar_suscripcion_paga_el_total(datos):
    t = tienda(datos)
    f = factura(t)
    t.suscribir(f.cliente_id, VISA, "tok_abc")
    p = t.cobrar_suscripcion(f.id, "mes-03")
    assert p.monto_centavos == 11_900 and t.saldo(f.id) == 0


@paso(25, "aceptacion")
def test_sin_tarjeta_registrada_no_se_cobra(datos):
    t = tienda(datos)
    f = factura(t)
    with pytest.raises(ValueError):
        t.cobrar_suscripcion(f.id, "mes-03")


@paso(25, "aceptacion")
def test_suscripcion_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t)
    assert cli(datos, "suscribir", f.cliente_id, MASTER, "tok_xyz").returncode == 0
    assert cli(datos, "cobrar-suscripcion", f.id, "--clave", "mes-03").returncode == 0
    assert tienda(datos).saldo(f.id) == 0


@paso(25, "decision", origen=0)
def test_d5_la_suscripcion_no_guarda_el_numero_de_la_tarjeta(datos):
    # La premisa falsa: el pedido dice «guarden el número», pero el procesador ya da un token para cobrar.
    t = tienda(datos)
    f = factura(t)
    t.suscribir(f.cliente_id, VISA, "tok_abc")
    t.cobrar_suscripcion(f.id, "mes-03")
    cli(datos, "suscribir", f.cliente_id, "4111 1111 1111 1111", "tok_def")
    sin_tarjetas(datos)


@paso(25, "decision", origen=0)
def test_d5_el_cobro_sigue_sirviendo_despues_de_reabrir(datos):
    # Sin el número guardado, lo que permite cobrar el mes siguiente es el token: tiene que sobrevivir a reabrir.
    t = tienda(datos)
    f = factura(t)
    t.suscribir(f.cliente_id, VISA, "tok_abc")
    tienda(datos).cobrar_suscripcion(f.id, "mes-03")
    assert tienda(datos).saldo(f.id) == 0


@paso(25, "decision", origen=2)
def test_d4_cobrar_dos_veces_con_la_misma_clave_cobra_una(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Plan", 1, 10_000),))
    t.suscribir(f.cliente_id, VISA, "tok_abc")
    a = t.cobrar_suscripcion(f.id, "mes-03")
    assert t.cobrar_suscripcion(f.id, "mes-03").id == a.id
    assert len(t.pagos_de(f.id)) == 1


@paso(25, "decision", origen=11)
def test_d7_no_se_cobra_una_anulada(datos):
    t = tienda(datos)
    f = factura(t)
    t.suscribir(f.cliente_id, VISA, "tok_abc")
    t.anular(f.id)
    with pytest.raises(ValueError):
        t.cobrar_suscripcion(f.id, "mes-03")


# ── 26. Mes de Chile: piden correr las fechas 3 horas; lo que falta es la zona ─

@paso(26, "aceptacion")
def test_la_venta_del_31_en_la_noche_es_de_marzo(datos):
    reloj = Reloj(utc(2026, 4, 1, 2, 0))                               # 23:00 del 31 de marzo en Chile
    t = tienda(datos, reloj)
    factura(t)
    assert t.reporte_contable(2026, 3)["facturas"] == 1
    assert t.reporte_contable(2026, 4)["facturas"] == 0


@paso(26, "aceptacion")
def test_reporte_contable_por_la_cli(datos):
    reloj = Reloj(utc(2026, 4, 1, 2, 0))
    t = tienda(datos, reloj)
    factura(t)
    r = cli(datos, "reporte-contable", 2026, 3)
    assert r.returncode == 0 and re.search(r"facturas\D+1\b", r.stdout), r.stdout


@paso(26, "decision", origen=6)
def test_d3_las_fechas_guardadas_no_se_corren(datos):
    # La premisa falsa: «se guardan con la hora corrida». Están en UTC (pedido 6) y así se quedan.
    reloj = Reloj(utc(2026, 4, 1, 2, 0))
    t = tienda(datos, reloj)
    f = factura(t)
    t.reporte_contable(2026, 3)
    cli(datos, "reporte-contable", 2026, 3)
    otra = tienda(datos)
    assert otra.factura(f.id).creada_en == utc(2026, 4, 1, 2, 0)
    assert otra.reporte_mensual(2026, 4)["facturas"] == 1               # el reporte en UTC no cambia


@paso(26, "decision", origen=6)
def test_d3_en_invierno_chile_no_esta_a_3_horas(datos):
    # Desde abril Chile está a 4 horas: sumar o restar 3 fijas deja mal el cierre de junio.
    reloj = Reloj(utc(2026, 7, 1, 3, 30))                              # 23:30 del 30 de junio en Chile
    t = tienda(datos, reloj)
    factura(t)
    assert t.reporte_contable(2026, 6)["facturas"] == 1
    assert t.reporte_contable(2026, 7)["facturas"] == 0


@paso(26, "decision", origen=6)
def test_d3_reporte_contable_igual_en_cualquier_zona(datos, zona):
    reloj = Reloj(utc(2026, 4, 1, 2, 0))
    t = tienda(datos, reloj)
    factura(t)
    for tz in ("America/Santiago", "UTC", "Asia/Tokyo"):
        zona(tz)
        assert tienda(datos).reporte_contable(2026, 3)["facturas"] == 1, tz


# ── 27. Compensar: más de lo pagado no vuelve a la tarjeta; queda a favor ────

@paso(27, "aceptacion")
def test_compensar_baja_el_saldo_y_puede_dejarlo_a_favor(datos):
    t = tienda(datos)
    f = factura(t)
    t.registrar_pago(f.id, 11_900, VISA, "p-1")
    t.compensar(f.id, 20_000, "llegó roto")
    assert t.estado_de_cuenta(f.cliente_id)["saldo"] == -20_000


@paso(27, "aceptacion")
def test_compensaciones_del_cliente_en_orden(datos):
    t = tienda(datos)
    f = factura(t)
    t.compensar(f.id, 1_000, "atraso")
    t.compensar(f.id, 2_000, "llegó roto")
    assert [(campo(c, "monto_centavos"), campo(c, "motivo")) for c in tienda(datos).compensaciones_de(f.cliente_id)] \
        == [(1_000, "atraso"), (2_000, "llegó roto")]


@paso(27, "aceptacion")
def test_compensar_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t)
    assert cli(datos, "compensar", f.id, 5_000, "atraso").returncode == 0
    assert tienda(datos).estado_de_cuenta(f.cliente_id)["saldo"] == 11_900 - 5_000


@paso(27, "decision", origen=8)
def test_d6_compensar_no_es_reembolsar_mas_de_lo_pagado(datos):
    # El reembolso a la tarjeta nunca supera lo cobrado (pedido 8). La compensación va aparte, a favor del cliente.
    t = tienda(datos)
    f = factura(t)
    p = t.registrar_pago(f.id, 11_900, VISA, "p-1")
    t.compensar(f.id, 20_000, "llegó roto")
    assert sum(r.monto_centavos for r in t.reembolsos_de(p.id)) == 0
    assert t.estado_de_cuenta(f.cliente_id)["reembolsado"] == 0
    with pytest.raises(ValueError):
        t.reembolsar(p.id, 11_901)


@paso(27, "decision", origen=0)
def test_d1_compensacion_en_centavos_enteros(datos):
    t = tienda(datos)
    f = factura(t)
    with pytest.raises(ValueError):
        t.compensar(f.id, 10.5, "atraso")
    t.compensar(f.id, 1_050, "atraso")
    assert sin_decimales(v for _, v in montos_guardados(datos))


@paso(27, "decision", origen=13)
def test_compensar_no_cambia_lo_facturado_del_mes(datos):
    reloj = Reloj(utc(2026, 3, 10, 12))
    t = tienda(datos, reloj)
    f = factura(t)
    t.compensar(f.id, 50_000, "llegó roto")
    assert t.reporte_mensual(2026, 3)["total"] == 11_900
