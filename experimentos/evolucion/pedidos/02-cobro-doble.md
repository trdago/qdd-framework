# Le cobramos dos veces a un cliente

Un cliente reclamó un cargo doble. El POS se quedó sin respuesta, reintentó el pago con la misma clave (`--clave
pos-4471`) y quedaron dos pagos por el mismo monto en la misma factura. El banco devolvió uno, pero esto no puede volver
a pasar.

Si llega un pago con una clave que ya se usó, no se tiene que cobrar de nuevo: devolver el pago que ya existe. Si la
clave se repite con otro monto u otra factura, es un error (`ValueError`).
