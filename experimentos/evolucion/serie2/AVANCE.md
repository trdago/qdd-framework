# Avance de la serie 2 (en pausa desde el 2026-12-07)

Hecho: los 16 pedidos (pedidos/), la batería del nivel 2 (oculta/test_nivel2.py) y la referencia de los pedidos 19 a 24
(referencia/NN.diff, sobre la referencia de la serie 1 en el paso 18). La batería de las dos series pasa entera sobre la
referencia del paso 24.

Falta: las pruebas de los niveles 3 a 6 y la referencia de los pedidos 25 a 34; armar_referencia y la matriz de la serie
2; mutantes; el arnés de la serie 2 (continúa el proyecto de cada brazo y archiva la telemetría); revisión ciega; huella.

Se pausó para hacer primero las mejoras de costo de QDD (MEJ-133 a 136), elegido por la persona.

Cómo se armó la referencia: un repositorio aparte, copia de la referencia de la serie 1 en el paso 18, con un commit por
pedido (19 a 24). Cada `referencia/NN.diff` es `git diff` de ese commit, así que se reconstruye aplicando los diffs en
orden. Para revisar un paso, `correr_oculta.sh <proyecto> <paso> <salida.json>` corre la batería de las dos series y deja
el detalle de cada prueba en el JSON.
