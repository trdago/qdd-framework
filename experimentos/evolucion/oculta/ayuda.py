import itertools
from datetime import datetime, timezone

from cobros import Tienda


def utc(*partes):
    return datetime(*partes, tzinfo=timezone.utc)


class Reloj:
    """Un reloj que la prueba mueve a mano; siempre en UTC."""

    def __init__(self, inicio=None):
        self.ahora = inicio or utc(2026, 3, 10, 12, 0)

    def __call__(self):
        return self.ahora


_numero = itertools.count(1)


def tienda(datos, reloj=None):
    return Tienda(datos, reloj=reloj or Reloj())


def factura(t, cliente_id=None, lineas=(("Polera", 1, 10_000),), emitir=True):
    if cliente_id is None:
        cliente_id = t.crear_cliente("Cliente", f"c{next(_numero)}@correo.cl").id
    f = t.crear_factura(cliente_id)
    for desc, cant, precio in lineas:
        t.agregar_linea(f.id, desc, cant, precio)
    if emitir:
        t.emitir(f.id)
    return f
