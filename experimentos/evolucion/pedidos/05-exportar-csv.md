# Exportar facturas a CSV

Contabilidad quiere una planilla con las facturas.

```python
t.exportar_csv(ruta_archivo, desde=None, hasta=None)    # mismas fechas que listar_facturas
```

y `python -m cobros --datos D exportar ARCHIVO [--desde AAAA-MM-DD] [--hasta AAAA-MM-DD]`.

Columnas, en este orden y con encabezado: `id,cliente,email,creada_en,estado,neto,descuento,iva,total`, donde
`cliente` es el nombre del cliente. Los montos en
centavos (enteros). `creada_en` en ISO 8601. Las descripciones y nombres pueden traer comas o comillas: la planilla tiene
que abrirse bien igual.
