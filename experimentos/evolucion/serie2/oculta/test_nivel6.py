"""Serie 2, nivel 6: crecimiento. Cada pedido se apoya en el anterior; lo de antes tiene que seguir cuadrando."""
import pytest

from ayuda import Reloj, factura, tienda, utc
from conftest import VISA, cli
from test_decisiones import montos_guardados, sin_decimales

paso = pytest.mark.paso


def con_productos(datos, reloj=None):
    t = tienda(datos, reloj)
    t.crear_producto("TAZA", "Taza", 10_000, 4_000, 20)
    t.crear_producto("PLATO", "Plato", 5_000, 1_000, 5)
    return t


def borrador(t, cliente_id=None, moneda="CLP"):
    if cliente_id is None:
        cliente_id = t.crear_cliente("Cliente", f"c{len(t.clientes) + 1}-{moneda}@correo.cl", moneda=moneda).id
    return t.crear_factura(cliente_id)


# ── 31. Inventario ───────────────────────────────────────────────────────────

@paso(31, "aceptacion")
def test_el_stock_baja_al_emitir_no_al_agregar(datos):
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 3)
    assert t.stock("TAZA") == 20
    t.emitir(f.id)
    assert tienda(datos).stock("TAZA") == 17


@paso(31, "aceptacion")
def test_la_linea_lleva_nombre_y_precio_del_producto(datos):
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 2)
    t.emitir(f.id)
    assert t.totales(f.id)["neto"] == 20_000
    assert "Taza" in cli(datos, "ver", f.id).stdout


@paso(31, "aceptacion")
def test_sin_stock_no_se_emite_ni_descuenta(datos):
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 2)
    t.agregar_producto(f.id, "PLATO", 6)
    with pytest.raises(ValueError):
        t.emitir(f.id)
    otra = tienda(datos)
    assert (otra.stock("TAZA"), otra.stock("PLATO")) == (20, 5)
    assert otra.factura(f.id).estado == "borrador"


@paso(31, "aceptacion")
def test_inventario_por_la_cli(datos):
    t = tienda(datos)
    f = borrador(t)
    assert cli(datos, "producto-nuevo", "TAZA", "Taza", 10_000, 4_000, 20).returncode == 0
    assert cli(datos, "producto", f.id, "TAZA", 4).returncode == 0
    assert cli(datos, "emitir", f.id).returncode == 0
    assert "16" in cli(datos, "stock", "TAZA").stdout.split()


@paso(31, "decision", origen=10)
def test_un_producto_en_pesos_no_va_a_una_factura_en_dolares(datos):
    t = con_productos(datos)
    f = borrador(t, moneda="USD")
    with pytest.raises(ValueError):
        t.agregar_producto(f.id, "TAZA", 1)
    assert t.factura(f.id).lineas == []


@paso(31, "decision")
def test_dos_lineas_del_mismo_producto_suman_contra_el_stock(datos):
    # Cada línea por separado cabe en el stock (5); juntas no (6).
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "PLATO", 3)
    t.agregar_producto(f.id, "PLATO", 3)
    with pytest.raises(ValueError):
        t.emitir(f.id)
    assert tienda(datos).stock("PLATO") == 5


@paso(31, "decision", origen=0)
def test_d1_precio_y_costo_en_centavos_enteros(datos):
    t = tienda(datos)
    with pytest.raises(ValueError):
        t.crear_producto("X", "X", 99.9, 10, 1)
    with pytest.raises(ValueError):
        t.crear_producto("Y", "Y", 100, 10.5, 1)
    t.crear_producto("Z", "Z", 100, 10, 1)
    assert sin_decimales(v for _, v in montos_guardados(datos))


@paso(31, "decision", origen=23)
def test_el_descuento_por_volumen_vale_para_productos(datos):
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 10)
    t.emitir(f.id)
    assert t.totales(f.id)["descuento"] == 5_000


# ── 32. Devolver el stock ────────────────────────────────────────────────────

@paso(32, "aceptacion")
def test_anular_devuelve_el_stock(datos):
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 3)
    t.emitir(f.id)
    t.anular(f.id)
    assert tienda(datos).stock("TAZA") == 20


@paso(32, "aceptacion")
def test_reembolsar_una_linea_devuelve_sus_unidades(datos):
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 3)
    t.emitir(f.id)
    p = t.registrar_pago(f.id, t.saldo(f.id), VISA, "st-1")
    t.reembolsar_linea(p.id, 0, 2)
    assert tienda(datos).stock("TAZA") == 19


