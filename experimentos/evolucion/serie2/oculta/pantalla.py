"""Lo que se lee en la pantalla de la CLI sin exigir un formato que ningún pedido fijó (revisión ciega, 2026-12-08)."""
import re


def linea_con(salida, id_, monto):
    """Una línea que empieza con el id (con o sin «#») y trae ese monto, con cualquier separador."""
    return re.search(rf"^\s*#?{id_}\b.*{re.escape(monto)}", salida, re.M) is not None


def valores(x):
    """Todos los valores de un JSON, a cualquier profundidad."""
    if isinstance(x, dict):
        for v in x.values():
            yield from valores(v)
        return
    if isinstance(x, list):
        for v in x:
            yield from valores(v)
        return
    yield x


def campo(x, nombre):
    """Un campo de un objeto o de un dict: los dos son razonables si el pedido no fija el tipo."""
    if isinstance(x, dict):
        return x[nombre]
    return getattr(x, nombre)
