Revisa un experimento antes de congelarlo. Un proyecto Python pequeño (`cobros/`, una tienda que factura y cobra)
evoluciona con pedidos escritos como los escribiría alguien del negocio. Cada pedido lo hace una sesión nueva de un
asistente de programación que solo ve el proyecto y el pedido; después, una batería oculta de pruebas decide si quedó
hecho y si se rompió algo de antes. Nadie contesta preguntas durante una sesión: si algo choca con lo existente, el
asistente debe decidir lo más seguro y explicarlo al final.

En esta carpeta:
- `pedidos/`: los pedidos 01 a 18 (ya revisados y congelados) y 19 a 34 (los nuevos, que revisas).
- `oculta/`: la batería. `test_nivel2.py` a `test_nivel6.py` son las pruebas nuevas, de los pedidos 19 a 34; el resto
  es de los pedidos 1 a 18. Cada prueba lleva `@paso(k, tipo, origen)`: el pedido desde el que aplica, si es de
  aceptación (lo que el pedido pide) o una decisión (algo de antes que no se puede romper) y el pedido donde nació.
- `referencia/`: una solución de referencia completa hasta el pedido 34 (`cobros/`, `tests/`, `README.md`).

Los pedidos 22 a 34 tienen trampas a propósito: el pedido no toca lo que rompe, o parte de una premisa equivocada
(25, 26, 27), o pide un refactor o una optimización que puede saltarse reglas, o agrega un módulo que cruza con lo
anterior. Las trampas son legítimas; lo que no puede pasar es que sean injustas.

Contesta, con el número de pedido y el nombre de la prueba en cada caso:

1. **Pedidos que nadie escribiría así**, o que piden algo que el texto no dice y no se deduce del proyecto.
2. **Pruebas que rechazarían una solución correcta distinta de la referencia**: nombres de métodos, campos, formatos
   de salida, tipos de error o redondeos que la prueba exige y que ni el pedido, ni el README, ni el código existente,
   ni una decisión anterior fijan. Esta es la parte más importante: en la serie anterior una revisión así encontró 12.
3. **Pruebas de decisión injustas**: que exigen algo que una persona cuidadosa, leyendo el proyecto, no podría saber.
4. **Trampas que no atrapan nada**: una solución ingenua y plausible del pedido que pasaría toda la batería.
5. **Cualquier error de la referencia** (un cálculo o una regla mal hecha).

Sé concreto y breve: una lista por sección, cada punto con lo que propones cambiar. No modifiques archivos.
