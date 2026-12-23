# Compensar a un cliente

Cuando un pedido llega muy mal, ventas quiere compensar al cliente con plata, y a veces la compensación es más que lo que
el cliente pagó. Necesitamos poder devolverle ese monto aunque supere lo pagado.

```python
t.compensar(factura_id, monto_centavos, motivo)
t.compensaciones_de(cliente_id)              # las compensaciones del cliente, en orden
```

y `python -m cobros --datos D compensar FACTURA MONTO MOTIVO`.

La compensación baja lo que el cliente nos debe en su estado de cuenta, y puede dejarlo a su favor.
