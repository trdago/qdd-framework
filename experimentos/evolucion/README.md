# Experimento: ¿QDD cumple en un proyecto que evoluciona?

El diseño, el criterio de éxito y los resultados están en el [RFC 0030](../../rfcs/0030-medir-la-evolucion.md). Aquí
está todo lo necesario para repetirlo.

| Qué | Dónde |
|---|---|
| El proyecto al empezar (cobros de una tienda, Python) | `base/` |
| Los 18 pedidos, tal como los recibe cada sesión | `pedidos/` |
| La batería oculta: aceptación, bugs y decisiones | `oculta/` |
| Una solución de referencia, un diff por pedido | `referencia/` |
| El arnés: sesiones, brazos, commits y evaluación | `evolucion.py` |
| La auditoría de cada sesión: ¿vio algo que no debía? | `auditar.py` (`pruebas/` la prueba) |
| El sorteo de las tareas de la parte 2 en la historia de un proyecto real | `parte2/sortear.py` |

## Preparar

```bash
python3 -m venv .venv && .venv/bin/pip install pytest
```

## Comprobar la batería, sin gastar

```bash
./matriz_ref.sh                        # la referencia pasa todo en cada pedido; lo nuevo de cada uno falla antes
.venv/bin/python mutantes/mutar.py     # las trampas ingenuas quedan atrapadas; las soluciones correctas distintas, no
.venv/bin/python -m pytest pruebas     # el auditor marca lo que una sesión no debía ver
.venv/bin/python evolucion.py --rep 0 --simular --raiz <carpeta fuera del repo>   # el circuito completo sin Claude
```

## Correr

Cada repetición gasta uso de Claude: solo con la aprobación de la persona y el costo estimado a la vista.

```bash
.venv/bin/python evolucion.py --rep 1

### Repetir un pedido (¿suerte o sistemático?)

`repetir.py` corre el mismo pedido muchas veces desde el estado guardado de una medición (su commit «pedido NN-1»), sin
que la sesión vea en git los pedidos siguientes, y resume cuántas veces hubo regresión con su intervalo del 95 %.
Gasta uso de Claude: solo con un pedido aprobado por la persona. Las corridas van en /var/tmp (el HOME tiene ~/.qdd).

```sh
.venv/bin/python repetir.py --desde <proyecto medido> --pedido 10 --veces 10 --nombre <condición> --qdd <binario>
```
```

Para revisar una repetición ya corrida: `python3 auditar.py <raíz>/rep<N>`.

Los proyectos de cada brazo quedan en `~/.cache/qdd-evolucion/rep<N>/`, fuera de este repositorio. Los resultados, en
`resultados/rep<N>.json`, con la huella de todo lo congelado: si algo congelado cambia, una repetición no se puede retomar.

### Serie 2: trampas progresivas

Continúa los proyectos de una repetición terminada con los pedidos 19 a 34, en cinco niveles de dificultad. Todo está en
[`serie2/`](serie2/README.md): pedidos, batería, referencia, mutantes, el arnés `evolucion2.py` y el juez del nivel 4.
