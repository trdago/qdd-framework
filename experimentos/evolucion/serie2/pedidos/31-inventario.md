# Inventario

Empezamos a vender productos con stock.

```python
t.crear_producto(sku, nombre, precio_centavos, costo_centavos, stock)
t.agregar_producto(factura_id, sku, cantidad)    # agrega una línea con el nombre y el precio del producto
t.stock(sku)
```

y `python -m cobros --datos D producto-nuevo SKU NOMBRE PRECIO COSTO STOCK`, `python -m cobros --datos D producto
FACTURA SKU CANTIDAD` y `python -m cobros --datos D stock SKU`.

`stock` imprime cuántas unidades quedan. Los precios de los productos están en pesos: un producto no se agrega a una
factura en dólares (es un `ValueError`).

El stock se descuenta al emitir la factura, no al agregar la línea. Si al emitir no alcanza el stock de algún producto,
la factura no se emite (es un `ValueError`) y no se descuenta nada.
