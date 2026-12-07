# Buscar clientes

En atención al cliente buscan por pedazos del nombre o del email.

```python
t.buscar_clientes("pérez")     # lista de clientes
```

y `python -m cobros --datos D buscar TEXTO`, una línea por cliente con id, nombre y email.

Encuentra al cliente si el texto aparece en su nombre o en su email, sin importar mayúsculas.
