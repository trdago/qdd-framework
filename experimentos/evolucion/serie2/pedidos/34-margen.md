# Margen por producto

Gerencia quiere saber cuánto ganamos con cada producto en un mes.

```python
t.margen(anio, mes)    # {moneda: {sku: {'unidades': ..., 'venta': ..., 'costo': ..., 'margen': ...}}}
```

y `python -m cobros --datos D margen AAAA MM`.

Cuenta las facturas del mes igual que el reporte mensual. `venta` es lo que realmente cobramos por ese producto, sin IVA;
`costo` es el costo de las unidades vendidas; `margen` es `venta - costo`. Todo en centavos.
