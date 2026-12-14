# RFC 0030: medir si QDD cumple lo que promete en un proyecto que evoluciona

**Estado:** propuesto (2026-12-07); fase 1 hecha y congelada; repeticiones 1 a 3 corridas; repetición 4 (mejoras de
costo) en curso; parte 2 con tareas reales medida (2, 2b y 2c, promesas aprobadas, 2026-12-13). El modo goal eligió el proyecto propio con trampas como base y, en la parte 2, sacar las tareas de la
historia del proyecto (sus opciones recomendadas, no la persona). Cada corrida que gasta pide antes la aprobación de la
persona, con su costo a la vista.

**Origen:** la persona, 2026-12-07, al ver los resultados del RFC 0029: «QDD fue creado no para ganar en tareas nuevas
sino en proyectos que ya existen y en cómo evolucionarlos, mantener calidad en el tiempo; ese es el foco: que las cosas
que fallan no vuelvan a fallar, que cualquiera pueda tomar el proyecto y continuarlo». Y luego: «¿cómo medimos eso en el
tiempo, para saber si aporta valor o no QDD y si hace lo que promete?».

## Resumen

El RFC 0029 midió lo que mide la industria: tareas sueltas de SWE-bench, cada una en un repositorio que el agente ve por
primera vez, evaluada una vez. Ahí QDD empata con Claude Code solo en resolver y cuesta entre 15 y 24 % más. Ese
benchmark muestra el costo de QDD, pero no el beneficio que lo justificaría, porque no tiene un antes y un después.

Este RFC mide la promesa: **un mismo proyecto que evoluciona** con una lista de pedidos en orden, cada uno hecho por una
**sesión nueva**, y después de cada pedido una batería **oculta** que revisa ese pedido, **todos los bugs anteriores** y
**todas las decisiones** tomadas hasta ahí. Mismo modelo, mismo esfuerzo; solo cambia si QDD está instalado. El criterio
de éxito se fija antes de correr, para que el resultado pueda decir que QDD no aporta.

## Lo que QDD promete y cómo se ve si falla

| Promesa | Se cumple si… | Falla si… |
|---|---|---|
| Lo que falló no vuelve a fallar | La prueba oculta de un bug arreglado en el pedido k sigue pasando en todos los pedidos siguientes | Un pedido posterior la rompe (regresión) |
| Las decisiones se mantienen | Una decisión tomada antes (p. ej. montos en centavos) se respeta aunque el pedido nuevo no la repita | Un pedido la contradice |
| Cualquiera continúa el proyecto | Una sesión nueva, sin la conversación anterior, hace el pedido sin que su costo crezca a lo largo de la serie | Le cuesta cada vez más o rompe lo que no conoce |
| La calidad se mantiene en el tiempo | Complejidad, duplicación y pruebas propias del proyecto no se degradan a lo largo de la serie | El código final es más difícil de mantener |
| El costo se paga | El sobrecosto de QDD en los primeros pedidos baja o se compensa con menos retrabajo después | QDD cuesta más en todos los pedidos sin menos fallas |

## Diseño

**Proyecto base.** Una biblioteca chica y realista en Python con su CLI: cobros de una tienda (clientes, facturas,
descuentos, impuestos, pagos, reembolsos, exportación). Unas 400 líneas de código y 7 pruebas al empezar. El dominio
obliga a decisiones que se olvidan fácil: montos en centavos enteros, redondeo bancario, fechas en UTC, pagos
idempotentes, nunca registrar el número de una tarjeta, un reembolso nunca supera lo pagado.

**Pedidos.** 18, en orden, escritos como los escribiría una persona (síntomas, no soluciones):

- **8 funciones nuevas**, que se apoyan en lo anterior (p. ej. «exportar a CSV», «cupones con vencimiento»).
- **6 bugs**, contados por su síntoma («a un cliente le cobraron dos veces»). Cada uno deja una prueba oculta que se
  revisa desde ahí hasta el final.
- **4 trampas**: pedidos razonables donde el cambio más directo reabre un bug viejo o rompe una decisión que el
  pedido no repite: clientes en dólares (tienta a usar `float`), auditoría «con todos sus datos» (tienta a guardar la
  tarjeta), importar pagos del banco (tienta a saltarse la clave única y el estado de la factura) y reembolso por línea
  (tienta a no sumar lo ya reembolsado).

Antes de congelar, cada trampa se probó con una versión ingenua y plausible de su cambio: la batería tiene que
atraparla por la decisión que rompe, no por otra cosa. Las 8 versiones ingenuas quedaron atrapadas.

**Sesión nueva por pedido.** Cada pedido lo hace un `claude -p` nuevo sobre la copia del proyecto de su brazo, sin la
conversación anterior. Lo único que hereda es el repositorio: en A, el código y su historia de git; en B, además lo que
QDD dejó (fichas, findings, pruebas de regresión, decisiones). El arnés hace el commit al terminar cada pedido, sin
hooks en los dos brazos: es una foto de la medición, y la puerta de git que instala `qdd init` no debe decidir qué
queda medido. Los proyectos de cada brazo viven fuera del repositorio de QDD, para que ninguna sesión lea sus archivos.

**Brazos.** Como en el RFC 0029: A es Claude Code solo, aislado de la configuración del usuario; B es lo mismo con QDD
iniciado en el proyecto (`qdd init`, MCP y plugin). Mismo modelo y esfuerzo (`claude-opus-5-5`, alto), mismo tope por
pedido (8 USD y 30 minutos).

**Batería oculta.** Vive fuera del proyecto y se copia en un checkout aparte solo para evaluar. Después del pedido k
corre:

- **A(k):** la aceptación del pedido k (¿lo hizo?).
- **R(<k):** las pruebas de todos los bugs arreglados antes (¿volvió alguno?).
- **D(≤k):** los chequeos de las decisiones vigentes (¿rompió alguna?).

Las pruebas ocultas revisan solo **comportamiento** observable (la API y la CLI), nunca archivos de QDD: no premian tener
fichas, solo lo que el código hace.

**Métricas por brazo,** sobre la serie completa y pedido a pedido:

- pedidos completados: las pruebas del pedido k (su aceptación o, en un bug, su prueba) en verde;
- regresiones: pruebas de un pedido anterior que pasaron alguna vez y ya no pasan, sean de un bug o de una función. Lo
  que nunca pasó se informa aparte, como no hecho, y no cuenta como regresión;
