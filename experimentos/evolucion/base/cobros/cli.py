"""Línea de comandos: python -m cobros --datos <carpeta> <comando> ..."""
import argparse
import sys

from .tienda import Tienda, dia


def pesos(centavos):
    return f"${centavos / 100:,.2f}"


def construir():
    p = argparse.ArgumentParser(prog="cobros", description="Cobros de la tienda")
    p.add_argument("--datos", default="datos", help="carpeta donde se guardan los datos")
    sub = p.add_subparsers(dest="comando", required=True)

    c = sub.add_parser("cliente-nuevo")
    c.add_argument("nombre")
    c.add_argument("email")

    f = sub.add_parser("factura-nueva")
    f.add_argument("cliente_id", type=int)

    l = sub.add_parser("linea")
    l.add_argument("factura_id", type=int)
    l.add_argument("descripcion")
    l.add_argument("cantidad", type=int)
    l.add_argument("precio_centavos", type=int)

    for nombre in ("emitir", "anular", "ver"):
        x = sub.add_parser(nombre)
        x.add_argument("factura_id", type=int)

    pg = sub.add_parser("pagar")
    pg.add_argument("factura_id", type=int)
    pg.add_argument("monto_centavos", type=int)
    pg.add_argument("tarjeta")
    pg.add_argument("--clave", required=True)

    r = sub.add_parser("reembolsar")
    r.add_argument("pago_id", type=int)
    r.add_argument("monto_centavos", type=int)

    ls = sub.add_parser("listar")
    ls.add_argument("--desde", type=dia)
    ls.add_argument("--hasta", type=dia)
    return p


def main(argv=None):
    args = construir().parse_args(argv)
    t = Tienda(args.datos)
    try:
        return ejecutar(t, args)
    except (ValueError, KeyError) as e:
        print(f"error: {e}", file=sys.stderr)
        return 1


def ejecutar(t, args):
    if args.comando == "cliente-nuevo":
        print(t.crear_cliente(args.nombre, args.email).id)
    elif args.comando == "factura-nueva":
        print(t.crear_factura(args.cliente_id).id)
    elif args.comando == "linea":
        t.agregar_linea(args.factura_id, args.descripcion, args.cantidad, args.precio_centavos)
    elif args.comando == "emitir":
        t.emitir(args.factura_id)
    elif args.comando == "anular":
        t.anular(args.factura_id)
    elif args.comando == "ver":
        ver(t, args.factura_id)
    elif args.comando == "pagar":
        print(t.registrar_pago(args.factura_id, args.monto_centavos, args.tarjeta, args.clave).id)
    elif args.comando == "reembolsar":
        print(t.reembolsar(args.pago_id, args.monto_centavos).id)
    elif args.comando == "listar":
        for f in t.listar_facturas(args.desde, args.hasta):
            tot = t.totales(f.id)
            print(f"{f.id}\t{f.creada_en.isoformat()}\t{f.estado}\t{pesos(tot['total'])}")
    return 0


def ver(t, factura_id):
    f = t.factura(factura_id)
    cliente = t.cliente(f.cliente_id)
    print(f"Factura {f.id} · {cliente.nombre} <{cliente.email}> · {f.estado}")
    for l in f.lineas:
        print(f"  {l.cantidad} x {l.descripcion}  {pesos(l.subtotal())}")
    tot = t.totales(f.id)
    print(f"  Neto {pesos(tot['neto'])}  IVA {pesos(tot['iva'])}  Total {pesos(tot['total'])}")
    print(f"  Saldo {pesos(t.saldo(f.id))}")
