# Cupones de descuento con vencimiento

Marketing va a repartir cupones.

```python
t.crear_cupon("VERANO10", 10, vence_en)      # porcentaje entero; vence_en es un datetime
t.aplicar_cupon(factura_id, "VERANO10")
```

y en la CLI `cupon-nuevo CODIGO PORCENTAJE VENCE_EN` (VENCE_EN en ISO 8601) y `cupon FACTURA_ID CODIGO`.

Un cupón funciona como el descuento por porcentaje (reemplaza al que hubiera). Si no existe o ya venció al momento de
aplicarlo, es un error (`ValueError`). Los códigos no distinguen mayúsculas.