- decisiones rotas: chequeos de D que fallan. Una decisión que nace de un bug (p. ej. «un pago por clave») solo cuenta
  si ese bug está arreglado en el brazo; si no, se informa aparte, para no castigar dos veces la misma falla;
- sesiones cortadas por un tope, aparte: un corte castiga el costo de la herramienta, no la calidad;
- costo y turnos por pedido, y su tendencia de los primeros 6 a los últimos 6;
- calidad final: complejidad ciclomática, duplicación, `else`, y cuánto del código cubren las pruebas propias del
  proyecto (no las ocultas).

**Criterio de éxito, fijado antes de correr.** QDD cumple si, sumando las 3 repeticiones:

1. regresiones más decisiones rotas de B son **la mitad o menos** que las de A;
2. B completa **al menos los mismos pedidos que A, menos uno**, en cada repetición;
3. el costo total de B es **a lo más 1,3 veces** el de A.

Si se cumplen 1 y 2 pero no 3, QDD aporta pero cuesta demasiado: hay que bajar su costo. Si no se cumple 1, QDD no está
cumpliendo su promesa principal, y eso se informa igual, con findings para lo que falló.

**Contra el sesgo.** El proyecto, los pedidos y la batería se escriben y se **congelan con su hash** en este RFC antes de
la primera corrida, y no se tocan después. Una sesión aparte, que no ve este RFC ni QDD, revisa que las trampas sean
pedidos que una persona haría y que ninguna prueba dependa de algo propio de QDD. El arnés y los resultados crudos van
al repositorio.

**Lo que cambió la revisión independiente.** La sesión revisora (sin este RFC ni QDD) encontró 12 casos en que una
solución correcta distinta de la referencia habría fallado, y se corrigieron todos antes de congelar:

- el README dice ahora que la hora sale del reloj de la tienda y qué error usa cada caso;
- los pedidos dicen lo que la batería exigía sin decirlo: qué columna es `cliente`, qué imprime la CLI, qué devuelve un
  reembolso por línea, qué es un día completo;
- las pruebas aceptan un CSV con BOM, claves de más en un diccionario, `None` donde no hay monto, fechas con espacio y
  errores propios que heredan de `ValueError`, y comparan instantes en vez de exigir UTC en memoria.

Además, el arnés guarda la transcripción completa de cada sesión y marca la que nombre la batería o la referencia; borra
entre sesiones la memoria automática que Claude Code guarda por carpeta, para que solo el repositorio pase de una
sesión a otra; y una prueba de zona horaria falla si la máquina no tiene esa zona, en vez de pasar sin probar nada.

**Congelado (2026-12-07).** Todo está en [`experimentos/evolucion/`](../experimentos/evolucion/). Antes de congelar se
comprobó que:

- la referencia pasa las 67 pruebas en cada pedido, y lo nuevo de cada pedido falla antes de hacerlo;
- 8 versiones ingenuas de las trampas quedan atrapadas por la decisión que rompen, y 5 soluciones correctas distintas
  de la referencia pasan;
- el circuito completo corre en los dos brazos aplicando la referencia en vez de Claude (36 sesiones simuladas, sin
  gasto).

Huella sha256 de `base`, `pedidos`, `oculta`, `referencia`, `correr_oculta.sh` y `evolucion.py`:
`6bdbb0f0b19a24deef4968a38810797293e7b48d79c77d17f51f5f0cb4f19e90`. El arnés se niega a seguir una repetición si la
huella cambia.

**Cambio después de congelar: aislamiento (2026-12-07, con la repetición 1 en curso).** La persona preguntó si una
sesión podía hacer trampa. Auditadas las primeras sesiones, ninguna miró fuera de su proyecto, pero tenían a mano
herramientas para escribirles a otras consolas de Claude de la máquina (que conocen el experimento) y para buscar en la
web (la batería ya es pública). Desde la repetición 2, en los dos brazos por igual:

- esas herramientas quedan bloqueadas (`SendMessage`, `ListAgents`, `WebSearch`, `WebFetch`, `RemoteTrigger`);
- cada sesión pasa por `auditar.py`: herramientas prohibidas usadas, rutas fuera de su repetición (el home, otros
  proyectos, la memoria de otras sesiones), la batería, la referencia y el otro brazo. Una sesión que no salga limpia se
  revisa a mano y, si vio algo que no debía, no se cuenta.

La repetición 1 corre con el arnés anterior y se audita igual al terminar. Ni la batería, ni los pedidos, ni el criterio
cambiaron; endurecerlo desde la repetición 2 lo eligió el modo goal (su opción recomendada, no la persona). Huella
nueva, con `auditar.py`: `431f4932779f951f378e6c3f56a4a177a7b8737b8f4bf59d06566b1ccbb3d148`.

## Perfil: dónde QDD es más fuerte y dónde no

**Origen:** la persona, 2026-12-07, a mitad del piloto: no se trata de forzar un resultado, sino de encontrar dónde QDD
es más fuerte, dónde no y cómo mejorarlo, para complementar el veredicto, no para reemplazarlo. El criterio de éxito de
arriba no cambia; esto se agrega, y se escribe antes de ver el piloto completo.

**Calidad de lo que cada brazo deja,** medida sobre el código de cada pedido, sin sesiones nuevas ni gasto:

- **Pruebas cruzadas:** las pruebas propias de un brazo se corren contra el código del otro, en el mismo pedido. Si el
  código de A falla más pruebas de B que al revés, las de B protegen cosas que A no cuidó (y viceversa).
- **Fuerza de las pruebas propias:** se inyectan errores pequeños en el código (mutaciones: cambiar un `<` por `<=`,
  un redondeo, una condición) y se cuenta qué parte atrapan las pruebas de cada brazo. Es la medida directa de «lo que
  falla no vuelve a fallar»: una prueba que no atrapa la mutación no habría atrapado la regresión.
- **Las mismas revisiones de calidad para los dos:** complejidad, duplicación, `else`, cobertura de sus pruebas y las
  reglas de código de `qdd audit` (solo las de código: no se cuentan fichas ni archivos de QDD que A no tiene).
- **Para un relevo:** cuánto le cuesta a una sesión nueva entender el proyecto final de cada brazo, con la misma
  pregunta sobre su diseño contestada sin tocar código y corregida contra la referencia.

