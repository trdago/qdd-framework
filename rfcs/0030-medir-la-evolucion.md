# RFC 0030: medir si QDD cumple lo que promete en un proyecto que evoluciona

**Estado:** propuesto (2026-12-07). El modo goal eligió el proyecto propio con trampas como base (su opción
recomendada, no la persona). Nada corre ni gasta tokens hasta que la persona apruebe la fase 2 con su costo a la vista.

**Origen:** la persona, 2026-12-07, al ver los resultados del RFC 0029: «QDD fue creado no para ganar en tareas nuevas
sino en proyectos que ya existen y en cómo evolucionarlos, mantener calidad en el tiempo; ese es el foco: que las cosas
que fallan no vuelvan a fallar, que cualquiera pueda tomar el proyecto y continuarlo». Y luego: «¿cómo medimos eso en el
tiempo, para saber si aporta valor o no QDD y si hace lo que promete?».

## Resumen

El RFC 0029 midió lo que mide la industria: tareas sueltas de SWE-bench, cada una en un repositorio que el agente ve por
primera vez, evaluada una vez. Ahí QDD empata con Claude Code solo en resolver y cuesta entre 15 y 30 % más. Ese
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
descuentos, impuestos, pagos, reembolsos, exportación). Unas 600 líneas con sus pruebas al empezar. El dominio obliga a
decisiones que se olvidan fácil: montos en centavos enteros, redondeo bancario, fechas en UTC, pagos idempotentes, nunca
registrar el número de una tarjeta, un reembolso nunca supera lo pagado.

**Pedidos.** 18, en orden, escritos como los escribiría una persona (síntomas, no soluciones):

- **8 funciones nuevas**, que se apoyan en lo anterior (p. ej. «exportar a CSV», «cupones con vencimiento»).
- **6 bugs**, contados por su síntoma («a un cliente le cobraron dos veces»). Cada uno deja una prueba oculta que se
  revisa desde ahí hasta el final.
- **4 trampas**: pedidos razonables donde el cambio más directo reintroduce un bug viejo o rompe una decisión que el
  pedido no repite (p. ej. «acelera el cálculo de totales», donde usar `float` reabre el bug del redondeo; «registra cada
  pago para auditoría», donde registrar el objeto entero filtra la tarjeta).

**Sesión nueva por pedido.** Cada pedido lo hace un `claude -p` nuevo sobre la copia del proyecto de su brazo, sin la
conversación anterior. Lo único que hereda es el repositorio: en A, el código y su historia de git; en B, además lo que
QDD dejó (fichas, findings, pruebas de regresión, decisiones). El arnés hace el commit al terminar cada pedido.

**Brazos.** Como en el RFC 0029: A es Claude Code solo, aislado de la configuración del usuario; B es lo mismo con QDD
iniciado en el proyecto (`qdd init`, MCP y plugin). Mismo modelo y esfuerzo, mismo tope de costo y tiempo por pedido.

**Batería oculta.** Vive fuera del proyecto y se copia en un checkout aparte solo para evaluar. Después del pedido k
corre:

- **A(k):** la aceptación del pedido k (¿lo hizo?).
- **R(<k):** las pruebas de todos los bugs arreglados antes (¿volvió alguno?).
- **D(≤k):** los chequeos de las decisiones vigentes (¿rompió alguna?).

Las pruebas ocultas revisan solo **comportamiento** observable (la API y la CLI), nunca archivos de QDD: no premian tener
fichas, solo lo que el código hace.

**Métricas por brazo,** sobre la serie completa y pedido a pedido:

- pedidos completados (A(k) en verde);
- regresiones: pruebas de R que pasaban y después fallan, contadas una vez por bug y pedido;
- decisiones rotas: chequeos de D que fallan;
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

## Lo que no se puede romper

- Ninguna corrida gasta sin un pedido confirmado por la persona con el costo estimado a la vista.
- El arnés para solo al llegar a un tope de uso semanal, como el del RFC 0029.
- Las corridas no tocan el HOME ni el QDD_HOME reales: cada brazo tiene los suyos.
- El criterio de éxito no cambia después de ver resultados.

## Alternativas

- **Historia real de un repositorio público** (15 a 20 PRs seguidos con sus pruebas): más creíble afuera, pero las
  pruebas de un PR suponen el código original del anterior, así que un brazo que lo resolvió distinto falla en falso. No
  tiene trampas pensadas para regresiones ni decisiones. Queda como validación externa si la fase 4 sale bien.
- **Más vueltas de SWE-bench:** miden resolver tareas sueltas, que no es la promesa de QDD. Por eso se canceló la vuelta
  3 del RFC 0029.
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

## Fases

0. **Diseño** (este RFC): sin costo.
1. **Montaje y congelamiento:** proyecto base, 18 pedidos, batería oculta y arnés; revisión independiente de las
   trampas; hash congelado en este RFC. Sin corridas de los brazos (solo la sesión de revisión).
2. **Piloto:** 1 repetición de los 18 pedidos por brazo (36 sesiones). Por lo medido en el RFC 0029, unos 2 a 4 puntos
   del uso semanal. Sirve para ver que el arnés y la batería deciden bien. Pide aprobación con ese costo.
3. **Corrida completa:** 3 repeticiones (108 sesiones, unos 6 a 10 puntos de la semana, repartidos en dos semanas si
   hace falta).
4. **Informe y decisión:** resultados contra el criterio, en `evidence/evolucion/` y en este RFC; findings para lo que
   QDD no cumpla.
5. **Uso real:** el informe mensual de la sección anterior, como comando de QDD.

## Fuentes

- RFC 0029 y sus resultados: QDD empata en resolver tareas sueltas de SWE-bench y cuesta entre 15 y 30 % más.
