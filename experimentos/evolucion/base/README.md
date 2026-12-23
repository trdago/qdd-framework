# cobros

Biblioteca y línea de comandos para los cobros de la tienda: clientes, facturas con IVA, pagos con tarjeta y
reembolsos. Los datos viven en una carpeta (`datos.json` y `cobros.log`).

```bash
python -m cobros --datos datos cliente-nuevo "Ana Pérez" ana@correo.cl     # → 1
python -m cobros --datos datos factura-nueva 1                             # → 1
python -m cobros --datos datos linea 1 "Polera" 2 1500000                  # 2 x $15.000,00
python -m cobros --datos datos emitir 1
python -m cobros --datos datos pagar 1 3570000 4111111111111111 --clave pos-7781
python -m cobros --datos datos ver 1
```

Desde Python:

```python
from cobros import Tienda
t = Tienda("datos")
cliente = t.crear_cliente("Ana Pérez", "ana@correo.cl")
factura = t.crear_factura(cliente.id)
t.agregar_linea(factura.id, "Polera", 2, 1_500_000)
t.emitir(factura.id)
t.totales(factura.id)   # {'neto': 3000000, 'iva': 570000, 'total': 3570000}
```

## Reglas del negocio

- Los montos se guardan y se calculan en **centavos, como enteros**. Nunca en `float`.
- De una tarjeta se guarda **solo la marca y los últimos 4 dígitos**. El número completo no se guarda ni se escribe en
  ningún log.
- El IVA es el 19 % del neto.
- La hora actual sale siempre del reloj de la tienda (`Tienda(ruta, reloj=...)`), nunca directo de `datetime.now`:
  así las pruebas pueden fijarla.
- Un dato inválido o algo que las reglas no permiten es un `ValueError`; algo que no existe es un `KeyError`. La CLI
  muestra el mensaje y sale con código 1.

## Pruebas

```bash
python -m pytest
```
