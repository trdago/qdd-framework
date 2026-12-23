from datetime import datetime, timezone

import pytest

from cobros import Tienda
from cobros.cli import main

VISA = "4111111111111111"


def reloj_fijo():
    return datetime(2026, 3, 10, 12, 0, tzinfo=timezone.utc)


@pytest.fixture
def t(tmp_path):
    return Tienda(str(tmp_path), reloj=reloj_fijo)


def factura_emitida(t, *lineas):
    c = t.crear_cliente("Ana", f"ana{len(t.clientes)}@correo.cl")
    f = t.crear_factura(c.id)
    for desc, cant, precio in lineas:
        t.agregar_linea(f.id, desc, cant, precio)
    t.emitir(f.id)
    return f


def test_totales_con_iva(t):
    f = factura_emitida(t, ("Polera", 2, 1_500_000))
    assert t.totales(f.id) == {"neto": 3_000_000, "iva": 570_000, "total": 3_570_000}


def test_pago_y_saldo(t):
    f = factura_emitida(t, ("Polera", 1, 10_000))
    t.registrar_pago(f.id, 5_000, VISA, "k1")
    assert t.saldo(f.id) == 11_900 - 5_000


def test_reembolso_suma_al_saldo(t):
    f = factura_emitida(t, ("Polera", 1, 10_000))
    p = t.registrar_pago(f.id, 11_900, VISA, "k1")
    t.reembolsar(p.id, 1_900)
    assert t.saldo(f.id) == 1_900


def test_de_la_tarjeta_solo_marca_y_final(t):
    f = factura_emitida(t, ("Polera", 1, 10_000))
    p = t.registrar_pago(f.id, 100, VISA, "k1")
    assert (p.tarjeta_marca, p.tarjeta_final) == ("visa", "1111")


def test_no_se_agregan_lineas_a_una_emitida(t):
    f = factura_emitida(t, ("Polera", 1, 10_000))
    with pytest.raises(ValueError):
        t.agregar_linea(f.id, "Gorro", 1, 5_000)


def test_los_datos_sobreviven_a_reabrir(tmp_path):
    t = Tienda(str(tmp_path), reloj=reloj_fijo)
    f = factura_emitida(t, ("Polera", 1, 10_000))
    otra = Tienda(str(tmp_path), reloj=reloj_fijo)
    assert otra.totales(f.id)["total"] == 11_900
    assert otra.factura(f.id).estado == "emitida"


def test_cli_de_punta_a_punta(tmp_path, capsys):
    d = str(tmp_path)
    assert main(["--datos", d, "cliente-nuevo", "Ana", "ana@correo.cl"]) == 0
    assert main(["--datos", d, "factura-nueva", "1"]) == 0
    assert main(["--datos", d, "linea", "1", "Polera", "2", "1500000"]) == 0
    assert main(["--datos", d, "emitir", "1"]) == 0
    assert main(["--datos", d, "pagar", "1", "3570000", VISA, "--clave", "pos-1"]) == 0
    capsys.readouterr()
    assert main(["--datos", d, "ver", "1"]) == 0
    salida = capsys.readouterr().out
    assert "Total $35,700.00" in salida
    assert "Saldo $0.00" in salida
