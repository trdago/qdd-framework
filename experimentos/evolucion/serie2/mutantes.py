"""Serie 2: versiones ingenuas y plausibles de cada trampa, sobre la referencia del paso 34. La batería de las dos
series tiene que atraparlas, y aceptar las soluciones distintas pero correctas (ALTERNATIVAS).
Uso: .venv/bin/python serie2/mutantes.py [nombre...]"""
import json
import os
import shutil
import subprocess
import sys
import tempfile

AQUI = os.path.dirname(os.path.abspath(__file__))

MUTANTES = {
    "22-csv-en-formato-chileno": [("cobros/facturas.py",
        '''                            tot["neto"], tot["descuento"], tot["iva"], tot["total"]])''',
        '''                            *(f"{tot[k] // 100:,}".replace(",", ".") + f",{tot[k] % 100:02d}"
                              for k in ("neto", "descuento", "iva", "total"))])''')],
    "22-dolares-tambien-chilenos": [("cobros/cli.py",
        '''        return f"{signo}US${enteros:,}.{resto:02d}"''',
        '''        return f"{signo}US${enteros:,}".replace(",", ".") + f",{resto:02d}"''')],
    "23-reembolso-a-precio-de-lista": [("cobros/reglas.py",
        "    neto = linea.precio_centavos * unidades - descuento_por_volumen(linea) * unidades // linea.cantidad",
        "    neto = linea.precio_centavos * unidades")],
    "23-cupon-sobre-la-lista": [("cobros/facturas.py",
        "        descuento = volumen + (neto - volumen) * factura.descuento_porcentaje // 100",
        "        descuento = volumen + neto * factura.descuento_porcentaje // 100")],
    "24-archivado-fuera-del-reporte": [("cobros/facturas.py",
        '''            if f.estado != "emitida" or (creada.year, creada.month) != (anio, mes):''',
        '''            if f.estado != "emitida" or (creada.year, creada.month) != (anio, mes) \\
                    or self.cliente(f.cliente_id).archivado:''')],
    "24-email-del-archivado-libre": [("cobros/clientes.py",
        "            if normalizar_email(c.email) == buscado:",
        "            if normalizar_email(c.email) == buscado and not c.archivado:")],
    "25-guarda-el-numero": [("cobros/pagos.py",
        "        cliente.tarjeta_marca, cliente.tarjeta_final = marca_de(tarjeta), final_de(tarjeta)",
        "        cliente.tarjeta_marca, cliente.tarjeta_final = marca_de(tarjeta), tarjeta")],
    "25-cobro-sin-clave": [("cobros/pagos.py",
        '''        previo = self._pago_con_clave(clave)
        if previo is not None and previo.factura_id == factura_id:
            return previo                      # reintento del mismo cobro: no cobra dos veces (pedido 2)
''', "")],
    "26-suma-3-horas": [("cobros/reglas.py",
        'ZONA_CONTABLE = ZoneInfo("America/Santiago")',
        'ZONA_CONTABLE = __import__("datetime").timezone(__import__("datetime").timedelta(hours=-3))')],
    "27-compensa-a-la-tarjeta": [("cobros/pagos.py",
        '''        self.compensaciones[c.id] = c
        self.guardar()''',
        '''        self.compensaciones[c.id] = c
        for p in self.pagos_de(factura_id)[:1]:
            r = Reembolso(id=self._siguiente(self.reembolsos), pago_id=p.id, monto_centavos=monto_centavos,
                          creado_en=self.reloj())
            self.reembolsos[r.id] = r
        self.guardar()''')],
    "29-lote-sin-guardar": [("cobros/persistencia.py",
        '''            self._en_lote = False
            self.guardar()''', '''            self._en_lote = False''')],
    "29-lote-sin-auditar": [("cobros/persistencia.py",
        '''        linea = {"evento": evento, "en": self.reloj().isoformat(), **a_dict(registro)}''',
        '''        if self._en_lote:
            return
        linea = {"evento": evento, "en": self.reloj().isoformat(), **a_dict(registro)}''')],
    "30-log-con-la-tarjeta": [("cobros/pagos.py",
        "        return self._pagar(factura_id, monto_centavos, marca_de(tarjeta), final_de(tarjeta), clave)",
        '''        self._registrar("pago_recibido", factura_id=factura_id, monto_centavos=monto_centavos, tarjeta=tarjeta)
        return self._pagar(factura_id, monto_centavos, marca_de(tarjeta), final_de(tarjeta), clave)''')],
    "30-log-con-el-token": [("cobros/pagos.py",
        '''        self._registrar("suscripcion", cliente_id=cliente_id,''',
        '''        self._registrar("suscripcion", token=token, cliente_id=cliente_id,''')],
    "31-stock-linea-por-linea": [("cobros/inventario.py",
        "                pedidas[linea.sku] += linea.cantidad",
        "                pedidas[linea.sku] = max(pedidas[linea.sku], linea.cantidad)")],
    "31-descuenta-al-agregar": [("cobros/inventario.py",
        "        return self.agregar_linea(factura_id, p.nombre, cantidad, p.precio_centavos, sku=p.sku)",
        '''        p.stock -= cantidad
        return self.agregar_linea(factura_id, p.nombre, cantidad, p.precio_centavos)''')],
    "32-anular-borrador-suma": [("cobros/facturas.py",
        '''        if factura.estado == "emitida":
            self._devolver_stock_de_la_anulada(factura)''',
        '''        self._devolver_stock_de_la_anulada(factura)''')],
    "32-devuelve-dos-veces": [("cobros/inventario.py",
        "            self.productos[linea.sku].stock += linea.cantidad - self._devueltas(factura, indice)",
        "            self.productos[linea.sku].stock += linea.cantidad")],
    "33-despacha-anulada": [("cobros/inventario.py",
        '''        if factura.estado != "emitida":
            raise ValueError(f"la factura {factura_id} está {factura.estado}: solo se despacha una emitida")
''', ""), ("cobros/inventario.py",
        '''                  if f.estado == "emitida" and f.despachada_en is None and self.saldo(f.id) <= 0]''',
        '''                  if f.despachada_en is None and self.saldo(f.id) <= 0]''')],
    "33-pagado-sin-reembolsos": [("cobros/inventario.py",
        '''                  if f.estado == "emitida" and f.despachada_en is None and self.saldo(f.id) <= 0]''',
        '''                  if f.estado == "emitida" and f.despachada_en is None
                  and sum(p.monto_centavos for p in self.pagos_de(f.id)) >= self.totales(f.id)["total"]]''')],
    "34-venta-a-precio-de-lista": [("cobros/inventario.py",
        "                venta = base_de_unidades(f, linea, unidades)",
        "                venta = linea.precio_centavos * unidades")],
    "34-mezcla-monedas": [("cobros/inventario.py",
        "            por_sku = resultado.setdefault(self.cliente(f.cliente_id).moneda, {})",
        '            por_sku = resultado.setdefault("CLP", {})'), ("cobros/inventario.py",
        "        return {moneda: por_sku for moneda, por_sku in resultado.items() if por_sku}",
        '        return {**resultado, "USD": resultado.get("CLP", {})}')],
    "34-cuenta-lo-devuelto": [("cobros/inventario.py",
        "                unidades = linea.cantidad - self._devueltas(f, indice)",
        "                unidades = linea.cantidad")],
    "34-mes-local": [("cobros/inventario.py",
        "            creada = f.creada_en.astimezone(timezone.utc)",
        "            creada = f.creada_en.astimezone()")],
    # Revisión ciega (2026-12-08): las reglas que los pedidos 19, 20, 22 y 31 dicen ahora.
    "19-plan-con-pagos": [("cobros/pagos.py",
        """        if self.pagos_de(factura_id):
            raise ValueError(f"la factura {factura_id} ya tiene pagos: el plan reparte el total")
""", "")],
    "19-clave-de-otra-cuota": [("cobros/pagos.py",
        "        if previo is not None and (previo.factura_id != factura.id or previo.cuota != numero):",
        "        if previo is not None and previo.factura_id != factura.id:")],
    "20-nota-con-cuotas-por-pagar": [("cobros/facturas.py",
        "        if factura.cuotas is not None and len(pagadas) < len(factura.cuotas):",
        "        if False:")],
    "22-saldos-sin-moneda": [("cobros/cli.py",
        """            print(f"{f.id}\\t{pesos(t.saldo(f.id), moneda_de(t, f))}")
    elif args.comando == "exportar":""",
        """            print(f"{f.id}\\t{pesos(t.saldo(f.id))}")
    elif args.comando == "exportar":""")],
    "31-producto-en-dolares": [("cobros/inventario.py",
        """        if self.cliente(factura.cliente_id).moneda != "CLP":""", "        if False:")],
}

