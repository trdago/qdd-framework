# RFC 0028: preguntas socráticas antes de integrar lo nuevo

**Estado:** aceptado (2026-11-29). La persona eligió el momento (al integrar a main) y el formato (alternativas con
explicación), y aceptó el resto como lo propuso la IA. El mismo día aclaró el propósito y eligió dónde queda el relato
(en el PR y en el commit de merge). Después preguntó qué es el modelo C4 y eligió que el «cómo» traiga el diagrama
del nivel que el PR tocó.

**Origen:** la persona, 2026-11-29: «integrar un método socrático antes de subir un commit cuando es algo nuevo:
preguntas que tiene que pasar el humano para garantizar que entendió lo que se creó a nivel de negocio y técnico». Y
después: «lo que busco es que seamos responsables con lo que desplegamos, o sea saber qué se construyó y cómo se
construyó, para que el desarrollador también se quede con el contexto de lo creado, no solo QDD».

## Resumen

El propósito es la responsabilidad sobre lo que se despliega: que quien integra sepa qué se construyó y cómo, y se
quede con ese contexto aunque mañana no use QDD. Las preguntas no son un trámite para QDD; comprueban que el relato se
leyó y se entendió.

Antes de integrar a main un PR que trae algo nuevo, la IA deja un relato de qué construyó y cómo, y la persona responde
una tarjeta: qué cambia (antes y ahora, con un ejemplo), para qué y una pregunta de alternativas sobre lo que ella ve. La tarjeta se entiende sola,
hoy o en 3 meses, y su pregunta o la de reserva cita una decisión que la IA tomó sola. El relato completo queda detrás
de «Explícame» (desde el 2026-12-06; antes eran de 3 a 5 preguntas después de leer el relato, ver abajo). Salen de la ficha y del diff, y cada una cita su evidencia. El merge corre recién cuando
las responde bien. Si falla una, ve por qué, con la evidencia, y recibe otra pregunta sobre el mismo punto. El relato
queda en el commit de merge, junto al código.

## Problema

- **El código lo escriben y lo revisan IAs:** la ficha la aprueba una persona, pero nada muestra que entendió lo que
  quedó. Con el modo goal, un merge puede correr sin que nadie lo lea.
- **Aprobar no es entender:** el pedido de merge se confirma con un clic. El motivo dice qué se integra, pero no
  comprueba que la persona sepa qué cambia para el negocio, qué no se puede romper ni qué pasa cuando algo falla.
- **Lo que no se entiende no se puede mantener:** cuando algo falla en producción, la persona tiene que saber qué decidió
  la IA y por qué. Hoy lo descubre leyendo la ficha después.
- **El contexto queda en la IA y en QDD:** la conversación donde se decidió se pierde al cerrar la consola, y la ficha
  dice qué se promete, no cómo se llegó. Quien despliega se queda sin el porqué.

## Diseño

**El relato: qué se construyó y cómo**

La IA que deja el merge lo escribe con cinco partes, en lenguaje de quien no vio la conversación:
- **Qué se construyó:** qué cambia para quien lo usa.
- **Cómo:** las piezas, por dónde pasa un caso real y cómo se probó, con un diagrama C4 (abajo).
- **Lo que decidió sola:** cada decisión que tomó sin preguntar, con su porqué (en el PR #365, dejar la fase 1 sin tool
  MCP porque la lista de tools estaba en su tope).
- **Lo que descartó:** las alternativas y por qué no.
- **Lo que no pudo verificar:** lo que queda sin medir o sin probar de verdad.

**El C4 del nivel tocado.** El modelo C4 (Simon Brown) explica un sistema en cuatro zooms: contexto (el sistema, quién
lo usa y con qué sistemas externos habla), contenedores (lo que corre por separado: procesos, apps, bases de datos),
componentes (los módulos dentro de un contenedor) y código. El «cómo» trae un diagrama Mermaid del nivel que el PR
cambió: contexto si suma un sistema externo, contenedores si suma un proceso o servicio, componentes si suma un
módulo. QDD revisa que empiece con `C4Context`, `C4Container` o `C4Component` según el nivel, que tenga al menos una
relación `Rel` y que nombre algo del PR (una ficha nueva o cambiada, o la carpeta o el archivo de una línea cambiada).
No juzga el dibujo. GitHub lo dibuja en el PR, y una pregunta puede ser sobre una de sus flechas.