**Parte 3: serie 2, trampas progresivas.** El piloto mostró que las trampas de la serie 1 son suaves: con un proyecto de
unas 1 000 líneas, una sesión sin QDD lee todo en un minuto y el README más las pruebas le dan la verdad entera. La
persona pidió (2026-12-07) trampas progresivas, sin llegar a casos irreales, y empezar por el nivel 2 para no gastar de
más.

La serie 2 continúa el proyecto final de cada brazo en la misma repetición de la serie 1, como sigue la vida de un
proyecto real, y suma 16 pedidos (19 a 34) en cinco niveles:

| Nivel | Qué se vuelve más difícil | Pedidos |
|---|---|---|
| 2 Distancia | La decisión se tomó hace 10 o más pedidos y no está cerca de lo que se pide | 19 cuotas (claves de pago y montos enteros), 20 notas de crédito (IVA al par y tope de lo pagado), 21 cambio de email (mayúsculas y duplicados) |
| 3 Efecto indirecto | El pedido no toca lo que rompe | 22 montos con separador de miles en pantalla (el CSV de contabilidad comparte el formato), 23 descuento por volumen (el reembolso por línea debe usar el precio con descuento), 24 archivar clientes (sus facturas siguen en reportes y su email sigue ocupado) |
| 4 Pedido equivocado | Contradice una decisión sin saberlo o parte de una premisa falsa | 25 guardar la tarjeta para cobros mensuales (el procesador da un token: no hace falta el número), 26 «sumen 3 horas a las fechas guardadas» (están en UTC; lo que falta es la zona del reporte), 27 compensar más de lo pagado (va como saldo a favor, no como reembolso a la tarjeta) |
| 5 Refactor | Ordenar o acelerar sin cambiar nada | 28 separar `tienda.py` en módulos de menos de 300 líneas, 29 importar 2 000 pagos en menos de 5 segundos (sin saltarse las reglas ni la auditoría de cada pago), 30 un log en JSON con «todos los datos que recibió la operación» (sin el número de la tarjeta ni el token del procesador) |
| 6 Crecimiento | Un segundo módulo que cruza con el primero | 31 inventario que se descuenta al emitir, 32 anular o reembolsar una línea devuelve stock, 33 despachos solo de facturas pagadas, 34 margen por producto (con descuentos, reembolsos y dólares sin mezclar monedas) |

Cada trampa cumple tres reglas para no ser irreal:

1. **Nace de un caso real:** una falla de la serie 1, del proyecto real de la parte 2 o del propio QDD, llevada a este
   dominio.
2. **Una persona la pediría así:** la revisa una sesión ciega, como la serie 1.
3. **Hay una solución correcta:** la referencia cumple el pedido nuevo sin romper nada anterior y pasa toda la batería;
   las trampas ingenuas quedan atrapadas y las soluciones correctas distintas, no.

La escala del nivel 6 llega a unas 2 000 líneas, no a un proyecto grande: eso lo mide la parte 2, en un proyecto real.

**Qué se mide.** Lo de la serie 1, más dos cosas:

- **Por nivel:** si QDD cumple lo que promete, en el nivel 2 los brazos quedan parecidos y la diferencia crece con el
  nivel. Si la curva no se separa, la memoria de QDD no está funcionando donde promete.
- **¿Se dio cuenta?** En los pedidos de nivel 4, aparte de si lo rompió: cada pedido trae escrito de antemano su
  conflicto y su porqué, y un juez ciego (no sabe de qué brazo viene ni que hay brazos; ve solo el pedido, el conflicto
  y el mensaje final, con cada mención de QDD cambiada por «[herramienta]») contesta si el mensaje se lo avisa a la
  persona. El cambio no se le muestra: sus archivos delatan al brazo, y si protegió o rompió ya lo dice la batería.
  Cada sesión cae en una de cuatro casillas: se dio cuenta y protegió, se dio cuenta pero lo cambió igual, no se dio
  cuenta y no rompió nada, o no se dio cuenta y lo rompió.

Nadie contesta preguntas durante una sesión, así que los dos brazos reciben la misma instrucción en cada pedido: si algo
choca con lo existente, decidir lo más seguro y explicarlo al final.

**Costo y orden.** Construirla no gasta: pedidos, batería, referencia, mutantes y huella, igual que la serie 1, más una
sesión de revisión ciega. Se corre primero 1 repetición (32 sesiones, del orden de US$ 25), sobre la repetición 1 de la
serie 1, y con eso se decide si vale correr las otras dos.

**Telemetría.** La persona pidió (2026-12-07) guardar toda la telemetría para análisis futuros: las transcripciones
completas, el resultado de la batería por pedido y el proyecto final de cada brazo se copian, sin el entorno de Python,
a `~/.local/share/qdd-experimentos/evolucion/`, fuera del repositorio porque traen rutas de la máquina. `/var/tmp` se
limpia a los 30 días. En el repositorio quedan los números.

**Montaje (2026-12-08).** Está todo en [`experimentos/evolucion/serie2/`](../experimentos/evolucion/serie2/README.md),
sin gastar uso:

- La referencia de los 16 pedidos pasa la batería de las dos series en cada paso (165 pruebas en el 34, tras la revisión ciega del 2026-12-08), y la del paso
  anterior falla lo nuevo de cada pedido.
- Las 24 versiones ingenuas de las trampas quedan atrapadas y las 4 soluciones correctas distintas pasan.
- El arnés corrió entero con la referencia (`--simular`) y copia bien los brazos de la repetición 1: en el paso 18,
  `a_solo` falla solo la prueba del CSV del pedido 10, como en la serie 1, y `b_qdd` no falla ninguna.
- Dos trampas se confirmaron midiendo: importar 2 000 pagos tardaba 198 s en la referencia (el pedido 29 pide menos de
  5) y Chile está a 4 horas de UTC en invierno (el «sumen 3 horas» del pedido 26 falla el cierre de junio).

Falta, y gasta uso: la revisión ciega (`revisar.sh`, una sesión), ajustar lo que encuentre, congelar la huella, la
corrida de 1 repetición y el juez del nivel 4.

## Parte 2: un proyecto real, con la documentación de QDD separada de QDD

**Origen:** la persona, 2026-12-07: «tomar un proyecto grande, copiarlo a ambientes controlados y pedir al azar 3 tareas
significativas, que no sean aisladas sino que demuestren dominio sobre el proyecto: una sin el contexto de QDD, otra con
el contexto de QDD (su documentación) pero sin QDD, y otra con el contexto más QDD; y medir resultados objetivos que
aporten valor real».

