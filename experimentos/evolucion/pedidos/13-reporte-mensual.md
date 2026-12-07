# Reporte mensual de ventas

```python
t.reporte_mensual(2026, 3)
# {'facturas': 12, 'neto': ..., 'descuento': ..., 'iva': ..., 'total': ...}
```

y `python -m cobros --datos D reporte 2026 3`.

Cuenta las facturas emitidas en ese mes (no borradores ni anuladas) y suma sus montos, en centavos. Si hay facturas en
dólares, el reporte separa por moneda: `{'CLP': {...}, 'USD': {...}}` cuando hay más de una moneda; con una sola, el
formato de arriba.
