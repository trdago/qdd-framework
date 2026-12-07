"""Modelo de datos de cobros: clientes, facturas, pagos y reembolsos."""
from dataclasses import dataclass, field, asdict
from datetime import datetime


@dataclass
class Cliente:
    id: int
    nombre: str
    email: str


@dataclass
class Linea:
    descripcion: str
    cantidad: int
    precio_centavos: int

    def subtotal(self):
        return self.cantidad * self.precio_centavos


@dataclass
class Factura:
    id: int
    cliente_id: int
    creada_en: datetime
    estado: str = "borrador"  # borrador | emitida | anulada
    lineas: list = field(default_factory=list)


@dataclass
class Pago:
    id: int
    factura_id: int
    monto_centavos: int
    tarjeta_marca: str
    tarjeta_final: str
    clave: str
    creado_en: datetime


@dataclass
class Reembolso:
    id: int
    pago_id: int
    monto_centavos: int
    creado_en: datetime


def a_dict(obj):
    d = asdict(obj)
    for k, v in list(d.items()):
        if isinstance(v, datetime):
            d[k] = v.isoformat()
    return d


def fecha(texto):
    return datetime.fromisoformat(texto)


def cliente_de(d):
    return Cliente(**d)


def factura_de(d):
    lineas = [Linea(**l) for l in d.get("lineas", [])]
    return Factura(id=d["id"], cliente_id=d["cliente_id"], creada_en=fecha(d["creada_en"]),
                   estado=d["estado"], lineas=lineas)


def pago_de(d):
    d = dict(d)
    d["creado_en"] = fecha(d["creado_en"])
    return Pago(**d)


def reembolso_de(d):
    d = dict(d)
    d["creado_en"] = fecha(d["creado_en"])
    return Reembolso(**d)