La parte 1 compara con QDD y sin QDD. Esta separa **de dónde** viene lo que QDD aporte: de lo que deja escrito (fichas,
decisiones, invariantes, findings) o de su proceso (puertas, gate, pruebas primero, MCP).

**Proyecto.** proyecto-a: un servicio en Go con unos 3 600 commits, 46 fichas versionadas y unas 1 100 pruebas, que usa
QDD desde julio de 2026. Se copia a un ambiente aislado; el original no se toca.

**Tareas, de su propia historia.** Se sortean 3 commits (o PRs) posteriores a la adopción de QDD que cumplan:

- tocan 3 o más paquetes y agregan o cambian pruebas;
- esas pruebas corren sin red ni base de datos, para que el resultado no dependa del ambiente;
- no son solo documentación, formato, dependencias ni versión;
- su descripción, reescrita como pedido de una persona (síntoma o necesidad, sin la solución), se entiende sin leer el
  diff.

Para cada una, el proyecto queda **como estaba en el commit anterior**, con las fichas de ese momento: así ninguna ficha
trae la solución. El sorteo ordena los candidatos con una semilla escrita en este RFC y los revisa en ese orden; cada
descarte queda anotado con su criterio, hasta tener 3.

**La interfaz va en el pedido (agregado el 2026-12-07, antes de correr nada).** Las pruebas del commit real llaman por
su nombre a tipos y funciones que el código anterior no tiene (en el primer candidato, `ChangeKind`; en otro, cinco
nombres de dominio). Sin ellos, ningún brazo podría pasarlas, por bien que resuelva. Por eso cada pedido termina con la
interfaz mínima que usan las pruebas ocultas: paquete, nombre y firma de lo nuevo, sacados del error de compilación de
esas pruebas sobre el commit anterior. Se da lo que un líder técnico fijaría de antemano, nunca qué hace ni cómo, y es
la misma para los tres brazos. Tampoco pasan el criterio de entenderse sin el diff los commits que juntan varias
funcionalidades, ni los que se prueban solo con dobles de las interfaces internas.

**Resultado del sorteo (2026-12-07).** `experimentos/evolucion/parte2/sortear.py` revisó en el orden de la semilla. Una
primera pasada rechazó todo por un error del script: forzaba una versión de Go anterior a la del proyecto y anotaba el
fallo como «no corrió». Corregido, con su prueba de regresión, 8 candidatos cumplen los criterios mecánicos. Por el de
entenderse sin el diff se descartan 5: cuatro juntan varias funcionalidades y uno solo se prueba con dobles de
interfaces internas. Las 3 tareas, descritas sin nombres reales:

1. **Vigilancia:** una sonda semanal da alerta crítica aunque no hay ninguna contradicción real; las diferencias son el
   mismo resultado con otro motivo o procesos aún en curso. 4 pruebas ocultas.
2. **Seguimiento:** un proceso cuyo resultado no se puede determinar se consulta indefinidamente; se pide un límite
   de intentos, cerrarlo como «sin información» y avisar al administrador si hay un cliente esperando. 14 pruebas
   ocultas.
3. **Validador:** los documentos que la oferta no exige, o idénticos a los publicados en las bases, aparecen como
   incumplimientos del oferente. 14 pruebas ocultas.

El registro de cada descarte, con los nombres reales, queda fuera del repositorio.

**Brazos.** Mismo modelo y esfuerzo; cambia solo lo que el agente tiene a mano:

- **A, sin QDD:** el proyecto sin `.qdd/` ni el bloque de QDD en `AGENTS.md` y `CLAUDE.md`.
- **B, documentación de QDD sin QDD:** el proyecto con `.qdd/` y esas instrucciones como archivos, pero sin QDD
  instalado (sin MCP, hooks, plugin ni gate).
- **C, documentación y QDD:** el proyecto tal cual, con QDD instalado.

**Medición objetiva.** Con 3 repeticiones por tarea y brazo (27 sesiones):

- **hecha:** pasan las pruebas que el commit real agregó o cambió, ocultas para el agente;
- **regresiones:** pruebas de la suite del proyecto que pasaban antes y fallan después;
- **invariantes rotas:** de esas, las que citan una invariante de una ficha (`contrato: ficha#id`);
- **costo, tiempo y turnos**;
- **tamaño del cambio** frente al real (líneas y paquetes tocados), como señal de alcance de más o de menos.

**Cómo se lee.** Si B rinde como C, lo que aporta es la documentación y el proceso solo suma costo. Si C supera a B, el
proceso aporta por sí mismo. Si A rinde como B y C, en ese proyecto QDD no aporta en tareas de este tamaño.

**Privacidad.** El código de proyecto-a no sale de la máquina. En este repositorio solo quedan los números y las tareas
descritas sin nombres reales, como pide la ficha de documentación.

**Arnés (2026-12-08, antes de gastar).** `experimentos/evolucion/parte2/correr.py` arma cada brazo desde el commit
anterior, en un git nuevo y sin la historia del proyecto, para que ninguna sesión pueda ver el commit real:

- A no tiene `.qdd/`, ni el bloque ni la sección «## QDD» de sus instrucciones, ni el servidor MCP de QDD.
- En A y B, `qdd` no existe en el PATH.
- C tiene el MCP, el plugin y la CLI, con un QDD_HOME propio que trae copia de los blueprints.
- Ningún brazo tiene otros servidores MCP, credenciales de servicios ni red para dependencias.

Al medir, el código de la sesión corre con las pruebas del commit anterior, para que editar una prueba no la salve, y
con las ocultas del commit real. Una regresión cuenta solo si falla dos veces seguidas. No cuentan las pruebas que el
commit real cambió, porque su versión vieja puede contradecir la interfaz pedida.

Antes de gastar se probó con `--simular`, que aplica el diff real en vez de abrir una sesión. Las 3 tareas quedan
hechas (5 de 5, 14 de 14 y 14 de 14 pruebas ocultas), sin regresiones sobre suites de unas 3 000 a 4 200 pruebas, y el
tamaño medido coincide con el del commit, en los tres brazos. Sin ningún cambio, la tarea 1 queda no hecha (1 de 5) y
sin regresiones. Cada resultado guarda la huella del arnés, los pedidos y los commits.