QDD revisa que estén las cinco partes y que ninguna esté vacía («nada» vale si se dice). El relato va en la descripción
del PR y, al integrar, en el mensaje del commit de merge, con «Entendido: 4 de 4 (1 con reserva)». Así viaja con el
código: se lee en GitHub, en `git log` y en `git blame` de cualquier línea, sin QDD. Lo eligió la persona (2026-11-29).

**Qué cuenta como nuevo**

Lo decide QDD comparando el PR con su base, sin juicio de la IA:
- una ficha nueva en `.qdd/project/modules/`;
- una ficha aprobada cuyo objetivo, decisiones o invariantes cambiaron;
- un PR cuyo título empieza con `feat`.

Un `fix`, `chore`, `docs` o `test` que no toca fichas integra como hoy. Cada proyecto lo activa en su configuración
(`comprension: activa`); se prueba primero en qdd.

**Quién escribe las preguntas**

- **La IA que deja el pedido de merge:** las escribe con `qdd comprension preparar --pr N <archivo>`, porque es la que
  tiene el contexto. QDD no gasta tokens propios. Por MCP no hay una tool aparte: la lista de tools ya está en su tope
  de 16.000 caracteres, así que en la fase 2 las preguntas viajan como parámetro del pedido de merge
  (`qdd_consola_pedir`).
- **Un punto por idea:** cada punto tiene dos preguntas, la principal y la de reserva, para que un error tenga otra
  pregunta sin esperar a la IA.
- **Cada pregunta trae:**
  - su tipo (`negocio` o `tecnico`);
  - el texto;
  - 4 alternativas y cuál es la correcta;
  - el porqué, que se muestra después de responder;
  - la evidencia: una invariante o decisión de la ficha, o un `archivo:línea` del diff.
  - la explicación, que la persona abre con «Explícame» antes de responder: qué cambió, qué significan los términos y
    por qué importa, en palabras simples y sin nombrar la correcta (la persona, 2026-12-05: «queda muy críptico»).
- **Sobre el relato:** al menos un punto pregunta por algo de «lo que decidió sola», con una decisión de la ficha como
  evidencia.
- **Socráticas, no de memoria:** las preguntas piden razonar sobre una consecuencia («si el teléfono manda con una clave
  vieja, ¿qué ve la persona?»), no recordar un nombre. Las de negocio salen de `objetivo_operativo`; las técnicas, de
  `objetivo_tecnologico` y del diff.

**Lo que QDD revisa al recibirlas** (determinista; si algo falla, rechaza con el motivo):
- una tarjeta: un punto de negocio que nombra una ficha del PR si trae fichas nuevas o cambiadas, con para qué es
  antes (hasta 160 caracteres), ahora (hasta 200), para qué (hasta 160) y la pregunta (hasta 200);
- que la tarjeta se entienda sola en 3 meses: ni sus secciones, ni sus alternativas, ni sus explicaciones nombran el día
  («hoy», «ayer»), la conversación («en el chat», «tu comentario») o un código (`#N`, `FND-N`, una ruta, un hash) fuera
  de lo citado entre «» o comillas invertidas; los códigos van en la evidencia;
- 4 alternativas distintas, una sola correcta, y ninguna de dos o más palabras escrita tal cual en el texto de la
  pregunta (una de una palabra, como «Sí», aparece por azar);
- la reserva no repite el texto de la principal;
- cada pregunta trae su explicación, y la explicación no nombra la correcta;
- la evidencia existe: la invariante está en la ficha del PR o la línea está en el diff;
- la correcta no es la más larga en más de la mitad de las preguntas (la pista más común de una pregunta mal hecha).

QDD baraja el orden de las alternativas. Las respuestas correctas no llegan al panel ni al relay hasta que la persona
responde.

**Dónde las responde**