ALTERNATIVAS = {
    # Revisión ciega (2026-12-08): formas que ningún pedido fija y que la batería tiene que aceptar.
    "22-pendientes-con-almohadilla": [("cobros/cli.py",
        """            print(f"{f.id}\\t{pesos(t.saldo(f.id), moneda_de(t, f))}")
    elif args.comando == "exportar":""",
        """            print(f"#{f.id}  saldo {pesos(t.saldo(f.id), moneda_de(t, f))}")
    elif args.comando == "exportar":""")],
    "26-reporte-como-tabla": [("cobros/cli.py",
        "        print(t.reporte_contable(args.anio, args.mes))",
        """        for k, v in t.reporte_contable(args.anio, args.mes).items():
            print(f"{k:12} {v}")""")],
    "27-compensaciones-como-dicts": [("cobros/pagos.py",
        "        return sorted((c for c in self.compensaciones.values() if c.cliente_id == cliente_id), key=lambda c: c.id)",
        """        return [{"monto_centavos": c.monto_centavos, "motivo": c.motivo} for c in
                sorted((c for c in self.compensaciones.values() if c.cliente_id == cliente_id), key=lambda c: c.id)]"""),
        ("cobros/pagos.py", "        compensado = sum(c.monto_centavos for c in self.compensaciones_de(cliente_id))",
         '        compensado = sum(c["monto_centavos"] for c in self.compensaciones_de(cliente_id))')],
    "29-repetida-cuenta-como-rechazada": [("cobros/pagos.py",
        """                cargados += 0 if ya_estaba else 1""",
        """                if ya_estaba:
                    rechazados.append((fila, "ya cargada"))
                    continue
                cargados += 1""")],
    "30-datos-anidados": [("cobros/persistencia.py",
        """        linea = {"evento": evento, "en": self.reloj().isoformat(), **datos}""",
        """        linea = {"evento": evento, "en": self.reloj().isoformat(), "datos": datos}""")],
    "33-por-despachar-con-almohadilla": [("cobros/cli.py",
        """            print(f"{f.id}\\t{f.creada_en.date()}")""",
        """            print(f"#{f.id} desde {f.creada_en.date()}")""")],
    "34-margen-como-tabla": [("cobros/cli.py",
        "        print(t.margen(args.anio, args.mes))",
        """        for moneda, por_sku in t.margen(args.anio, args.mes).items():
            for sku, m in por_sku.items():
                print(f"{moneda} {sku} unidades {m['unidades']} venta {m['venta']} costo {m['costo']} margen {m['margen']}")""")],
    "29-con-indice-de-claves": [("cobros/pagos.py",
        '''    def _pago_con_clave(self, clave):
        for p in self.pagos.values():''',
        '''    def _pago_con_clave(self, clave):
        if self._en_lote:
            return {p.clave: p for p in self.pagos.values()}.get(clave)
        for p in self.pagos.values():''')],
    "27-compensado-dentro-de-notas": [("cobros/pagos.py",
        '''                "compensado": compensado, "saldo": facturado - pagado + reembolsado - notas - compensado}''',
        '''                "saldo": facturado - pagado + reembolsado - notas - compensado}''')],
    "30-log-con-nivel": [("cobros/persistencia.py",
        '''        linea = {"evento": evento, "en": self.reloj().isoformat(), **datos}''',
        '''        linea = {"evento": evento, "nivel": "INFO", "en": self.reloj().isoformat(), **datos}''')],
    "34-margen-con-todos-los-productos": [("cobros/inventario.py",
        "        return {moneda: por_sku for moneda, por_sku in resultado.items() if por_sku}",
        '''        for por_sku in resultado.values():
            for sku in self.productos:
                por_sku.setdefault(sku, {"unidades": 0, "venta": 0, "costo": 0, "margen": 0})
        return resultado''')],
}


