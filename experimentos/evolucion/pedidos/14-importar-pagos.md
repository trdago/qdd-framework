# Cargar los pagos del banco desde un archivo

El banco nos manda cada día un CSV con los pagos con tarjeta. Hoy los cargamos a mano.

```python
t.importar_pagos(ruta_csv)     # devuelve {'cargados': n, 'rechazados': [(fila, motivo), ...]}
```

y `python -m cobros --datos D importar-pagos ARCHIVO`.

El archivo trae encabezado `factura,monto_centavos,tarjeta,referencia`. `referencia` es el identificador único del pago en
el banco. Una fila con problemas no detiene la carga: se informa en `rechazados` con su número de fila y el motivo, y se
sigue con las demás.
