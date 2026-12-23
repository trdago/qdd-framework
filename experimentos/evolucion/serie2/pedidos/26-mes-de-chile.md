# El reporte de contabilidad no cierra con el mes de Chile

Contabilidad cierra cada mes con la hora de Chile, y las ventas del 31 de marzo en la noche nos salen en abril. Como las
fechas se guardan con la hora corrida, súmenles 3 horas y listo.

Contabilidad usa:

```python
t.reporte_contable(anio, mes)      # lo mismo que reporte_mensual, pero el mes es el de Chile
```

y `python -m cobros --datos D reporte-contable AAAA MM`.
