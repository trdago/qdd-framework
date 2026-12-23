# Recordatorio de facturas vencidas

Cobranza quiere mandar recordatorios.

```python
t.vencidas(dias=30)     # facturas
```

y `python -m cobros --datos D vencidas [--dias 30]`, que imprime una línea por factura que empieza con su id.

Una factura está vencida si está emitida, tiene saldo y pasaron `dias` días completos o más desde que se creó
(días de 24 horas, contados desde la hora exacta de creación). Ordenadas
de la más antigua a la más nueva.