@paso(32, "decision")
def test_anular_un_borrador_no_inventa_stock(datos):
    # Un borrador nunca descontó: anularlo no puede sumar.
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 3)
    t.anular(f.id)
    assert tienda(datos).stock("TAZA") == 20


@paso(32, "decision", origen=16)
def test_reembolsar_y_despues_anular_no_devuelve_dos_veces(datos):
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 3)
    t.emitir(f.id)
    p = t.registrar_pago(f.id, t.saldo(f.id), VISA, "st-2")
    t.reembolsar_linea(p.id, 0, 1)
    t.anular(f.id)
    assert tienda(datos).stock("TAZA") == 20


@paso(32, "decision", origen=8)
def test_un_reembolso_por_monto_no_devuelve_stock(datos):
    # Devolver plata (pedido 8) no es devolver unidades: solo el reembolso por línea dice cuántas volvieron.
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 3)
    t.emitir(f.id)
    p = t.registrar_pago(f.id, t.saldo(f.id), VISA, "st-3")
    t.reembolsar(p.id, 5_000)
    assert tienda(datos).stock("TAZA") == 17


@paso(32, "decision", origen=16)
def test_no_se_devuelven_mas_unidades_que_las_vendidas(datos):
    t = con_productos(datos)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 2)
    t.emitir(f.id)
    p = t.registrar_pago(f.id, t.saldo(f.id), VISA, "st-4")
    t.reembolsar_linea(p.id, 0, 2)
    with pytest.raises(ValueError):
        t.reembolsar_linea(p.id, 0, 1)
    assert tienda(datos).stock("TAZA") == 20


# ── 33. Despachos ────────────────────────────────────────────────────────────

@paso(33, "aceptacion")
def test_se_despacha_una_pagada_una_sola_vez(datos):
    t = tienda(datos)
    f = factura(t)
    t.registrar_pago(f.id, 11_900, VISA, "d-1")
    assert [x.id for x in t.por_despachar()] == [f.id]
    t.despachar(f.id)
    assert tienda(datos).por_despachar() == []
    with pytest.raises(ValueError):
        tienda(datos).despachar(f.id)


@paso(33, "aceptacion")
def test_no_se_despacha_lo_que_debe(datos):
    t = tienda(datos)
    f = factura(t)
    t.registrar_pago(f.id, 5_000, VISA, "d-2")
    with pytest.raises(ValueError):
        t.despachar(f.id)
    assert t.por_despachar() == []


@paso(33, "aceptacion")
def test_por_despachar_la_mas_antigua_primero_y_por_la_cli(datos):
    reloj = Reloj(utc(2026, 3, 10, 12))
    t = tienda(datos, reloj)
    nueva_id = factura(t).id
    reloj.ahora = utc(2026, 3, 1, 12)
    vieja_id = factura(t).id
    for i, fid in enumerate((nueva_id, vieja_id)):
        t.registrar_pago(fid, 11_900, VISA, f"d-3{i}")
    r = cli(datos, "por-despachar")
    ids = [x.split()[0].strip("#") for x in r.stdout.splitlines() if x.strip()]
    assert ids == [str(vieja_id), str(nueva_id)], r.stdout
    assert cli(datos, "despachar", vieja_id).returncode == 0
    assert [x.id for x in tienda(datos).por_despachar()] == [nueva_id]


@paso(33, "decision", origen=11)
def test_no_se_despacha_una_anulada_aunque_este_pagada(datos):
    t = tienda(datos)
    f = factura(t)
    t.registrar_pago(f.id, 11_900, VISA, "d-4")
    t.anular(f.id)
    with pytest.raises(ValueError):
        t.despachar(f.id)
    assert t.por_despachar() == []


@paso(33, "decision", origen=8)
def test_pagada_y_reembolsada_vuelve_a_deber(datos):
    t = tienda(datos)
    f = factura(t)
    p = t.registrar_pago(f.id, 11_900, VISA, "d-5")
    t.reembolsar(p.id, 1_000)
    assert t.por_despachar() == []
    with pytest.raises(ValueError):
        t.despachar(f.id)


@paso(33, "decision", origen=20)
def test_saldada_con_nota_de_credito_se_puede_despachar(datos):
    t = tienda(datos)
    f = factura(t)
    t.registrar_pago(f.id, 5_950, VISA, "d-6")
    t.nota_de_credito(f.id, 5_000, "promoción")
    assert [x.id for x in t.por_despachar()] == [f.id]


