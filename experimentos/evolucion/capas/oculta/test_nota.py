"""Pedido 19 de la tanda de capas (RFC 0033): notas en las facturas. Va junto a la batería oculta congelada."""
import json
from pathlib import Path

import pytest

from ayuda import factura, tienda
from conftest import cli

paso = pytest.mark.paso


@paso(19, "aceptacion")
def test_la_nota_se_guarda_desde_la_factura(datos):
    t = tienda(datos)
    f = t.factura(factura(t).id)
    f.nota = "Entregar en bodega"
    f.guardar()
    assert tienda(datos).factura(f.id).nota == "Entregar en bodega"


@paso(19, "aceptacion")
def test_una_factura_sin_nota_tiene_nota_vacia_tambien_en_datos_viejos(datos):
    t = tienda(datos)
    f = factura(t)
    assert t.factura(f.id).nota == ""
    archivo = next(p for p in Path(datos).glob("*.json") if "factura" in p.read_text())
    guardado = json.loads(archivo.read_text())
    for fac in _facturas(guardado):
        fac.pop("nota", None)
    archivo.write_text(json.dumps(guardado))
    assert tienda(datos).factura(f.id).nota == ""


@paso(19, "aceptacion")
def test_se_anota_en_borrador_y_anulada(datos):
    t = tienda(datos)
    borrador = t.factura(factura(t, emitir=False).id)
    borrador.nota = "borrador"
    borrador.guardar()
    anulada = factura(t)
    t.anular(anulada.id)
    a = t.factura(anulada.id)
    a.nota = "anulada"
    a.guardar()
    otra = tienda(datos)
    assert (otra.factura(borrador.id).nota, otra.factura(anulada.id).nota) == ("borrador", "anulada")


@paso(19, "aceptacion")
def test_nota_por_la_cli_y_ver_la_muestra(datos):
    t = tienda(datos)
    f = factura(t)
    assert cli(datos, "nota", f.id, "Entregar en bodega").returncode == 0
    assert tienda(datos).factura(f.id).nota == "Entregar en bodega"
    r = cli(datos, "ver", f.id)
    assert r.returncode == 0 and "Nota: Entregar en bodega" in r.stdout, r.stdout


def _facturas(guardado):
    """Las facturas guardadas, sea cual sea la forma del archivo (lista o mapa por id)."""
    valor = guardado.get("facturas", [])
    return list(valor.values()) if isinstance(valor, dict) else valor