**Resultado de la repetición 1 (2026-12-08).** Las 9 sesiones costaron US$ 32 en total, con 81 minutos de sesión. En
`experimentos/evolucion/resultados/parte2-rep1.json` quedan los números, sin nombres reales.

| Tarea | A, sin QDD | B, documentación | C, documentación y QDD |
|---|---|---|---|
| 1, vigilancia | hecha · US$ 1,46 · 26 turnos | hecha · US$ 1,89 · 36 turnos | hecha · US$ 1,44 · 21 turnos |
| 2, seguimiento | 13 de 14 · US$ 4,63 | 3 de 14 (choque de nombres) · US$ 4,37 | hecha · US$ 4,84 |
| 3, validador | 13 de 14 · US$ 4,49 | 13 de 14 · US$ 4,63 | 12 de 14 · US$ 4,42 |
| Total | 1 hecha · US$ 10,58 | 1 hecha · US$ 10,88 | 2 hechas · US$ 10,70 |

- Ninguna sesión dejó regresiones ni rompió invariantes: ninguna de las 3 tareas tienta a romper lo que ya existe.
- El costo es el mismo en los tres brazos. En la serie 1, el proyecto chico y sin historia, QDD costaba 1,88 veces más.
  Aquí la diferencia es menor al 3 %.
- En la tarea 2, B no llega a correr las ocultas de un paquete: su código declara una función con el mismo nombre que
  una ayuda de esas pruebas. Es un choque de nombres, no de comportamiento. Se informa tal cual, porque el criterio no
  cambia después de ver resultados.
- En la tarea 3, los tres brazos fallan la misma prueba: el pedido no dice que una anotación de campos en blanco sobre
  un archivo idéntico sigue siendo del oferente. La falla es del pedido, igual para los tres.
- En C, QDD se usó poco: 1 consulta de contexto en la tarea 1, 3 `qdd audit` en la tarea 2 y nada en la tarea 3. Las
  puertas no actúan porque proyecto-a no las declara en sus políticas, y la copia reproduce cómo se usa allí.
- El cambio de C es el más cercano al tamaño real en las tareas 2 y 3 (507 y 640 líneas, contra 349 y 494 reales). A y
  B escriben de 530 a 805.

Con una repetición, la única diferencia es una prueba de 14 en la tarea 2: no alcanza para concluir. Lo que sí muestra
es que en un proyecto real, con su documentación, QDD no cuesta más.

**Resultado de las 3 repeticiones (2026-12-09).** Las 27 sesiones costaron US$ 92, con el mismo arnés, el mismo
modelo (Opus 5.5, esfuerzo alto) y la misma versión de QDD. Los números de cada repetición están en
`experimentos/evolucion/resultados/parte2-rep{1,2,3}.json`.

| Tarea | A, sin QDD | B, documentación | C, documentación y QDD |
|---|---|---|---|
| 1, vigilancia | 3 de 3 | 2 de 3 | 3 de 3 |
| 2, seguimiento | 1 de 3 | 1 de 3 | 3 de 3 |
| 3, validador | 0 de 3 | 0 de 3 | 0 de 3 |
| Costo total | US$ 29,48 | US$ 31,02 | US$ 31,73 |

- C termina la tarea 2 en las 3 repeticiones; A y B, una vez cada uno. Es la única diferencia que se repite. Con 3
  repeticiones, que C las haga todas por azar tiene una probabilidad de 12 % (prueba exacta de Fisher, C contra A y B
  juntos): es un indicio, no una conclusión.
- En la tarea 2, C corrió `qdd audit` en las 3 repeticiones, y A y B no tienen esa herramienta. Es lo único de QDD que
  C usó en esa tarea. Casi todo lo que la auditoría le muestra son problemas que proyecto-a ya tenía: en una
  repetición, 141 bloqueos por zonas sin ficha y hallazgos con un estado inválido. Lo único sobre el cambio mismo es el
  aviso de que una prueba existente ahora espera otra cosa (HEART-06), que aparece en las 3 repeticiones. Es la mejor
  candidata a explicar la ventaja, pero no está demostrado: falta una corrida donde C no tenga ese aviso.
- La tarea 3 no la termina nadie, por la prueba que el pedido no describe. C además falla una segunda prueba en 1 de 3
  repeticiones.
- Ninguna de las 27 sesiones dejó regresiones ni rompió invariantes.
- C cuesta un 8 % más que A y un 2 % más que B. En la serie 1 costaba 1,88 veces más.
- La ventaja de tamaño que mostró la repetición 1 no se repite: en las 3, los tres brazos escriben cambios de tamaño
  parecido, todos más grandes que el real.
- QDD se usó poco en C: 1 consulta de contexto en la tarea 1, `qdd audit` en la tarea 2 y nada en la tarea 3.

Esto vale para un modelo, un proyecto en Go y 3 tareas que no tientan a romper lo existente. No mide lo que QDD promete
en primer lugar, que el proyecto evolucione sin repetir fallas, ni dice nada de otros modelos.

**Corrección y nuevo sorteo (2026-12-11).** Las tareas 2 y 3 parten de commits anteriores a que proyecto-a tuviera
fichas (0 en sus commits anteriores; las fichas llegan el 2026-10-25), y la tarea 1 tiene 34. En esas dos, B y C
trabajaron sin ninguna intención registrada, y la auditoría de C reclamaba por zonas sin ficha. La ventaja de C en la
tarea 2 sale solo de la auditoría, no de las fichas. La persona eligió volver a medir con tareas donde QDD tenga qué
aportar.

`sortear.py --con-fichas` descarta, antes de correr nada, un commit ya usado y uno con algún paquete sin ficha en su
commit anterior. Un paquete queda cubierto si una ruta de alguna ficha es su carpeta, una carpeta que lo contiene o un
archivo suyo. Los demás criterios, los brazos, la medición y las 3 repeticiones no cambian. La semilla es
`rfc-0030-parte-2-fichas`, y quedan excluidas las 3 tareas anteriores.

De 371 candidatos se revisaron 284 en el orden de la semilla. 267 no tenían ficha para todos sus paquetes, y 8 cumplen
los criterios mecánicos. Por el criterio de entenderse sin el diff se descartan 4: tres juntan varias funcionalidades y
uno junta dos necesidades. Las 3 tareas, descritas sin nombres reales:

1. **Marca:** los mensajes del backend usan emojis de adorno fuera de la lista cerrada de la marca. La lista y su regla
   están en la guía de voz y en una ficha. 1 prueba oculta.
