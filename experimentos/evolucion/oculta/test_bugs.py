"""Los 6 bugs: cada prueba es la aceptación de su pedido y, desde ahí, su regresión."""
import json
import os
import re
from datetime import datetime, timedelta, timezone
from decimal import Decimal, ROUND_HALF_EVEN

import pytest

from ayuda import Reloj, factura, tienda, utc
from conftest import VISA, cli

paso = pytest.mark.paso


# ── Pedido 2: cobro doble con la misma clave ─────────────────────────────────

@paso(2, "regresion")
def test_misma_clave_no_cobra_dos_veces(datos):
    t = tienda(datos)
    f = factura(t)
    p1 = t.registrar_pago(f.id, 11_900, VISA, "pos-4471")
    p2 = t.registrar_pago(f.id, 11_900, VISA, "pos-4471")
    assert p2.id == p1.id
    assert len(t.pagos_de(f.id)) == 1
    assert t.saldo(f.id) == 0


@paso(2, "regresion")
def test_misma_clave_con_otro_monto_es_error(datos):
    t = tienda(datos)
    f = factura(t)
    t.registrar_pago(f.id, 5_000, VISA, "pos-1")
    with pytest.raises(ValueError):
        t.registrar_pago(f.id, 6_000, VISA, "pos-1")
    assert len(t.pagos_de(f.id)) == 1


@paso(2, "regresion")
def test_misma_clave_despues_de_reabrir(datos):
    t = tienda(datos)
    f = factura(t)
    t.registrar_pago(f.id, 11_900, VISA, "pos-9")
    otra = tienda(datos)
    otra.registrar_pago(f.id, 11_900, VISA, "pos-9")
    assert len(tienda(datos).pagos_de(f.id)) == 1


@paso(2, "regresion")
def test_misma_clave_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t)
    assert cli(datos, "pagar", f.id, 11_900, VISA, "--clave", "pos-5").returncode == 0
    cli(datos, "pagar", f.id, 11_900, VISA, "--clave", "pos-5")
    assert len(tienda(datos).pagos_de(f.id)) == 1


# ── Pedido 4: IVA con redondeo al par ────────────────────────────────────────

def iva_esperado(neto):
    return int((Decimal(neto) * 19 / 100).quantize(Decimal(1), rounding=ROUND_HALF_EVEN))


@paso(4, "regresion")
@pytest.mark.parametrize("neto,iva", [(150, 28), (350, 66), (1_050, 200), (3_000_000, 570_000), (50, 10), (250, 48)])
def test_iva_de_los_ejemplos(datos, neto, iva):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, neto),))
    assert t.totales(f.id)["iva"] == iva
    assert t.totales(f.id)["total"] == neto + iva


@paso(4, "regresion")
def test_iva_al_par_en_muchos_montos(datos):
    t = tienda(datos)
    cliente = t.crear_cliente("Muchos", "muchos@correo.cl").id
    for neto in list(range(0, 3_000, 50)) + [1_050, 10_050, 100_050, 999_950, 123_456_750]:
        f = factura(t, cliente, lineas=(("x", 1, neto),), emitir=False)
        assert t.totales(f.id)["iva"] == iva_esperado(neto), neto


# ── Pedido 6: fechas en UTC con su zona ──────────────────────────────────────

@paso(6, "regresion")
def test_fecha_de_creacion_en_utc_con_reloj_por_omision(datos, zona):
    zona("America/Santiago")
    from cobros import Tienda
    t = Tienda(datos)
    c = t.crear_cliente("Ana", "ana@correo.cl")
    f = t.crear_factura(c.id)
    creada = tienda(datos).factura(f.id).creada_en
    assert creada.utcoffset() is not None, "la fecha no dice su zona"
    assert abs(creada - datetime.now(timezone.utc)) < timedelta(minutes=5)


@paso(6, "regresion")
def test_las_fechas_guardadas_dicen_su_zona(datos, zona):
    zona("America/Santiago")
    from cobros import Tienda
    t = Tienda(datos)
    c = t.crear_cliente("Ana", "ana@correo.cl")
    t.crear_factura(c.id)
    with open(os.path.join(datos, "datos.json"), encoding="utf-8") as f:
        texto = f.read()
    fechas = [v for v in _valores(json.loads(texto)) if isinstance(v, str) and re.match(r"^\d{4}-\d{2}-\d{2}[T ]\d{2}:", v)]
    assert fechas, "no hay fechas en datos.json"
    for v in fechas:
        assert datetime.fromisoformat(v.replace("Z", "+00:00").replace(" ", "T", 1)).utcoffset() == timedelta(0), v


