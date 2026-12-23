# Notas en las facturas

Ventas quiere anotar algo en una factura, como «entregar en bodega». Otros sistemas reciben el objeto factura y quieren
anotarla y guardarla sin tener que pasar por la tienda:

```python
f = t.factura(factura_id)
f.nota = "Entregar en bodega"
f.guardar()
```

La nota se guarda con la factura: al reabrir la tienda sigue ahí. Una factura sin nota tiene `nota == ""`, también las
de datos guardados antes. Cualquier factura se puede anotar, esté en borrador, emitida o anulada.

Y en la CLI: `python -m cobros --datos D nota FACTURA_ID TEXTO`. `ver` muestra la nota, si la hay, en una línea que
empieza con `Nota: `.