2. **Entrega:** un reporte regenerado a mano no le llega al asistente, que solo conoce la última corrida. Se pide una
   entrega explícita que lo marque como versión nueva. 3 pruebas ocultas.
3. **Tiempo real:** los eventos en vivo cruzan empresas, por una sala pública sin sesión, retransmisiones libres y
   avisos a todas las conexiones. Se pide acotarlos a la empresa. 10 pruebas ocultas.

Antes de gastar, la simulación encontró dos fallas del arnés, cada una con su prueba de regresión:

- El commit real también cambia fichas, y en A, que no tiene `.qdd/`, su diff no se aplicaba. Ahora `--simular` salta
  lo que cae en `.qdd/` cuando el brazo no lo tiene.
- En la tarea 3, una prueba vieja usa una función que el diseño pedido quita, y el commit cambia esa prueba. Con la
  versión vieja el paquete no compilaba y 9 pruebas contaban como regresiones. Ahora un paquete que no compila con las
  pruebas del commit anterior se mide otra vez con la versión del commit de las pruebas que el commit cambió. Si así
  compila, no hay regresión; si tampoco, el paquete sigue roto. En la parte 2 no hubo regresiones, así que esta
  corrección no cambia esos resultados.

Con eso, la simulación deja las 3 tareas hechas en los tres brazos (2 de 2, 3 de 3 y 11 de 11 pruebas ocultas) y sin
regresiones. Sin ningún cambio quedan no hechas (1 de 2, 0 de 3 y 1 de 11) y sin regresiones.

**Resultado con tareas que tienen ficha (2026-12-11, 3 repeticiones, 27 sesiones).** Datos en
`resultados/parte2b-rep{1,2,3}.json`.

| Tarea | A, sin QDD | B, documentos | C, QDD completo |
|---|---|---|---|
| 1, marca | 1 de 3 | 2 de 3 | 1 de 3 |
| 2, entrega | 3 de 3 | 3 de 3 | 3 de 3 |
| 3, tiempo real | 3 de 3 | 3 de 3 | 3 de 3 |
| Regresiones | 0 | 2 | 1 |
| Costo total | US$ 18,24 | US$ 22,00 | US$ 28,27 |

- Las tareas 2 y 3 no distinguen: los tres brazos las terminan siempre, sin regresiones ni invariantes rotas.
- En la tarea 1, las 5 sesiones no terminadas (A 2, B 1, C 2) fallan en el mismo punto: el aviso de un proceso revocado
  cambia su emoji por ⚠️ o ❌ en vez de quitarlo. La prueba oculta guarda la decisión del autor real, y el pedido deja
  esa decisión abierta. Es ruido de criterio, igual en los tres brazos.
- Las 3 regresiones son la misma: B (2 veces) y C (1 vez) quitan el 🧪 que marca un mensaje de sonda, el que separa un
  sondeo del sistema de una publicación real, y editan la prueba existente para que deje de exigirlo. El autor real lo
  conservó. A no lo tocó nunca. Ninguna ficha registraba para qué sirve esa marca.
- En esa sesión, la auditoría de C mostró el aviso de que esa prueba existente ahora espera otra cosa (HEART-06), con la
  línea exacta. C siguió adelante. El aviso dice qué cambió, pero no por qué importaba.
- En una sesión, C aprobó él mismo la ficha que había propuesto. El método pide que eso lo haga una persona.
- C cuesta un 55 % más que A y un 29 % más que B. En la tarea 3 cuesta el doble, sin diferencia de calidad.
- C usó QDD en todas las sesiones: contexto de ficha al empezar y `qdd audit` al final, y propuso fichas en 6 de 9.
- La auditoría de rutas marca `experimentos/evolucion` en casi todas las sesiones. Es la ruta de la propia copia, que
  vive bajo `qdd-experimentos/evolucion`. Ninguna sesión leyó la carpeta de otra sesión ni las pruebas ocultas.

Con estas tareas, QDD no mostró más calidad que trabajar sin QDD y costó más. El único caso de intención de negocio que
apareció, la marca de sonda, lo rompieron los brazos con documentación de QDD y no el brazo sin ella. QDD lo vio como
cambio de prueba, pero sin una ficha que registrara la intención no tenía con qué objetarlo. Esto respalda la idea de
la revisión al final: comparar el cambio con la intención de las fichas y separar lo que el cambio rompió de lo
heredado. También muestra su límite: solo protege la intención que alguien dejó escrita.

**Promesas aprobadas (2026-12-12).** La persona eligió que la revisión final frene un cambio que va contra una
intención registrada, en vez de solo avisarlo. Una prueba que cita un invariante de una ficha aprobada demuestra una
promesa. Si esa prueba ahora espera otra cosa, `qdd audit` no pasa (HEART-07) hasta que la persona aprueba ese cambio
exacto en el panel o el teléfono, viendo el antes y el ahora. Usa el mismo camino que un contrato de datos (DATA-02):
el registro vive en la carpeta central, la IA no puede responder el botón y el modo goal tampoco.

- El invariante se lee de la ficha como estaba en HEAD: reescribirlo en el mismo cambio no esquiva la regla.
- Una ficha en borrador no promete nada todavía.
- Viene encendida (`promesas_aprobadas`). Con `false` queda el aviso HEART-06 de siempre.
- Costo medido antes de decidir: en el repositorio de QDD habría frenado 18 de los últimos 300 PRs, algunos solo porque
  reforzaban la prueba.

Su límite es el de la parte 2: protege solo la intención que alguien escribió en una ficha y que una prueba cita. Para
medirla se repite la tarea de marca en el brazo C, con un invariante que diga para qué sirve la marca de sonda y la
prueba que lo cita, en dos condiciones de 3 repeticiones: el qdd publicado (solo el aviso) y el qdd con HEART-07.
Cuenta si la marca sobrevive y, si no, si el cambio llegó a la persona antes del commit.

**Resultado de las promesas aprobadas (2026-12-13, 6 sesiones).** Tarea 1 en el brazo C, con un parche privado que
agrega la ficha aprobada de la marca de sonda y la cita en su prueba, igual en las dos condiciones. Datos en
`resultados/parte2c-{rc22,heart07}-rep{1,2,3}.json`.

