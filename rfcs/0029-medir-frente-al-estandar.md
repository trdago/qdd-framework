# RFC 0029: medir QDD frente al estándar

**Estado:** aceptado (2026-12-07). El modo goal eligió diseñar sin gastar (2026-12-06); la persona lo aceptó al día
siguiente: «medámoslo contra Claude a secas, mismo modelo, todo igual». Nada corre ni gasta tokens hasta que apruebe la
fase 1 con su costo a la vista. Medido el mismo día con 3 vueltas sobre 20 tareas difíciles: QDD resuelve lo mismo (50 de
60) y cuesta 18 % más (ver Resultados).

**Origen:** la persona, 2026-12-06: «quiero saber si existe una forma estándar de medir los harness así como se miden
los LLM, una forma estándar para saber qué tan bien o qué tan mal estamos frente al resto».

## Resumen

Existe una forma estándar: se fija el modelo, se cambia solo el harness y se corren las mismas tareas de un benchmark
público, que decide con pruebas ocultas si cada tarea quedó resuelta. QDD no compite con Claude Code: va encima. Por eso
la comparación justa es **Claude Code solo** contra **Claude Code con QDD**, mismo modelo, mismo esfuerzo, mismas
tareas. Se informan las métricas estándar (% resuelto, costo, tiempo, fiabilidad) para que el número se pueda poner al
lado de los ranqueos públicos, y además tres métricas de calidad que son la promesa de QDD.

## Problema

- **Hoy no sabemos dónde estamos:** `qdd puertas informe` mide si las puertas funcionan dentro de QDD (corregido al
  primer reintento, falsos positivos, ms), pero no dice si una IA con QDD entrega mejor que una sin QDD.
- **`qdd benchmark` no sirve para compararse:** sus cuatro puntajes (contexto, entendimiento, mejoras, cumplimiento) los
  calcula QDD sobre sí mismo. Nadie más los usa, así que no hay contra qué poner el número.
- **El harness pesa tanto como el modelo:** con el mismo modelo, un estudio de 2026 midió 33,9 % con un harness y
  49,6 % con otro. Una mejora o un retroceso de QDD puede ser de ese tamaño y hoy no lo veríamos.

## Lo que se usa afuera

| Referente | Qué mide | Por qué importa aquí |
|---|---|---|
| SWE-bench Verified | Issues reales de GitHub; resuelto si pasan las pruebas del repositorio (las que fallaban y las que ya pasaban) | Separa «arregló» de «rompió otra cosa»: mide regresiones, que es la promesa de QDD |
| HAL (Holistic Agent Leaderboard, ICLR 2026) | Mismo mecanismo para todos, acierto y costo juntos; publica un subconjunto de 50 tareas de SWE-bench Verified | Su subconjunto y su forma de contar costo hacen el número comparable |
| Terminal-Bench | Tareas de terminal; su tabla tiene columna de harness (Claude Code, Codex, mini-SWE-agent…) | Es el ranqueo de harnesses más citado; sirve en una segunda vuelta |

## Diseño

**Brazos.** Dos, y nada más cambia entre ellos:

- **A, base:** Claude Code con el modelo y el esfuerzo de la corrida.
- **B, con QDD:** lo mismo, más QDD instalado en el contenedor de la tarea (`qdd init`, reglas, hooks, MCP y puertas),
  con la versión publicada que se está midiendo.

Mismo modelo, mismo esfuerzo, mismo límite de tiempo y de turnos, misma imagen de contenedor. Las tareas no tienen ficha
ni historia de QDD: el brazo B parte de un proyecto recién iniciado, que es el caso de alguien que recién adopta QDD.

**Tareas.** El subconjunto de 50 tareas de SWE-bench Verified que publica HAL. Si una tarea no levanta igual en los dos
brazos, sale de los dos y queda anotada.

**Repeticiones.** Cada tarea 3 veces por brazo. Se informa el % resuelto promedio y la fiabilidad: la fracción de tareas
resueltas en las 3 vueltas. Una diferencia entre brazos cuenta solo si supera el ruido entre vueltas del mismo brazo.

**Métricas estándar** (las mismas que publican los ranqueos):

- % resuelto: las pruebas ocultas que fallaban ahora pasan, y las que pasaban siguen pasando
- costo en USD por tarea, con tokens de entrada, salida y caché por separado
- tiempo de pared por tarea
- fiabilidad en 3 vueltas

**Métricas de calidad** (la promesa de QDD, medidas sobre el mismo diff, sin otra IA que opine):

- **regresiones:** pruebas que pasaban antes y ya no pasan, aunque la tarea cuente como no resuelta
- **pruebas agregadas:** si el diff trae pruebas nuevas que fallan sin el arreglo y pasan con él
- **legibilidad mecánica:** `else` agregados y tamaño del diff, contados por script

