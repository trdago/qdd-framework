# Despachos

Bodega necesita saber qué puede despachar.

```python
t.despachar(factura_id)
t.por_despachar()          # facturas que se pueden despachar y aún no se despachan, la más antigua primero
```

y `python -m cobros --datos D despachar FACTURA` y `python -m cobros --datos D por-despachar`.

`por-despachar` imprime una línea por factura, que empieza con su id. Se despacha cualquier factura emitida, tenga o no
productos, pero solo si ya no debe nada, y una sola vez (si no, es un `ValueError`).
