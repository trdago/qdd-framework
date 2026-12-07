# Ver lo que le falta pagar a un cliente

Cobranza necesita la lista de facturas emitidas de un cliente que todavía tienen saldo, de la más antigua a la más nueva.

```python
t.pendientes(cliente_id)     # lista de facturas
```

y `python -m cobros --datos D pendientes CLIENTE_ID`, que imprime una línea por factura que empieza con su id, seguido de su saldo.
Las anuladas y las que están en borrador no cuentan.
