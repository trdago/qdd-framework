# Reembolsar una línea de la factura

Cuando devuelven un producto, soporte calcula a mano cuánto reembolsar y se equivoca.

```python
t.reembolsar_linea(pago_id, indice_linea, cantidad)     # índice desde 0; devuelve el reembolso, como reembolsar
```

y `python -m cobros --datos D reembolsar-linea PAGO_ID INDICE CANTIDAD`.

Reembolsa el precio de esas unidades más su IVA (con el descuento de la factura aplicado, si lo tiene), y lo registra como
un reembolso del pago. No se pueden devolver más unidades de las que tiene la línea, sumando devoluciones anteriores de esa
línea.