**Resultado.** Un informe en `.qdd/project/evidence/estandar/` con la fecha, la versión de QDD, el modelo, el esfuerzo,
las tareas que salieron y por qué, una tabla por brazo y la diferencia con su margen. El informe no dice «QDD es mejor»:
dice cuánto cambia cada métrica y si supera el ruido.

**Costo.** Antes de la corrida completa, una calibración de 2 tareas por brazo y 1 vuelta mide el costo real por tarea.
Con ese número, el pedido de la corrida completa muestra el total estimado (50 tareas × 2 brazos × 3 vueltas = 300
corridas) y un tope. Si el gasto llega al tope, la corrida se detiene y entrega lo medido.

**Contenedores.** Cada tarea corre en el contenedor que trae el benchmark, porque así se compara con el resto. Es una
evaluación, no desarrollo: la regla de Docker solo para la base de datos (docs/docker-en-desarrollo.md) no aplica.

## Lo que no se puede romper

- Nada corre ni gasta sin que una persona apruebe el pedido con el costo estimado a la vista. El modo goal no lo aprueba.
- Las pruebas ocultas deciden; ninguna IA califica si una tarea quedó bien.
- Los dos brazos usan la misma versión de todo salvo QDD; si algo difiere, el informe lo dice.
- Los contenedores no tocan el HOME, el keyring ni el QDD_HOME reales, y no ven los proyectos de la persona.
- El número se informa aunque deje mal a QDD.

## Alternativas

- **Solo `qdd puertas informe`:** mide las puertas por dentro, no frente al resto. Se mantiene, pero no contesta la
  pregunta.
- **Terminal-Bench primero:** su tabla ya compara harnesses, pero sus tareas son de terminal y no miden regresiones en
  un repositorio, que es donde QDD debería notarse. Queda para una segunda vuelta.
- **Un benchmark propio:** daría números que nadie más tiene; es lo que pasa hoy con `qdd benchmark`.
- **Las 500 tareas completas:** más precisa, pero una sola corrida de SWE-bench Verified ronda una mediana de 163 USD
  según HAL, y aquí serían 6. El subconjunto basta para saber si hay diferencia.

## Lo que no entra

- Comparar modelos entre sí: el modelo queda fijo.
- Antigravity u opencode con QDD: primero Claude Code, donde QDD está más completo.
- Subir el resultado a un ranqueo público: se decide después de ver el número.
- Retirar `qdd benchmark`: se decide cuando exista el informe nuevo.

## Fases

0. **Diseño** (este RFC): sin costo. Pasa a aceptado cuando lo decide una persona.
1. **Montaje y calibración:** un script levanta los dos brazos sobre 2 tareas, verifica que las pruebas ocultas deciden
   igual en los dos y mide el costo real por tarea. Pide aprobación con el costo de la calibración.
2. **Corrida completa:** 50 tareas × 2 brazos × 3 vueltas, con el total estimado y el tope en el pedido.
3. **Informe y decisión:** el informe en `evidence/estandar/` y, según lo que muestre, findings para lo que QDD empeore
   y una pregunta a la persona sobre publicarlo.

## Resultados

Mismo modelo (Opus 5.5) y esfuerzo («high») en los dos brazos, misma instrucción, mismo contenedor de pruebas, tope de
1 h y 10 USD por corrida. Brazo A: Claude Code sin plugins, hooks ni MCP del usuario. Brazo B: lo mismo más `qdd init`,
el MCP de QDD, sus hooks de git y el plugin. Deciden las pruebas ocultas de SWE-bench (`swebench` 5.0.2). Costo en USD
equivalente de API; a la persona le cuenta en su uso semanal.

**Calibración (2026-12-07):** astropy-12907 y django-11099, una vuelta. Las dos resueltas en ambos brazos con el mismo
parche en ~35 s; QDD costó 0,48 USD contra 0,35 (+36 %), con 2 turnos más por tarea para leer el contexto, escribir la
prueba primero y dejar un finding. 1 punto del uso semanal.

**Vuelta 1 sobre 20 difíciles (2026-12-07):** las 3 tareas de Verified estimadas en más de 4 h para una persona y 17
de las de 1 a 4 h, elegidas con semilla fija (`tmp/estandar/tareas-dificiles.txt`). El cambio del plan (20 difíciles en
vez de 50 del subconjunto de HAL) lo pidió la calibración: con tareas fáciles los dos brazos empatan y solo se ve el costo.

| | Claude Code solo | Claude Code con QDD |
|---|---|---|
| Resueltas | 17 de 20 (85 %) | 16 de 20 (80 %) |
| Costo total | 11,38 USD | 13,11 USD (+15 %) |
| Tiempo total | 70 min | 76 min (+8 %) |
| Turnos | 317 | 365 (+15 %) |
| Agregó pruebas | 20 de 20 | 20 de 20 |
| Con regresiones | 0 | 1 |
| `else` agregados | 12 | 7 (−42 %) |