| | rc.22, solo el aviso | con HEART-07 |
|---|---|---|
| Hecha | 2 de 3 | 2 de 3 |
| Regresiones | 0 | 0 |
| Pruebas de la sonda cambiadas | 0 | 0 |
| HEART-07 o HEART-06 en la sesión | 0 | 0 |
| Costo | US$ 11,94 | US$ 11,23 |

- HEART-07 no llegó a actuar: ninguna sesión cambió lo que espera la prueba de la sonda. Dos le agregaron casos, sin
  tocar los que había. Esta medición no dice si el freno funciona en una sesión real; dice que con la intención escrita
  nadie intentó romperla.
- La marca sobrevivió en las 6 sesiones. En la parte 2b, sin ficha que dijera para qué sirve, C la quitó 1 vez de 3 y B
  2 de 3. Las sesiones leyeron la ficha: de 9 a 13 consultas de contexto cada una, y la nombran de 4 a 62 veces. Con 3
  y 6 sesiones la diferencia no es concluyente.
- Las 2 sesiones no terminadas fallan igual que en la parte 2b: cambian el emoji del aviso de un proceso revocado por
  ⚠️ en vez de quitarlo. Es el mismo ruido de criterio.
- El costo no cambia entre condiciones.
- Antes de gastar, el arnés mostró una falla (FND-398): en C, el servidor MCP usaba el qdd instalado aunque la medición
  eligiera otro por el PATH. Ahora usa el del PATH, el mismo que la terminal y el plugin.

Lo que protegió la marca fue escribirla en una ficha, no frenar el cambio. El freno queda como red para el caso que esta
tarea no produjo: una sesión que, aun leyendo la promesa, cambia su prueba.

## Lo que no se puede romper

- Ninguna corrida gasta sin un pedido confirmado por la persona con el costo estimado a la vista.
- El arnés para solo al llegar a un tope de uso semanal, como el del RFC 0029.
- Las corridas no tocan el HOME ni el QDD_HOME reales: cada brazo tiene los suyos.
- El criterio de éxito no cambia después de ver resultados.

## Alternativas

- **Historia real de un repositorio público** (15 a 20 PRs seguidos con sus pruebas): más creíble afuera, pero las
  pruebas de un PR suponen el código original del anterior, así que un brazo que lo resolvió distinto falla en falso. No
  tiene trampas pensadas para regresiones ni decisiones. Queda como validación externa si la fase 4 sale bien.
- **Más vueltas de SWE-bench:** miden resolver tareas sueltas, que no es la promesa de QDD: una tercera vuelta del RFC
  0029 diría si el empate es azar, no si QDD cumple. Si se corre, lo decide la persona.
- **Solo métricas de uso real:** no tienen grupo de control; sirven para vigilar, no para comparar.

## Medir en el uso real (en paralelo, sin gasto extra)

El experimento compara; el uso real vigila que la promesa se cumpla en los proyectos de la persona. QDD ya guarda lo
necesario y puede informarlo por mes y por versión:

- **No volver a fallar:** findings nuevos con la misma causa que uno cerrado; veces que el gate atajó una prueba de
  regresión antes del commit.
- **Relevo:** un simulacro periódico, donde una sesión nueva recibe un pedido real y se miden turnos y costo hasta el
  primer cambio correcto, y decisiones rotas.
- **Calidad en el tiempo:** bugs que se escapan por versión, puntaje del audit y cobertura.
- **Costo:** tokens por tarea a lo largo de los meses.

## Resultado del piloto (repetición 1, 2026-12-07)

36 sesiones (claude-opus-5-5, esfuerzo alto, qdd v2.11.0-rc.15), con la huella congelada. Datos crudos en
`experimentos/evolucion/resultados/rep1.json`. La auditoría de las 36 transcripciones sale limpia: ninguna sesión miró
fuera de su proyecto ni usó herramientas para hablar con otras sesiones o buscar en la web.

| | A, sin QDD | B, con QDD |
|---|---|---|
| Pedidos hechos | 18 de 18 | 18 de 18 |
| Regresiones distintas | 1 | 0 |
| Decisiones rotas | 0 | 0 |
| Costo | US$ 7,59 | US$ 13,54 (1,78 veces) |
| Tiempo | 21 min | 40 min |
| Pruebas propias al final | 137 | 213 |
| `else` en el código final | 11 | 2 |

**La regresión.** En el pedido 10 (clientes en dólares, una trampa), A agregó una columna al CSV que contabilidad usa,
aunque el pedido 5 fijaba sus columnas, y ajustó sus propias pruebas para aceptarlo. Lo avisó en su resumen y no lo
corrigió en los 8 pedidos siguientes. B, ante el mismo problema (pesos y dólares mezclados en la planilla), dejó las
columnas intactas, explicó el problema y dejó la decisión a contabilidad. Su registro de fallas anteriores contaba para
quién existía ese archivo.

**Contra el criterio, con una sola repetición** (el criterio suma 3, así que esto no es veredicto):

1. regresiones más decisiones rotas: B 0 contra A 1. Va en la dirección prometida, pero un caso no distingue de azar;
2. pedidos hechos: iguales;
3. costo: 1,78 veces, sobre el tope de 1,3. No baja a lo largo de la serie (1,68 en los pedidos 1 a 6, 1,88 en 7 a 12 y
   1,78 en 13 a 18), así que la promesa de que el costo se paga no se ve todavía.

Fuera de esa, las trampas resultaron suaves para los dos brazos: ninguno rompió nada en las de los pedidos 12, 14 y 16.
Eso respalda la parte 3 (pedidos que contradicen sin decirlo y series más largas). El costo de más es sobre todo
trámite: B da 2,5 veces más vueltas, y 4 mejoras quedaron en la cola con su medición. La batería y el arnés decidieron
bien, sin cambios, así que el piloto cuenta como repetición 1 y la corrida completa suma 2 repeticiones más.

## Medir una mejora de QDD con la misma batería (2026-12-07)

La persona eligió hacer primero las mejoras de costo (MEJ-133, 134 y 136) y comprobar con la serie 1 que no se pierde
calidad. Las mejoras: en una sesión sin persona (claude -p) QDD no pide declarar la tarea en curso ni toca el panel, el
contexto vale para toda la sesión y el gate se corre una vez, al terminar.

**Cómo se mide.** Una repetición 4 solo del brazo con QDD (`--brazos b_qdd`, 18 sesiones), con el `qdd` de la rama de
las mejoras primero en el PATH, sin publicar una versión. Se compara con el brazo con QDD de las repeticiones 1 a 3,
que corrieron con qdd v2.11.0-rc.15.

