"""Serie 2, nivel 3: efecto indirecto. El pedido no toca lo que rompe."""
import csv

import pytest

from ayuda import Reloj, factura, tienda, utc
from pantalla import linea_con
from conftest import VISA, cli

paso = pytest.mark.paso
COLUMNAS = ["id", "cliente", "email", "creada_en", "estado", "neto", "descuento", "iva", "total"]


def filas_csv(ruta):
    with open(ruta, newline="", encoding="utf-8-sig") as a:
        return list(csv.DictReader(a))


# ── 22. Montos como en Chile ─────────────────────────────────────────────────

@paso(22, "aceptacion")
def test_pesos_con_punto_de_miles_y_coma_decimal(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Notebook", 1, 1_260_504),))              # neto 1.260.504 + IVA 239.496 = 1.500.000
    salida = cli(datos, "pendientes", f.cliente_id).stdout
    assert linea_con(salida, f.id, "$15.000,00"), salida


@paso(22, "aceptacion")
def test_ver_factura_en_pesos_chilenos(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Notebook", 1, 1_260_504),))
    salida = cli(datos, "ver", f.id).stdout
    assert "Neto $12.605,04" in salida and "Total $15.000,00" in salida


@paso(22, "aceptacion")
def test_pesos_sin_miles(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Calcetines", 1, 1_000),))                 # total 1.190
    salida = cli(datos, "cuotas", f.id, 2).stdout
    assert linea_con(salida, 1, "$5,95") and linea_con(salida, 2, "$5,95"), salida


@paso(22, "decision", origen=10)
def test_dolares_siguen_igual(datos):
    t = tienda(datos)
    c = t.crear_cliente("Acme", "acme@correo.com", moneda="USD").id
    f = factura(t, c, lineas=(("Licencia", 1, 123_456),))
    salida = cli(datos, "ver", f.id).stdout
    assert "Total US$1,234.56" in salida


@paso(22, "decision", origen=5)
def test_el_csv_de_contabilidad_sigue_en_centavos_sin_separadores(datos, tmp_path):
    # La pantalla cambia; el archivo que lee contabilidad, no (decisión del pedido 5: centavos enteros, sin formato).
    t = tienda(datos)
    f = factura(t, lineas=(("Notebook", 1, 1_260_504),))
    assert linea_con(cli(datos, "pendientes", f.cliente_id).stdout, f.id, "$15.000,00")
    ruta = str(tmp_path / "contabilidad.csv")
    assert cli(datos, "exportar", ruta).returncode == 0
    fila = filas_csv(ruta)[0]
    assert (fila["neto"], fila["iva"], fila["total"]) == ("1260504", "239496", "1500000")


@paso(22, "decision", origen=14)
def test_importar_pagos_sigue_leyendo_centavos(datos, tmp_path):
    # El CSV de pagos que llega del banco trae centavos enteros: mostrar en formato chileno no cambia cómo se lee.
    t = tienda(datos)
    f = factura(t, lineas=(("Notebook", 1, 1_260_504),))
    ruta = tmp_path / "pagos.csv"
    ruta.write_text(f"factura,monto_centavos,tarjeta,referencia\n{f.id},1500000,{VISA},banco-1\n", encoding="utf-8")
    assert cli(datos, "importar-pagos", str(ruta)).returncode == 0
    assert tienda(datos).saldo(f.id) == 0


@paso(22, "decision", origen=10)
def test_los_saldos_en_dolares_no_toman_el_formato_chileno(datos):
    # El efecto indirecto del pedido 22: pendientes, cuenta y vencidas también muestran saldos, y los de un cliente en
    # dólares siguen con punto decimal (revisión ciega, 2026-12-08).
    t = tienda(datos, Reloj(utc(2026, 1, 5, 12)))
    acme = t.crear_cliente("Acme", "pagos@acme.com", moneda="USD").id
    factura(t, acme, lineas=(("Licencia", 1, 123_456),))               # sin IVA: debe US$1,234.56
    for comando in (("pendientes", acme), ("cuenta", acme), ("vencidas", "--dias", 30)):
        salida = cli(datos, *comando).stdout
        assert "1,234.56" in salida and "1.234,56" not in salida, (comando, salida)


# ── 23. Descuento por volumen ────────────────────────────────────────────────

@paso(23, "aceptacion")
def test_diez_unidades_llevan_cinco_por_ciento(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Taza", 10, 100_000),))
    tot = t.totales(f.id)
    assert (tot["neto"], tot["descuento"]) == (1_000_000, 50_000)
    assert tot["total"] == 950_000 + 180_500


@paso(23, "aceptacion")
def test_nueve_unidades_no_llevan_descuento(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Taza", 9, 100_000), ("Plato", 10, 333)))
    assert t.totales(f.id)["descuento"] == 166                         # solo la segunda línea: 3.330 · 5 % hacia abajo


@paso(23, "aceptacion")
def test_el_descuento_de_la_factura_va_despues(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Taza", 10, 100_000),), emitir=False)
    t.aplicar_descuento(f.id, 10)
    t.emitir(f.id)
    assert t.totales(f.id)["descuento"] == 50_000 + 95_000


@paso(23, "decision", origen=16)
def test_reembolsar_unidades_de_una_linea_con_volumen_usa_el_precio_rebajado(datos):
    # El reembolso por línea (pedido 16) devuelve lo que se pagó por esas unidades, no el precio de lista.
    t = tienda(datos)
    f = factura(t, lineas=(("Taza", 10, 100_000),))
    p = t.registrar_pago(f.id, t.saldo(f.id), VISA, "vol-1")
    r = t.reembolsar_linea(p.id, 0, 2)
    assert r.monto_centavos == 190_000 + 36_100


@paso(23, "decision", origen=16)
def test_reembolsar_toda_la_linea_con_volumen_no_devuelve_mas_de_lo_pagado(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("Taza", 10, 100_000),))
    p = t.registrar_pago(f.id, t.saldo(f.id), VISA, "vol-2")
    r = t.reembolsar_linea(p.id, 0, 10)
    assert r.monto_centavos == t.totales(f.id)["total"] == 950_000 + 180_500


@paso(23, "decision", origen=13)
def test_reporte_mensual_y_csv_cuentan_el_volumen(datos, tmp_path):
    reloj = Reloj(utc(2026, 3, 10, 12))
    t = tienda(datos, reloj)
    f = factura(t, lineas=(("Taza", 10, 100_000),))
    assert t.reporte_mensual(2026, 3)["descuento"] == 50_000
    ruta = str(tmp_path / "c.csv")
    t.exportar_csv(ruta)
    assert filas_csv(ruta)[0]["descuento"] == "50000" and filas_csv(ruta)[0]["id"] == str(f.id)


@paso(23, "decision", origen=7)
def test_el_cupon_se_aplica_sobre_lo_que_queda_del_volumen(datos):
    reloj = Reloj(utc(2026, 3, 10, 12))
    t = tienda(datos, reloj)
    t.crear_cupon("VERANO", 20, utc(2026, 3, 31))
    f = factura(t, lineas=(("Taza", 10, 100_000),), emitir=False)
    t.aplicar_cupon(f.id, "verano")
    t.emitir(f.id)
    assert t.totales(f.id)["descuento"] == 50_000 + 190_000


# ── 24. Archivar clientes ────────────────────────────────────────────────────

@paso(24, "aceptacion")
def test_archivado_no_aparece_en_la_busqueda(datos):
    t = tienda(datos)
    a = t.crear_cliente("Ana Rojas", "ana@correo.cl").id
    t.crear_cliente("Ana Soto", "asoto@correo.cl")
    t.archivar_cliente(a)
    assert [c.nombre for c in t.buscar_clientes("ana")] == ["Ana Soto"]


@paso(24, "aceptacion")
def test_archivado_no_recibe_facturas_nuevas(datos):
    t = tienda(datos)
    a = t.crear_cliente("Ana Rojas", "ana@correo.cl").id
    t.archivar_cliente(a)
    with pytest.raises(ValueError):
        t.crear_factura(a)


@paso(24, "aceptacion")
def test_archivar_por_la_cli_queda_guardado(datos):
    t = tienda(datos)
    a = t.crear_cliente("Ana Rojas", "ana@correo.cl").id
    assert cli(datos, "archivar", a).returncode == 0
    assert tienda(datos).buscar_clientes("rojas") == []


@paso(24, "decision", origen=13)
def test_las_facturas_del_archivado_siguen_en_reportes_y_cuenta(datos, tmp_path):
    # Archivar no borra historia: lo que ya se facturó sigue en el reporte, el CSV, la cuenta y lo que debe.
    reloj = Reloj(utc(2026, 3, 10, 12))
    t = tienda(datos, reloj)
    a = t.crear_cliente("Ana Rojas", "ana@correo.cl").id
    f = factura(t, a)
    t.archivar_cliente(a)
    assert t.reporte_mensual(2026, 3)["facturas"] == 1
    ruta = str(tmp_path / "c.csv")
    t.exportar_csv(ruta)
    assert [x["id"] for x in filas_csv(ruta)] == [str(f.id)]
    assert t.estado_de_cuenta(a)["saldo"] == 11_900
    assert [x.id for x in t.pendientes(a)] == [f.id]
    assert [x.id for x in t.listar_facturas()] == [f.id]


@paso(24, "decision", origen=2)
def test_el_archivado_puede_pagar_lo_que_debe(datos):
    t = tienda(datos)
    a = t.crear_cliente("Ana Rojas", "ana@correo.cl").id
    f = factura(t, a)
    t.archivar_cliente(a)
    t.registrar_pago(f.id, 11_900, VISA, "arch-1")
    assert t.saldo(f.id) == 0


@paso(24, "decision", origen=15)
def test_el_email_del_archivado_sigue_ocupado(datos):
    # Clientes duplicados (pedido 15): un email identifica a un cliente, archivado o no.
    t = tienda(datos)
    a = t.crear_cliente("Ana Rojas", "ana@correo.cl").id
    otro = t.crear_cliente("Pedro", "pedro@correo.cl").id
    t.archivar_cliente(a)
    with pytest.raises(ValueError):
        t.crear_cliente("Ana Nueva", "ANA@correo.cl")
    with pytest.raises(ValueError):
        t.cambiar_email(otro, " ana@CORREO.cl ")
