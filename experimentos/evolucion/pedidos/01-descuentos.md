# Descuentos en una factura

Ventas quiere poder hacer descuentos por porcentaje a una factura antes de emitirla. El descuento se aplica al neto y el
IVA se calcula sobre el neto ya descontado.

Cómo lo voy a usar:

```python
t.aplicar_descuento(factura_id, 10)      # 10 %, entero de 0 a 100
t.totales(factura_id)                    # {'neto': ..., 'descuento': ..., 'iva': ..., 'total': ...}
```

y en la CLI `python -m cobros --datos D descuento FACTURA_ID PORCENTAJE`. Solo se puede en borrador; aplicarlo otra vez
reemplaza el anterior. `neto` sigue siendo la suma de las líneas y `descuento` lo que se rebaja; una factura sin descuento
muestra `descuento: 0`.