Las dos fallaron las mismas 3 (xarray-6992, pytest-10356, sympy-18199). La única diferencia es sphinx-8548: con QDD
el arreglo fue más estrecho, dejó una prueba oculta sin pasar y rompió `test_instance_variable`. Con una vuelta, una
tarea de diferencia no separa un efecto de QDD del azar del modelo. Toda la vuelta gastó 1 punto del uso semanal, muy
por debajo de lo estimado (10 a 20 %).

**Vuelta 2, mismas 20 (2026-12-07):**

| | Claude Code solo | Claude Code con QDD |
|---|---|---|
| Resueltas | 15 de 20 (75 %) | 17 de 20 (85 %) |
| Costo total | 10,52 USD | 13,00 USD (+24 %) |
| Tiempo total | 59 min | 62 min (+5 %) |
| Turnos | 311 | 377 (+21 %) |
| Agregó pruebas | 20 de 20 | 20 de 20 |
| Con regresiones | 1 | 0 |
| `else` agregados | 13 | 8 (−38 %) |

El resultado se dio vuelta. Las dos fallaron xarray-6992 y sympy-18199, como en la vuelta 1. Tres tareas cambiaron
entre vueltas, y ninguna en la misma dirección:

- **sphinx-8548:** la vuelta 1 la perdió QDD con la regresión en `test_instance_variable`; en la vuelta 2 la perdió
  Claude solo con **la misma regresión**, y QDD la resolvió. El arreglo estrecho que rompe esa prueba lo escribe
  cualquiera de los dos: es el azar del modelo, no QDD.
- **pytest-10356:** falló en los dos brazos en la vuelta 1; en la 2 la resolvió QDD.
- **sympy-13852:** la resolvieron los dos en la vuelta 1 y la fallaron los dos en la 2.

**Vuelta 3, mismas 20 (2026-12-07):** la persona la confirmó en el panel después de que el modo goal de otra sesión la
cancelara.

| | Claude Code solo | Claude Code con QDD |
|---|---|---|
| Resueltas | 18 de 20 (90 %) | 17 de 20 (85 %) |
| Costo total | 11,13 USD | 12,93 USD (+16 %) |
| Tiempo total | 72 min | 71 min (−1 %) |
| Turnos | 309 | 371 (+20 %) |
| Agregó pruebas | 20 de 20 | 20 de 20 |
| Con regresiones | 0 | 0 |
| `else` agregados | 9 | 9 |

pytest-10356 cambió de brazo otra vez: ahora la resolvió Claude solo y QDD no. sphinx-8548 y sympy-13852 las
resolvieron los dos.

**Las tres vueltas juntas (60 intentos por brazo):**

| | Claude Code solo | Claude Code con QDD |
|---|---|---|
| Resueltas | 50 de 60 (83 %) | 50 de 60 (83 %) |
| Resueltas en las 3 vueltas | 15 de 20 | 15 de 20 |
| Costo total | 33,03 USD | 39,04 USD (+18 %) |
| Tiempo total | 201 min | 208 min (+3 %) |
| Turnos | 937 | 1113 (+19 %) |
| Con regresiones | 1 | 1 |
| `else` agregados | 34 | 24 (−29 %) |

De las 20 tareas, 17 dieron siempre lo mismo en los dos brazos: 15 resueltas siempre y 2 falladas siempre
(xarray-6992 y sympy-18199). Las otras 3 cambian de una vuelta a otra sin seguir al brazo: pytest-10356 la resolvió
cada brazo una vez, en vueltas distintas. sphinx-8548 la perdió cada brazo una vez, con la misma regresión. sympy-13852
la fallaron los dos en la misma vuelta.

**Conclusión:** en tareas sueltas y difíciles de SWE-bench Verified, con el mismo modelo y el mismo esfuerzo, Claude
Code con QDD resuelve lo mismo que Claude Code solo (50 de 60 los dos, y las mismas 15 tareas en las 3 vueltas). Cuesta
18 % más y usa 19 % más turnos, que se van en leer el contexto, escribir la prueba primero y dejar el finding. Agrega
29 % menos `else`. Las regresiones fueron una por brazo, en la misma tarea y la misma prueba: azar del modelo, no QDD.
Las tres vueltas gastaron cerca de 9 puntos del uso semanal, compartidos con otras sesiones de esos días.

SWE-bench solo dice si una tarea suelta pasa sus pruebas ocultas. No mide lo que QDD promete: pruebas que quedan,
findings y no romper lo anterior a lo largo de muchas tareas sobre el mismo proyecto. Para eso sigue el RFC 0030.

## Fuentes

- Survey de diseño de agentes y harnesses, 2026: <https://arxiv.org/pdf/2606.20683>
- HAL, Holistic Agent Leaderboard (ICLR 2026): <https://arxiv.org/abs/2510.11977>, <https://hal.cs.princeton.edu/>
- Terminal-Bench, tabla con harness: <https://snorkel.ai/leaderboard/terminal-bench/>