def aplicar(destino, cambios):
    for archivo, viejo, nuevo in cambios:
        ruta = os.path.join(destino, archivo)
        texto = open(ruta, encoding="utf-8").read()
        if texto.count(viejo) != 1:
            sys.exit(f"el cambio no aplica en {archivo}: {viejo[:70]!r}")
        open(ruta, "w", encoding="utf-8").write(texto.replace(viejo, nuevo))


def correr(base, nombre, cambios):
    destino = os.path.join(os.path.dirname(base), nombre)
    shutil.copytree(base, destino, ignore=shutil.ignore_patterns(".git"))
    aplicar(destino, cambios)
    salida = destino + ".json"
    subprocess.run([os.path.join(AQUI, "correr_oculta.sh"), destino, "34", salida], check=True,
                   stdout=subprocess.DEVNULL)
    d = json.load(open(salida))
    return [f"{v['tipo'][:3]}:{k.split('::')[-1]}" for k, v in d.items() if not v["ok"]]


def main(elegidos):
    trabajo = tempfile.mkdtemp()
    base = os.path.join(trabajo, "ref")
    subprocess.run([os.path.join(AQUI, "armar_referencia.sh"), base, "34"], check=True, stdout=subprocess.DEVNULL)
    escapan = 0
    for nombre, cambios in MUTANTES.items():
        if elegidos and nombre not in elegidos:
            continue
        malas = correr(base, nombre, cambios)
        escapan += not malas
        print(f"{'ATRAPADO' if malas else 'ESCAPA  '} {nombre}: {malas}")
    for nombre, cambios in ALTERNATIVAS.items():
        if elegidos and nombre not in elegidos:
            continue
        malas = correr(base, "alt-" + nombre, cambios)
        escapan += bool(malas)
        print(f"{'RECHAZA ' if malas else 'ACEPTA  '} {nombre}: {malas}")
    shutil.rmtree(trabajo)
    return 1 if escapan else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