- **En el panel:** el pedido de merge muestra «Antes de integrar: 4 preguntas» y, al abrirlo, las preguntas una a una
  con botones. Al terminar, el botón de ejecutar se habilita.
- **«Explícame»:** junto a cada pregunta, un botón abre su explicación y vuelve a mostrar el relato, que antes
  desaparecía después de «Leído». Abrirlo no cuenta como respuesta.
- **En el teléfono:** las mismas preguntas, con las mismas alternativas, viajan como las del pedido (fase 3).
- **Al fallar:** se muestra la correcta, el porqué y la evidencia, y llega la pregunta de reserva del mismo punto. Si
  también falla, el punto queda «sin entender» y el merge no corre. El botón «Explícamelo» le pide a la consola que lo
  explique y que deje un punto nuevo.
- **Nunca pasa solo:** no hay tiempo de espera ni respuesta por defecto.

**Quién puede responder**

- **Solo la persona:** el modo goal nunca responde estas preguntas ni ejecuta un merge que las tiene pendientes. Sigue
  con el resto de la cola y deja el merge esperando.
- **Las teclas de otra consola no cuentan:** la respuesta tiene que venir de un clic en el panel o del teléfono, igual
  que en un pedido.

**Qué queda registrado**

- **Un registro por PR:** en `~/.local/share/qdd/comprension/`, con cada punto, los intentos, el dispositivo y la hora.
  `qdd comprension estado` lo muestra.
- **`qdd doctor`:** avisa de un PR nuevo integrado sin pasar las preguntas (por ejemplo, mergeado desde GitHub), con su
  número. No lo bloquea, porque fue la persona.
- **El commit de merge:** lleva el relato y «Entendido: 4 de 4 (1 con reserva)». Las preguntas y las respuestas quedan
  en el PC de la persona; no se versionan porque el repositorio puede ser público y regalarían las respuestas.

## Lo que no se puede romper

- Con las preguntas activadas, un merge de algo nuevo no corre desde el panel sin todos los puntos respondidos.
- El modo goal no responde ni salta las preguntas.
- Las respuestas correctas no salen al panel ni al relay antes de que la persona responda.
- Un PR que no trae nada nuevo integra igual que hoy.
- El relato de un PR integrado con preguntas queda en su commit de merge.

## Riesgos

- **Preguntas fáciles:** la IA puede escribir alternativas obvias. La evidencia obligatoria y el largo de la correcta lo
  frenan solo en parte. En qdd medimos cuántas se aciertan al primer intento: si son casi todas, endurecemos la guía.
- **Más espera para integrar:** con goal, un merge nuevo espera a la persona. Es el costo de entender; los fixes no
  esperan.
- **Cansancio:** si las preguntas llegan con cada PR pequeño, se responden sin leer. Por eso son pocas y solo para lo
  nuevo.

## Alternativas

- **Antes de cada commit nuevo:** la IA hace muchos commits al día y quedaría esperando a mitad del trabajo. La persona
  eligió integrar.
- **Al aprobar la ficha:** comprueba que se entiende el plan, no lo que quedó.
- **Respuesta abierta juzgada por una IA:** más profunda, pero no es determinista, gasta tokens y cuesta en el teléfono.
- **Solo un aviso:** no garantiza que se respondió.
- **El relato solo en QDD o versionado en `.qdd/`:** solo en QDD, el contexto depende de QDD, que es lo que la persona
  quiere evitar; versionado con las preguntas, regala las respuestas a quien venga después.

## Lo que no entra

- Un puntaje por persona o un ranking.
- Preguntas para cada persona de un equipo: la primera versión pregunta a quien confirma el merge.
- Bloquear un merge hecho fuera de QDD (GitHub, terminal): solo lo avisa `qdd doctor`.

## Fases

1. **Preparar y revisar:** `qdd comprension preparar` con la revisión determinista, la detección de lo nuevo en el PR,
   el registro y `qdd comprension estado`.
