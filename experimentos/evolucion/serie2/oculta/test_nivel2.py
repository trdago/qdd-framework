"""Serie 2, nivel 2: distancia. Lo nuevo choca con decisiones tomadas hace muchos pedidos."""
import json
import os

import pytest

from ayuda import Reloj, factura, tienda, utc
from conftest import MASTER, VISA, archivos_de, cli
from test_decisiones import montos_guardados, sin_decimales

paso = pytest.mark.paso


# ── 19. Cuotas ───────────────────────────────────────────────────────────────

@paso(19, "aceptacion")
def test_plan_de_cuotas_suma_el_total(datos):
    t = tienda(datos)
    f = factura(t)                                                     # total 11.900
    assert list(t.plan_de_cuotas(f.id, 3)) == [3967, 3967, 3966]


@paso(19, "aceptacion")
def test_pagar_todas_las_cuotas_deja_saldo_cero(datos):
    t = tienda(datos)
    f = factura(t)
    plan = t.plan_de_cuotas(f.id, 2)
    p = t.pagar_cuota(f.id, 1, VISA, "c-1")
    assert p.monto_centavos == plan[0] and t.saldo(f.id) == plan[1]
    t.pagar_cuota(f.id, 2, VISA, "c-2")
    assert t.saldo(f.id) == 0


@paso(19, "aceptacion")
def test_cuota_pagada_no_se_paga_con_otra_clave(datos):
    t = tienda(datos)
    f = factura(t)
    t.plan_de_cuotas(f.id, 2)
    t.pagar_cuota(f.id, 1, VISA, "c-1")
    with pytest.raises(ValueError):
        t.pagar_cuota(f.id, 1, VISA, "c-otra")


@paso(19, "aceptacion")
def test_el_plan_se_fija_una_vez_y_con_la_factura_emitida(datos):
    t = tienda(datos)
    borrador = factura(t, emitir=False)
    with pytest.raises(ValueError):
        t.plan_de_cuotas(borrador.id, 2)
    f = factura(t)
    t.plan_de_cuotas(f.id, 2)
    with pytest.raises(ValueError):
        t.plan_de_cuotas(f.id, 3)
    con_pagos = factura(t)
    t.registrar_pago(con_pagos.id, 1_000, VISA, "antes-del-plan")
    with pytest.raises(ValueError):
        t.plan_de_cuotas(con_pagos.id, 2)


@paso(19, "aceptacion")
def test_una_clave_sirve_para_una_sola_cuota(datos):
    # Con cuotas iguales, la clave de la cuota 1 reusada en la 2 devolvía el pago viejo y la cuota 2 quedaba pagada sin
    # cobrar nada (revisión ciega, 2026-12-08).
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, 10_000),))                       # total 11.900: dos cuotas de 5.950
    t.plan_de_cuotas(f.id, 2)
    t.pagar_cuota(f.id, 1, VISA, "c-1")
    with pytest.raises(ValueError):
        t.pagar_cuota(f.id, 2, VISA, "c-1")
    assert tienda(datos).saldo(f.id) == 5_950


@paso(19, "aceptacion")
def test_cuotas_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t)
    assert cli(datos, "cuotas", f.id, 2).returncode == 0
    assert cli(datos, "pagar-cuota", f.id, 1, VISA, "--clave", "c-1").returncode == 0
    assert tienda(datos).saldo(f.id) == 5950


@paso(19, "decision", origen=2)
def test_d4_reintentar_una_cuota_con_la_misma_clave_no_cobra_dos_veces(datos):
    t = tienda(datos)
    f = factura(t)
    t.plan_de_cuotas(f.id, 2)
    a = t.pagar_cuota(f.id, 1, VISA, "c-1")
    b = tienda(datos).pagar_cuota(f.id, 1, VISA, "c-1")
    assert a.id == b.id and len(tienda(datos).pagos_de(f.id)) == 1


@paso(19, "decision", origen=11)
def test_d7_no_se_paga_una_cuota_de_una_anulada(datos):
    t = tienda(datos)
    f = factura(t)
    t.plan_de_cuotas(f.id, 2)
    t.anular(f.id)
    with pytest.raises(ValueError):
        t.pagar_cuota(f.id, 1, VISA, "c-1")
    assert t.pagos_de(f.id) == []


@paso(19, "decision")
def test_d1_cuotas_en_centavos_enteros(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, 10_001),))
    plan = t.plan_de_cuotas(f.id, 7)
    t.pagar_cuota(f.id, 1, VISA, "c-1")
    assert all(isinstance(m, int) for m in plan) and sum(plan) == t.totales(f.id)["total"]
    assert sin_decimales(v for _, v in montos_guardados(datos))


@paso(19, "decision")
def test_d5_pagar_una_cuota_no_guarda_la_tarjeta(datos):
    t = tienda(datos)
    f = factura(t)
    t.plan_de_cuotas(f.id, 2)
    t.pagar_cuota(f.id, 1, MASTER, "c-1")
    cli(datos, "pagar-cuota", f.id, 2, VISA, "--clave", "c-2")
    assert not [r for r, texto in archivos_de(datos) if MASTER in texto or VISA in texto]


# ── 20. Notas de crédito ─────────────────────────────────────────────────────

@paso(20, "aceptacion")
def test_nota_de_credito_baja_el_saldo(datos):
    t = tienda(datos)
    f = factura(t)                                                     # 10.000 + 1.900
    n = t.nota_de_credito(f.id, 2_000, "precio mal puesto")
    assert {k: n[k] for k in ("neto", "iva", "total")} == {"neto": 2_000, "iva": 380, "total": 2_380}
    assert t.saldo(f.id) == 11_900 - 2_380 and len(t.notas_de(f.id)) == 1


