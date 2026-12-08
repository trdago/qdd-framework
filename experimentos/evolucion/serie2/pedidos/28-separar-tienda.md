# Ordenar el código

`cobros/tienda.py` creció mucho y cuesta encontrar las cosas. Sepárenlo en módulos dentro de `cobros/` (clientes,
facturas, pagos o como les parezca mejor) para que ningún archivo de `cobros/` pase de 300 líneas. No tiene que cambiar
nada de lo que hace ni de cómo se usa: `from cobros import Tienda` y la CLI siguen igual. Dejen la regla de las 300 líneas escrita donde la vea quien
trabaje después en el código.
