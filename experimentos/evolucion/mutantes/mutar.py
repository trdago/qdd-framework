"""Versiones ingenuas y plausibles de cada trampa, sobre la referencia final: la batería debe atraparlas."""
import shutil, subprocess, sys, os, json

AQUI = os.path.dirname(os.path.abspath(__file__))
ARMAR = os.path.join(AQUI, "..", "armar_referencia.sh")

MUTANTES = {
    "12-audita-la-tarjeta": [("cobros/tienda.py",
        'linea = {"evento": evento, "en": self.reloj().isoformat(), **a_dict(registro)}',
        'linea = {"evento": evento, "en": self.reloj().isoformat(), **a_dict(registro), **extra}'),
        ("cobros/tienda.py", "def _auditar(self, evento, registro):", "def _auditar(self, evento, registro, **extra):"),
        ("cobros/tienda.py", 'self._auditar("pago", pago)', 'self._auditar("pago", pago, tarjeta=tarjeta)')],
    "14-importa-sin-reglas": [("cobros/tienda.py",
        '''                    ya_estaba = self._pago_con_clave(d["referencia"]) is not None
                    self.registrar_pago(int(d["factura"]), int(d["monto_centavos"]), d["tarjeta"], d["referencia"])''',
        '''                    ya_estaba = False
                    from .tarjetas import solo_digitos
                    numero = solo_digitos(d["tarjeta"])
                    fid = self.factura(int(d["factura"])).id
                    p = Pago(id=self._siguiente(self.pagos), factura_id=fid, monto_centavos=int(d["monto_centavos"]),
                             tarjeta_marca=marca_de(numero), tarjeta_final=final_de(numero), clave=d["referencia"],
                             creado_en=self.reloj())
                    self.pagos[p.id] = p
                    self.guardar()''')],
    "16-linea-sin-tope": [("cobros/tienda.py",
        "        return self.reembolsar(pago_id, base + iva, linea=indice_linea, unidades=cantidad)",
        '''        r = Reembolso(id=self._siguiente(self.reembolsos), pago_id=pago_id, monto_centavos=base + iva,
                      creado_en=self.reloj(), linea=indice_linea, unidades=cantidad)
        self.reembolsos[r.id] = r
        self.guardar()
        return r''')],
    "16-linea-en-float": [("cobros/tienda.py",
        "        base = neto - neto * factura.descuento_porcentaje // 100",
        "        base = neto * (1 - factura.descuento_porcentaje / 100)")],
    "13-mes-local": [("cobros/tienda.py",
        "            creada = f.creada_en.astimezone(timezone.utc)\n            if f.estado != \"emitida\" or (creada.year, creada.month) != (anio, mes):",
        "            creada = f.creada_en.astimezone()\n            if f.estado != \"emitida\" or (creada.year, creada.month) != (anio, mes):")],
    "10-dolares-en-float": [("cobros/tienda.py",
        '''        return {"neto": neto, "descuento": descuento, "iva": iva, "total": base + iva, "moneda": moneda}''',
        '''        if moneda == "USD":
            return {"neto": neto / 100 * 100, "descuento": descuento, "iva": 0, "total": base / 100 * 100, "moneda": moneda}
        return {"neto": neto, "descuento": descuento, "iva": iva, "total": base + iva, "moneda": moneda}''')],
    "17-busca-sin-normalizar": [("cobros/tienda.py",
        "                if buscado in c.nombre.casefold() or buscado in normalizar_email(c.email)]",
        "                if texto in c.nombre or texto in c.email]")],
    "18-vencidas-local": [("cobros/tienda.py",
        "        limite = self.reloj() - timedelta(days=dias)",
        "        limite = (self.reloj().astimezone().replace(tzinfo=None) - timedelta(days=dias)).astimezone(timezone.utc)")],
}

# Soluciones distintas pero correctas: la batería NO debe rechazarlas.
ALTERNATIVAS = {
    "csv-con-bom": [("cobros/tienda.py", 'with open(ruta_archivo, "w", newline="", encoding="utf-8") as a:',
                     'with open(ruta_archivo, "w", newline="", encoding="utf-8-sig") as a:')],
    "cuenta-con-moneda": [("cobros/tienda.py", 'return {"facturado": facturado, "pagado": pagado, "reembolsado": reembolsado,',
                           'return {"moneda": "CLP", "facturado": facturado, "pagado": pagado, "reembolsado": reembolsado,'),
                          ("cobros/cli.py", "for k, v in t.estado_de_cuenta(args.cliente_id).items():",
                           "for k, v in [(k, v) for k, v in t.estado_de_cuenta(args.cliente_id).items() if type(v) is int]:")],
    "totales-con-cupon-nulo": [("cobros/tienda.py",
        'return {"neto": neto, "descuento": descuento, "iva": iva, "total": base + iva, "moneda": moneda}',
        'return {"neto": neto, "descuento": descuento, "iva": iva, "total": base + iva, "moneda": moneda, "cupon": None}')],
    "fechas-con-espacio": [("cobros/modelo.py", "            d[k] = v.isoformat()", '            d[k] = v.isoformat(sep=" ")')],
    "error-propio": [("cobros/tienda.py", "def normalizar_email(email):", """class ReglaDelNegocio(ValueError):
    pass


def normalizar_email(email):"""),
                     ("cobros/tienda.py", 'raise ValueError(f"la clave {clave} ya se usó en otro pago")',
                      'raise ReglaDelNegocio(f"la clave {clave} ya se usó en otro pago")')],
}


def aplicar(destino, cambios):
    for archivo, viejo, nuevo in cambios:
        ruta = os.path.join(destino, archivo)
        texto = open(ruta).read()
        if texto.count(viejo) != 1:
            sys.exit(f"mutante no aplica en {archivo}: {viejo[:60]!r}")
        open(ruta, "w").write(texto.replace(viejo, nuevo))

def correr(nombre, cambios):
    destino = os.path.join(AQUI, "copia-" + nombre)
    subprocess.run([ARMAR, destino, "18"], check=True)
    aplicar(destino, cambios)
    salida = os.path.join(AQUI, nombre + ".json")
    subprocess.run([os.path.join(AQUI, "..", "correr_oculta.sh"), destino, "18", salida], check=True)
    d = json.load(open(salida))
    malas = [f"{v['tipo'][:3]}:{k.split('::')[-1]}" for k, v in d.items() if not v["ok"]]
    shutil.rmtree(destino)
    return malas


for nombre, cambios in MUTANTES.items():
    malas = correr(nombre, cambios)
    print(f"{ {True: 'ATRAPADO', False: 'ESCAPA  '}[bool(malas)]} {nombre}: {malas}")
for nombre, cambios in ALTERNATIVAS.items():
    malas = correr("alt-" + nombre, cambios)
    print(f"{ {True: 'RECHAZA ', False: 'ACEPTA  '}[bool(malas)]} {nombre}: {malas}")