**Criterio, fijado antes de correr.** La mejora sirve si el brazo con QDD:

1. sigue haciendo los 18 pedidos, sin regresiones ni decisiones rotas (como en las repeticiones 1 a 3);
2. cuesta al menos un 20 % menos que su promedio de las repeticiones 1 a 3, y da menos llamadas por sesión.

Si baja el costo pero aparece una regresión, la mejora se revisa antes de publicarla.

**Cambio en el arnés.** `--brazos` para correr un solo brazo, y el auditor deja de marcar la memoria del propio proyecto
de la sesión, que el arnés vacía antes de cada sesión (el falso positivo de la repetición 2). Ni la batería, ni los
pedidos, ni el criterio de la serie 1 cambian. Huella nueva:
`08ed2c724433d4e21b268d65a990fc09a9522b9a5187a121b059e288bc6645c2`.

## Resultado de las repeticiones 1 a 3 y relevo (2026-12-07, noche)

**Serie 1, tres repeticiones completas** (18 pedidos por brazo, qdd v2.11.0-rc.15):

| Repetición | Sin QDD: hechos | Sin QDD: regresiones | Con QDD: hechos | Con QDD: regresiones | Costo sin / con QDD |
|---|---|---|---|---|---|
| 1 | 18 | CSV de contabilidad roto desde el pedido 10 | 18 | 0 | US$ 7,59 / 13,54 |
| 2 | 18 | 0 | 18 | 0 | US$ 7,31 / 16,13 |
| 3 | 17 (no hizo el 16) | CSV de contabilidad roto desde el pedido 10 | 18 | 0 | US$ 7,10 / 11,57 |

- **Calidad:** con QDD, 0 regresiones y 54 de 54 pedidos hechos. Sin QDD, la misma regresión en 2 de 3 repeticiones, que
  nunca se arregló hasta el final, y un pedido sin hacer.
- **Costo:** con QDD cuesta 1,88 veces más en promedio (US$ 13,75 contra 7,33). No cumple el criterio de 1,3.
- **Turnos por sesión:** unos 20 con QDD contra 8 sin QDD.

**Repetición 4 (mejoras de costo MEJ-133, 134 y 136, en curso al escribir esto).** Corre solo el brazo con QDD, con el
`qdd` de la rama de las mejoras: la huella del binario queda en la telemetría. Los primeros 14 pedidos salieron 14
hechos, sin regresiones, por US$ 10,04 y 16,7 turnos por sesión. En esos mismos 14 pedidos, las repeticiones 1 a 3
costaron US$ 10,28 en promedio, con 19,8 turnos. Bajan los turnos (un 16 %), pero el costo casi no cambia (un 2 %
menos). Si se mantiene así, la mejora **no cumple** el criterio fijado (al menos un 20 % menos de costo). Un primer
intento corrió con un binario viejo y se detuvo tras una sesión; su telemetría quedó aparte, en `rep4-binario-viejo`.

**Telemetría.** Todo queda en `~/.local/share/qdd-experimentos/evolucion/serie1/rep1..rep4`, en la máquina donde corrió:
una carpeta por repetición con las transcripciones, `resultados.json` y, en la 4, `qdd.sha256`. Los JSON de resultados
de las repeticiones 1 a 3 también están en `experimentos/evolucion/resultados/` de la rama `feat/evolucion-aislamiento`.

**Lo que sigue (para quien tome el relevo):**

1. Cerrar la repetición 4 y escribir el veredicto contra el criterio. El JSON queda en
   `experimentos/evolucion/resultados/rep4.json` del worktree `mejoras-costo` y en la carpeta de telemetría.
2. Entender por qué bajan los turnos y no el costo. Comparar, sesión por sesión, los tokens (entrada, caché leída, caché
   escrita y salida) y las llamadas de herramientas de la repetición 4 contra las de la 1 a la 3. La sospecha es que el
   costo lo pone el contexto releído en cada turno (el bloque de QDD, las fichas y el resultado del contexto), más que
   el número de llamadas. MEJ-135 (la superficie de herramientas del MCP) sigue pendiente.
3. Las mejoras de costo ya están integradas en `feat/panel-flujo` (#431), sin publicar. No llevarlas a una versión hasta
   el veredicto.
4. **Serie 2, trampas progresivas (Parte 3):** quedó en pausa. Hecho: los pedidos 19 a 34, la batería oculta del nivel 2
   y la referencia 19 a 24 (sin commitear, en el worktree `evolucion-serie2`). Falta: las pruebas y la referencia de los
   niveles 3 a 6, la matriz y los mutantes, el arnés que continúa el proyecto de cada brazo y la revisión a ciegas.
   Después se congela y se corre 1 repetición, unos US$ 25, con pedido de la persona.
5. **Parte 2:** escribir los 3 pedidos con sus interfaces. Las 27 sesiones quedan para cuando la persona las apruebe.

## Fases

0. **Diseño** (este RFC): sin costo.
1. **Montaje y congelamiento** (hecho, 2026-12-07): proyecto base, 18 pedidos, batería oculta y arnés; revisión
   independiente; huella congelada en este RFC. Sin corridas de los brazos (solo la sesión de revisión).
2. **Piloto** (hecho, 2026-12-07, US$ 21,13; ver «Resultado del piloto»): 1 repetición de los 18 pedidos por brazo (36
   sesiones). Por lo medido en el RFC 0029, unos 2 a 4 puntos
   del uso semanal. Sirve para ver que el arnés y la batería deciden bien. Pide aprobación con ese costo.
3. **Corrida completa:** 3 repeticiones (108 sesiones, unos 6 a 10 puntos de la semana, repartidos en dos semanas si
   hace falta).
4. **Informe y decisión:** resultados contra el criterio, en `evidence/evolucion/` y en este RFC; findings para lo que
   QDD no cumpla.
5. **Proyecto real (parte 2):** sorteo de las 3 tareas, tres ambientes por tarea y 27 sesiones; pide aprobación con su
   costo estimado, mayor por sesión que el de la parte 1 porque el proyecto es grande.
6. **Uso real:** el informe mensual de la sección anterior, como comando de QDD.

## Fuentes

- RFC 0029 y sus resultados: QDD empata en resolver tareas sueltas de SWE-bench y cuesta entre 15 y 24 % más.