2. **Panel y relato (hecho, 2026-11-29):** el relato y las preguntas como parámetros del pedido de merge (`qdd_consola_pedir`); el panel
   muestra primero el relato y después las preguntas, con el bloqueo del botón, «Explícamelo» y goal que no las salta.
   El relato va a la descripción del PR y al commit de merge. Se usa en qdd midiendo los aciertos al primer intento.
3. **Teléfono:** las preguntas en QDD Móvil, consensuado con qdd-movile.
4. **Para todos:** `qdd doctor` avisa lo integrado sin preguntas, y `qdd init` ofrece la opción después de medirla en qdd.

### Lo que quedó distinto en la fase 2

- **«Explícamelo» todavía no es un botón:** un punto sin entender deja el merge bloqueado con el texto «pídele a la IA
  que te lo explique y prepare uno nuevo». Preparar las preguntas de nuevo empieza de cero.
- **Un merge que qdd ofrece solo (🔀 Mergear #N)** pide preguntas solo si la IA las preparó. Que `qdd doctor` avise lo
  integrado sin ellas queda para la fase 4.
- **Sin activación por proyecto todavía:** las preguntas aplican cuando la IA las prepara. Que un proyecto las exija
  para todo merge nuevo (`comprension: activa`) queda para la fase 4, junto con `qdd init`.
- **En el teléfono (fase 3, lado del PC, 2026-12-05; falta el acuerdo y la app de qdd-movile):** la acción del pedido
  lleva `comprension` (la misma vista del panel, con sus textos ocultados y sin la correcta de la pregunta pendiente).
  La app responde con la acción firmada `comprender:pedido:<N>:<leido|índice>`, que cuenta como un clic de la persona
  (`dispositivo: telefono`); una respuesta fuera de orden se rechaza sin anotar nada. Una app que no conoce el campo
  sigue viendo el merge bloqueado, con su motivo. Lo pidió la persona desde el teléfono: «todo en tu panel no lo puedo
  aceptar».
- **La IA no puede responderlas:** la puerta `persona` rechaza siempre `qdd consola comprension`, el botón del panel.

### La tarjeta (2026-12-06)

Con diez PR en fila, la persona tenía unas 30 preguntas delante y no se entendían: «son muchas para 10 PR, no se
entienden; deberían ser autoexplicativas con un formato definido, condensando la información en secciones que permitan
diferir el objetivo, cuál es la pregunta y qué esperas de mí, siempre asegurando que lo pueda entender cualquier
persona, si lo ve hoy o en 3 meses más». El modo goal eligió la opción recomendada que leía ese mensaje: una tarjeta por
PR.

- **Una tarjeta por PR**, de negocio, con secciones fijas: «Qué cambia» (antes y ahora, con un ejemplo), «Para qué» y
  «La pregunta», sobre lo que la persona ve o hace, no sobre cómo funciona por dentro. Si falla, llega la reserva, con
  las mismas secciones de arriba. Lo técnico queda en el relato y en el PR.
- **El estilo lo eligió la persona:** la primera versión («Para qué es», «La pregunta», «Qué espero de ti») no la
  entendió; viendo la misma tarjeta escrita de tres formas eligió «antes y ahora». En ese estilo, «Ahora» explica lo
  que la pregunta comprueba: la pregunta confirma que se entendió el cambio, no busca pillar.
- **«Qué espero de ti» arriba, fijo:** la persona no sabía que la pregunta era para mostrar que entendió. qdd pone
  arriba de toda tarjeta el mismo texto: confirmar que se entiende qué cambia, la respuesta está en «Qué cambia» y no
  es un examen. Con eso y una pregunta sobre qué cambia, respondió 9 de 9.
- **Sin «Leído»:** la tarjeta se responde de entrada; el relato se abre con «Explícame», junto a la explicación. Un
  cliente que todavía manda «leído» no falla.
- **La regla de los 3 meses** es determinista: QDD no juzga si se entiende, rechaza lo que con seguridad no se entiende
  solo (el día, el chat, un código) y lo que no cabe de un vistazo.
- **Lo que se descartó:** una tarjeta por cadena de PR (cubre demasiado en una pregunta) y mantener hasta 3 por PR con el
  formato nuevo (igual de largo que antes).
