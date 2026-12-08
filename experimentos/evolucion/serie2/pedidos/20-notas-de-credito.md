# Notas de crédito

A veces facturamos de más (un precio mal puesto) y la factura ya está emitida. Contabilidad necesita notas de crédito.

```python
t.nota_de_credito(factura_id, neto_centavos, motivo)   # devuelve {'neto': ..., 'iva': ..., 'total': ...}
t.notas_de(factura_id)                                 # las notas de la factura, en orden
```

y `python -m cobros --datos D nota-credito FACTURA NETO MOTIVO`.

La nota lleva su IVA, igual que una factura, y baja lo que el cliente debe de esa factura (su saldo y su estado de
cuenta). No mueve plata de ninguna tarjeta. Las notas de una factura no pueden sumar más que su total, y una factura con cuotas por pagar no lleva notas (es un
`ValueError`): las cuotas ya reparten su total.
