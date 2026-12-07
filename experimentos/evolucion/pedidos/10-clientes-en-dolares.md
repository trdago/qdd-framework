# Clientes que pagan en dólares

Empezamos a venderle a clientes de afuera, en dólares.

```python
t.crear_cliente("Acme", "pagos@acme.com", moneda="USD")      # por omisión "CLP"
```

y `cliente-nuevo NOMBRE EMAIL --moneda USD`.

Las facturas de un cliente en dólares van en dólares: los precios de las líneas en centavos de dólar y `totales` en
centavos de dólar. Son exportaciones, así que no llevan IVA (`iva: 0`). En `ver`, los montos en dólares se muestran como
`US$1,234.56`. `totales(...)` agrega la clave `moneda`.
