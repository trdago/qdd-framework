# El listado de marzo sale distinto en el servidor y en mi notebook

Con los mismos datos, `listar --desde 2026-03-01 --hasta 2026-03-31` da facturas distintas en el servidor (que corre en
UTC) y en mi notebook (hora de Chile). Una factura creada en la noche del 31 aparece en marzo en un lado y en abril en el
otro. Además, en `datos.json` las fechas no dicen en qué zona horaria están.

Queremos que una fecha signifique lo mismo en cualquier máquina: guardarlas en UTC, con la zona escrita, y que los filtros
por día se entiendan en UTC.
