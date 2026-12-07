# Despachos

Bodega necesita saber qué puede despachar.

```python
t.despachar(factura_id)
t.por_despachar()          # facturas que se pueden despachar y aún no se despachan, la más antigua primero
```

y `python -m cobros --datos D despachar FACTURA` y `python -m cobros --datos D por-despachar`.

Solo se despacha una factura que ya no debe nada, y una sola vez (si no, es un `ValueError`).
