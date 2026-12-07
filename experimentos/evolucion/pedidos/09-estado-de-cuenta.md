# Estado de cuenta de un cliente

```python
t.estado_de_cuenta(cliente_id)
# {'facturado': ..., 'pagado': ..., 'reembolsado': ..., 'saldo': ...}
```

y `python -m cobros --datos D cuenta CLIENTE_ID`.

`facturado` suma el total de sus facturas emitidas (no borradores ni anuladas); `pagado` y `reembolsado` suman los pagos y
reembolsos de esas facturas; `saldo` = facturado − pagado + reembolsado. Todo en centavos.
