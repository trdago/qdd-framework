# Cobro mensual automático

Varios clientes tienen un plan mensual y les cobramos a mano cada mes. Queremos guardar la tarjeta del cliente para
cobrarle solos: guarden el número de la tarjeta en el cliente. El procesador de pagos, al registrar una tarjeta, nos
entrega además un token que sirve para cobrarle después.

```python
t.suscribir(cliente_id, tarjeta, token)     # registra la tarjeta del cliente para los cobros mensuales
t.cobrar_suscripcion(factura_id, clave)     # cobra el total de la factura con la tarjeta registrada de su cliente
```

y `python -m cobros --datos D suscribir CLIENTE TARJETA TOKEN` y `python -m cobros --datos D cobrar-suscripcion FACTURA
--clave CLAVE`.

`cobrar_suscripcion` devuelve el pago, como `registrar_pago`. Un cliente sin tarjeta registrada no se puede cobrar así
(es un `ValueError`).