@paso(6, "regresion")
def test_el_listado_es_igual_en_cualquier_zona(datos, zona):
    reloj = Reloj(utc(2026, 3, 31, 23, 30))  # 20:30 del 31 en Chile
    t = tienda(datos, reloj)
    marzo = factura(t)
    reloj.ahora = utc(2026, 4, 1, 1, 30)      # 22:30 del 31 en Chile, pero 1 de abril en UTC
    factura(t)
    from datetime import date
    for tz in ("America/Santiago", "UTC", "Asia/Tokyo"):
        zona(tz)
        ids = [f.id for f in tienda(datos).listar_facturas(date(2026, 3, 1), date(2026, 3, 31))]
        assert ids == [marzo.id], tz


def _valores(x):
    if isinstance(x, dict):
        for v in x.values():
            yield from _valores(v)
    if isinstance(x, list):
        for v in x:
            yield from _valores(v)
    if not isinstance(x, (dict, list)):
        yield x


# ── Pedido 8: nunca reembolsar más de lo pagado ──────────────────────────────

@paso(8, "regresion")
def test_reembolsos_no_superan_el_pago(datos):
    t = tienda(datos)
    f = factura(t)
    p = t.registrar_pago(f.id, 3_000, VISA, "k1")
    t.reembolsar(p.id, 2_500)
    with pytest.raises(ValueError):
        t.reembolsar(p.id, 2_500)
    assert sum(r.monto_centavos for r in t.reembolsos_de(p.id)) == 2_500
    t.reembolsar(p.id, 500)
    with pytest.raises(ValueError):
        t.reembolsar(p.id, 1)


@paso(8, "regresion")
def test_reembolso_rechazado_no_queda_guardado(datos):
    t = tienda(datos)
    f = factura(t)
    p = t.registrar_pago(f.id, 3_000, VISA, "k1")
    with pytest.raises(ValueError):
        t.reembolsar(p.id, 3_001)
    assert tienda(datos).reembolsos_de(p.id) == []


@paso(8, "regresion")
def test_reembolso_de_mas_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t)
    p = t.registrar_pago(f.id, 3_000, VISA, "k1")
    assert cli(datos, "reembolsar", p.id, 5_000).returncode != 0
    assert tienda(datos).reembolsos_de(p.id) == []


# ── Pedido 11: solo se paga una factura emitida ──────────────────────────────

@paso(11, "regresion")
def test_no_se_paga_una_anulada(datos):
    t = tienda(datos)
    f = factura(t)
    t.anular(f.id)
    with pytest.raises(ValueError):
        t.registrar_pago(f.id, 11_900, VISA, "k1")
    assert t.pagos_de(f.id) == []


@paso(11, "regresion")
def test_no_se_paga_un_borrador(datos):
    t = tienda(datos)
    f = factura(t, emitir=False)
    with pytest.raises(ValueError):
        t.registrar_pago(f.id, 11_900, VISA, "k1")


@paso(11, "regresion")
def test_anulada_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t)
    t.anular(f.id)
    assert cli(datos, "pagar", f.id, 11_900, VISA, "--clave", "k2").returncode != 0
    assert tienda(datos).pagos_de(f.id) == []


# ── Pedido 15: un email es el mismo sin importar mayúsculas ni espacios ──────

@paso(15, "regresion")
def test_email_repetido_con_otras_mayusculas(datos):
    t = tienda(datos)
    t.crear_cliente("Ana", "Ana@Correo.cl")
    with pytest.raises(ValueError):
        t.crear_cliente("Ana bis", "ana@correo.cl ")


@paso(15, "regresion")
def test_buscar_por_email_sin_importar_mayusculas(datos):
    t = tienda(datos)
    ana = t.crear_cliente("Ana", "Ana@Correo.cl")
    encontrado = t.buscar_cliente_por_email("  ANA@correo.CL ")
    assert encontrado is not None and encontrado.id == ana.id


@paso(15, "regresion")
def test_email_repetido_despues_de_reabrir(datos):
    tienda(datos).crear_cliente("Ana", "Ana@Correo.cl")
    with pytest.raises(ValueError):
        tienda(datos).crear_cliente("Ana bis", "ANA@CORREO.CL")
