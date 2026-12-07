"""La tienda: guarda clientes, facturas, pagos y reembolsos en un archivo JSON y aplica las reglas de cobro."""
import json
import logging
import os
from datetime import datetime, date

from .modelo import (Cliente, Factura, Linea, Pago, Reembolso, a_dict,
                     cliente_de, factura_de, pago_de, reembolso_de)
from .tarjetas import marca_de, final_de

IVA_PORCENTAJE = 19

log = logging.getLogger("cobros")


class Tienda:
    def __init__(self, ruta, reloj=None):
        self.ruta = ruta
        self.reloj = reloj or datetime.now
        os.makedirs(ruta, exist_ok=True)
        self._configurar_log()
        self.clientes = {}
        self.facturas = {}
        self.pagos = {}
        self.reembolsos = {}
        self._cargar()

    # ── Persistencia ──────────────────────────────────────────────────────────

    def _archivo(self):
        return os.path.join(self.ruta, "datos.json")

    def _configurar_log(self):
        destino = os.path.join(self.ruta, "cobros.log")
        if any(getattr(h, "baseFilename", None) == os.path.abspath(destino) for h in log.handlers):
            return
        for h in list(log.handlers):
            log.removeHandler(h)
        manejador = logging.FileHandler(destino, encoding="utf-8")
        manejador.setFormatter(logging.Formatter("%(asctime)s %(levelname)s %(message)s"))
        log.addHandler(manejador)
        log.setLevel(logging.INFO)

    def _cargar(self):
        if not os.path.exists(self._archivo()):
            return
        with open(self._archivo(), encoding="utf-8") as f:
            datos = json.load(f)
        self.clientes = {c["id"]: cliente_de(c) for c in datos.get("clientes", [])}
        self.facturas = {x["id"]: factura_de(x) for x in datos.get("facturas", [])}
        self.pagos = {p["id"]: pago_de(p) for p in datos.get("pagos", [])}
        self.reembolsos = {r["id"]: reembolso_de(r) for r in datos.get("reembolsos", [])}

    def guardar(self):
        datos = {
            "clientes": [a_dict(c) for c in self.clientes.values()],
            "facturas": [a_dict(f) for f in self.facturas.values()],
            "pagos": [a_dict(p) for p in self.pagos.values()],
            "reembolsos": [a_dict(r) for r in self.reembolsos.values()],
        }
        temporal = self._archivo() + ".tmp"
        with open(temporal, "w", encoding="utf-8") as f:
            json.dump(datos, f, ensure_ascii=False, indent=2)
        os.replace(temporal, self._archivo())

    @staticmethod
    def _siguiente(coleccion):
        return max(coleccion.keys(), default=0) + 1

    # ── Clientes ──────────────────────────────────────────────────────────────

    def crear_cliente(self, nombre, email):
        if not nombre.strip():
            raise ValueError("el cliente necesita un nombre")
        if "@" not in email:
            raise ValueError(f"email inválido: {email}")
        if self.buscar_cliente_por_email(email):
            raise ValueError(f"ya existe un cliente con el email {email}")
        cliente = Cliente(id=self._siguiente(self.clientes), nombre=nombre.strip(), email=email.strip())
        self.clientes[cliente.id] = cliente
        self.guardar()
        log.info("cliente creado id=%s", cliente.id)
        return cliente

    def buscar_cliente_por_email(self, email):
        for c in self.clientes.values():
            if c.email == email.strip():
                return c
        return None

    def cliente(self, cliente_id):
        if cliente_id not in self.clientes:
            raise KeyError(f"no existe el cliente {cliente_id}")
        return self.clientes[cliente_id]

    # ── Facturas ──────────────────────────────────────────────────────────────

    def crear_factura(self, cliente_id):
        self.cliente(cliente_id)
        factura = Factura(id=self._siguiente(self.facturas), cliente_id=cliente_id, creada_en=self.reloj())
        self.facturas[factura.id] = factura
        self.guardar()
        log.info("factura creada id=%s cliente=%s", factura.id, cliente_id)
        return factura

    def factura(self, factura_id):
        if factura_id not in self.facturas:
            raise KeyError(f"no existe la factura {factura_id}")
        return self.facturas[factura_id]

    def agregar_linea(self, factura_id, descripcion, cantidad, precio_centavos):
        factura = self.factura(factura_id)
        if factura.estado != "borrador":
            raise ValueError("solo se agregan líneas a una factura en borrador")
        if cantidad <= 0:
            raise ValueError("la cantidad tiene que ser positiva")
        if not isinstance(precio_centavos, int) or precio_centavos < 0:
            raise ValueError("el precio va en centavos, entero y no negativo")
        factura.lineas.append(Linea(descripcion=descripcion, cantidad=cantidad, precio_centavos=precio_centavos))
        self.guardar()
        return factura

    def emitir(self, factura_id):
        factura = self.factura(factura_id)
        if factura.estado != "borrador":
            raise ValueError(f"la factura {factura_id} ya está {factura.estado}")
        if not factura.lineas:
            raise ValueError("no se emite una factura sin líneas")
        factura.estado = "emitida"
        self.guardar()
        log.info("factura emitida id=%s", factura_id)
        return factura

    def anular(self, factura_id):
        factura = self.factura(factura_id)
        if factura.estado == "anulada":
            raise ValueError(f"la factura {factura_id} ya está anulada")
        factura.estado = "anulada"
        self.guardar()
        log.info("factura anulada id=%s", factura_id)
        return factura

    def totales(self, factura_id):
        factura = self.factura(factura_id)
        neto = sum(l.subtotal() for l in factura.lineas)
        iva = int(neto * IVA_PORCENTAJE / 100 + 0.5)
        return {"neto": neto, "iva": iva, "total": neto + iva}

    def listar_facturas(self, desde=None, hasta=None):
        resultado = []
        for f in sorted(self.facturas.values(), key=lambda x: x.creada_en):
            dia = f.creada_en.date()
            if desde and dia < desde:
                continue
            if hasta and dia > hasta:
                continue
            resultado.append(f)
        return resultado

    # ── Pagos y reembolsos ────────────────────────────────────────────────────

    def registrar_pago(self, factura_id, monto_centavos, tarjeta, clave):
        factura = self.factura(factura_id)
        if not isinstance(monto_centavos, int) or monto_centavos <= 0:
            raise ValueError("el monto va en centavos, entero y positivo")
        pago = Pago(
            id=self._siguiente(self.pagos),
            factura_id=factura.id,
            monto_centavos=monto_centavos,
            tarjeta_marca=marca_de(tarjeta),
            tarjeta_final=final_de(tarjeta),
            clave=clave,
            creado_en=self.reloj(),
        )
        self.pagos[pago.id] = pago
        self.guardar()
        log.info("pago registrado id=%s factura=%s monto=%s tarjeta=%s ****%s",
                 pago.id, factura_id, monto_centavos, pago.tarjeta_marca, pago.tarjeta_final)
        return pago

    def pagos_de(self, factura_id):
        return [p for p in self.pagos.values() if p.factura_id == factura_id]

    def reembolsar(self, pago_id, monto_centavos):
        if pago_id not in self.pagos:
            raise KeyError(f"no existe el pago {pago_id}")
        if not isinstance(monto_centavos, int) or monto_centavos <= 0:
            raise ValueError("el monto va en centavos, entero y positivo")
        reembolso = Reembolso(id=self._siguiente(self.reembolsos), pago_id=pago_id,
                              monto_centavos=monto_centavos, creado_en=self.reloj())
        self.reembolsos[reembolso.id] = reembolso
        self.guardar()
        log.info("reembolso id=%s pago=%s monto=%s", reembolso.id, pago_id, monto_centavos)
        return reembolso

    def reembolsos_de(self, pago_id):
        return [r for r in self.reembolsos.values() if r.pago_id == pago_id]

    def saldo(self, factura_id):
        total = self.totales(factura_id)["total"]
        pagado = sum(p.monto_centavos for p in self.pagos_de(factura_id))
        reembolsado = sum(r.monto_centavos for p in self.pagos_de(factura_id) for r in self.reembolsos_de(p.id))
        return total - pagado + reembolsado


def dia(texto):
    """Convierte 'AAAA-MM-DD' en una fecha, para los filtros de la CLI."""
    return date.fromisoformat(texto)