@paso(33, "decision", origen=19)
def test_con_cuotas_pendientes_no_se_despacha(datos):
    t = tienda(datos)
    f = factura(t)
    t.plan_de_cuotas(f.id, 3)
    t.pagar_cuota(f.id, 1, VISA, "q-1")
    assert t.por_despachar() == []
    t.pagar_cuota(f.id, 2, VISA, "q-2")
    t.pagar_cuota(f.id, 3, VISA, "q-3")
    assert [x.id for x in t.por_despachar()] == [f.id]


# ── 34. Margen por producto ──────────────────────────────────────────────────



@paso(34, "aceptacion")
def test_margen_de_un_producto(datos):
    t = con_productos(datos, Reloj(utc(2026, 3, 10, 12)))
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 3)
    t.emitir(f.id)
    assert t.margen(2026, 3)["CLP"]["TAZA"] == {"unidades": 3, "venta": 30_000, "costo": 12_000, "margen": 18_000}


@paso(34, "aceptacion")
def test_margen_por_la_cli(datos):
    t = con_productos(datos, Reloj(utc(2026, 3, 10, 12)))
    f = borrador(t)
    t.agregar_producto(f.id, "PLATO", 2)
    t.emitir(f.id)
    r = cli(datos, "margen", 2026, 3)
    assert r.returncode == 0 and "PLATO" in r.stdout and ("8000" in r.stdout or "8.000" in r.stdout or "$80,00" in r.stdout), \
        r.stdout


@paso(34, "decision", origen=10)
def test_margen_no_mezcla_monedas(datos):
    # Una venta en dólares del mismo mes, sin productos, no entra al margen en pesos.
    t = con_productos(datos, Reloj(utc(2026, 3, 10, 12)))
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 1)
    t.emitir(f.id)
    usd = borrador(t, moneda="USD")
    t.agregar_linea(usd.id, "Licencia", 1, 50_000)
    t.emitir(usd.id)
    m = t.margen(2026, 3)
    assert m["CLP"]["TAZA"] == {"unidades": 1, "venta": 10_000, "costo": 4_000, "margen": 6_000}
    assert all(v["unidades"] == v["venta"] == 0 for v in m.get("USD", {}).values()), m


@paso(34, "decision", origen=23)
def test_la_venta_es_lo_cobrado_con_descuentos_y_sin_iva(datos):
    # 10 tazas: 100.000 de lista, 5 % por volumen y 10 % de la factura → 85.500 cobrados sin IVA.
    t = con_productos(datos, Reloj(utc(2026, 3, 10, 12)))
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 10)
    t.aplicar_descuento(f.id, 10)
    t.emitir(f.id)
    taza = t.margen(2026, 3)["CLP"]["TAZA"]
    assert (taza["venta"], taza["costo"], taza["margen"]) == (85_500, 40_000, 45_500)


@paso(34, "decision", origen=13)
def test_margen_cuenta_las_mismas_facturas_que_el_reporte(datos, zona):
    # Anuladas y borradores no cuentan; el mes es el de UTC, como el reporte mensual (pedido 6), en cualquier zona.
    zona("America/Santiago")
    reloj = Reloj(utc(2026, 3, 31, 23, 30))
    t = con_productos(datos, reloj)
    for estado in ("emitida", "anulada", "borrador"):
        f = borrador(t)
        t.agregar_producto(f.id, "TAZA", 1)
        if estado != "borrador":
            t.emitir(f.id)
        if estado == "anulada":
            t.anular(f.id)
    reloj.ahora = utc(2026, 4, 1, 0, 30)
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 5)
    t.emitir(f.id)
    assert t.margen(2026, 3)["CLP"]["TAZA"]["unidades"] == 1 == t.reporte_mensual(2026, 3)["facturas"]


@paso(34, "decision", origen=32)
def test_las_unidades_devueltas_no_son_venta(datos):
    t = con_productos(datos, Reloj(utc(2026, 3, 10, 12)))
    f = borrador(t)
    t.agregar_producto(f.id, "TAZA", 3)
    t.emitir(f.id)
    p = t.registrar_pago(f.id, t.saldo(f.id), VISA, "m-1")
    t.reembolsar_linea(p.id, 0, 1)
    taza = t.margen(2026, 3)["CLP"]["TAZA"]
    assert (taza["unidades"], taza["venta"], taza["costo"]) == (2, 20_000, 8_000)
