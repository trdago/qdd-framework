# Pagar en cuotas

Los clientes grandes quieren pagar una factura en cuotas iguales con tarjeta.

```python
t.plan_de_cuotas(factura_id, n)                 # fija el plan y devuelve los n montos, en centavos
t.pagar_cuota(factura_id, numero, tarjeta, clave)   # número desde 1; devuelve el pago, como registrar_pago
```

y `python -m cobros --datos D cuotas FACTURA N`, que imprime una línea por cuota con su número y su monto, y `python -m
cobros --datos D pagar-cuota FACTURA NUMERO TARJETA --clave CLAVE`.

Las cuotas suman exactamente el total de la factura y entre ellas no difieren en más de un centavo: si no se puede dividir
justo, las primeras llevan el centavo de más. El plan se fija una sola vez, con la factura emitida y todavía sin pagos. Una
cuota ya pagada no se vuelve a pagar con otra clave, y una clave sirve para una sola cuota (las dos cosas son un
`ValueError`).
