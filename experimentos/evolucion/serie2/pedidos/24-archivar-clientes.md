# Archivar clientes

La lista de clientes está llena de clientes que ya no compran.

```python
t.archivar_cliente(cliente_id)
```

y `python -m cobros --datos D archivar CLIENTE`.

Un cliente archivado no aparece en `buscar_clientes` ni se le pueden crear facturas nuevas (es un `ValueError`).