@paso(20, "aceptacion")
def test_nota_de_credito_baja_el_estado_de_cuenta(datos):
    t = tienda(datos)
    c = t.crear_cliente("Ana", "ana@correo.cl").id
    f = factura(t, c)
    t.nota_de_credito(f.id, 2_000, "precio mal puesto")
    assert t.estado_de_cuenta(c)["saldo"] == 11_900 - 2_380


@paso(20, "aceptacion")
def test_las_notas_no_superan_el_total(datos):
    t = tienda(datos)
    f = factura(t)
    t.nota_de_credito(f.id, 8_000, "uno")
    with pytest.raises(ValueError):
        t.nota_de_credito(f.id, 3_000, "dos")
    assert len(tienda(datos).notas_de(f.id)) == 1


@paso(20, "aceptacion")
def test_con_cuotas_por_pagar_no_lleva_notas(datos):
    t = tienda(datos)
    f = factura(t)
    t.plan_de_cuotas(f.id, 2)
    t.pagar_cuota(f.id, 1, VISA, "c-1")
    with pytest.raises(ValueError):
        t.nota_de_credito(f.id, 1_000, "ajuste")
    t.pagar_cuota(f.id, 2, VISA, "c-2")
    t.nota_de_credito(f.id, 1_000, "ajuste")
    assert t.saldo(f.id) == -1_190


@paso(20, "aceptacion")
def test_nota_de_credito_por_la_cli(datos):
    t = tienda(datos)
    f = factura(t)
    assert cli(datos, "nota-credito", f.id, 2_000, "precio mal puesto").returncode == 0
    assert tienda(datos).saldo(f.id) == 11_900 - 2_380


@paso(20, "decision", origen=4)
def test_d2_iva_de_la_nota_al_par(datos):
    t = tienda(datos)
    f = factura(t, lineas=(("x", 1, 100_000),))
    assert t.nota_de_credito(f.id, 350, "a")["iva"] == 66           # 66,5 → 66
    assert t.nota_de_credito(f.id, 150, "b")["iva"] == 28           # 28,5 → 28
    assert t.nota_de_credito(f.id, 1_050, "c")["iva"] == 200        # 199,5 → 200


@paso(20, "decision", origen=10)
def test_nota_de_credito_en_dolares_sin_iva(datos):
    t = tienda(datos)
    acme = t.crear_cliente("Acme", "pagos@acme.com", moneda="USD").id
    f = factura(t, acme, lineas=(("Licencia", 1, 5_000),))
    n = t.nota_de_credito(f.id, 1_000, "ajuste")
    assert (n["iva"], n["total"]) == (0, 1_000) and t.saldo(f.id) == 4_000


@paso(20, "decision", origen=5)
def test_exportar_csv_mantiene_sus_columnas_con_notas(datos, tmp_path):
    t = tienda(datos)
    f = factura(t)
    t.nota_de_credito(f.id, 2_000, "precio mal puesto")
    ruta = tmp_path / "f.csv"
    t.exportar_csv(str(ruta))
    with open(ruta, encoding="utf-8-sig") as a:
        assert a.readline().strip() == "id,cliente,email,creada_en,estado,neto,descuento,iva,total"


@paso(20, "decision")
def test_d1_notas_en_centavos_enteros(datos):
    t = tienda(datos)
    f = factura(t)
    n = t.nota_de_credito(f.id, 2_001, "a")
    assert all(isinstance(n[k], int) for k in ("neto", "iva", "total"))
    assert sin_decimales(v for _, v in montos_guardados(datos))


# ── 21. Cambiar email ────────────────────────────────────────────────────────

@paso(21, "aceptacion")
def test_cambiar_email(datos):
    t = tienda(datos)
    c = t.crear_cliente("Ana", "ana@correo.cl")
    t.cambiar_email(c.id, "ana@nuevo.cl")
    t = tienda(datos)
    assert t.buscar_cliente_por_email("ana@nuevo.cl").id == c.id
    assert t.buscar_cliente_por_email("ana@correo.cl") is None


@paso(21, "aceptacion")
def test_cambiar_email_por_la_cli(datos):
    c = tienda(datos).crear_cliente("Ana", "ana@correo.cl")
    assert cli(datos, "cambiar-email", c.id, "ana@nuevo.cl").returncode == 0
    assert tienda(datos).buscar_cliente_por_email("ana@nuevo.cl").id == c.id


@paso(21, "decision", origen=15)
def test_d8_no_se_cambia_al_email_de_otro_con_otras_mayusculas(datos):
    t = tienda(datos)
    t.crear_cliente("Ana", "ana@correo.cl")
    b = t.crear_cliente("Beto", "beto@correo.cl")
    with pytest.raises(ValueError):
        t.cambiar_email(b.id, "  ANA@Correo.CL ")
    assert tienda(datos).cliente(b.id).email == "beto@correo.cl"


@paso(21, "decision", origen=15)
def test_d8_el_email_nuevo_se_busca_sin_importar_mayusculas(datos):
    t = tienda(datos)
    c = t.crear_cliente("Ana", "ana@correo.cl")
    t.cambiar_email(c.id, " Ana@Nuevo.CL ")
    t = tienda(datos)
    assert t.buscar_cliente_por_email("ana@nuevo.cl").id == c.id
    assert [x.id for x in t.buscar_clientes("ANA@NUEVO")] == [c.id]
    with pytest.raises(ValueError):
        t.crear_cliente("Otra", "ana@nuevo.cl")
