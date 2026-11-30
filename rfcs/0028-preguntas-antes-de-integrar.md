# RFC 0028: preguntas socráticas antes de integrar lo nuevo

**Estado:** aceptado (2026-11-29). La persona eligió el momento (al integrar a main) y el formato (alternativas con
explicación), y aceptó el resto como lo propuso la IA.

**Origen:** la persona, 2026-11-29: «integrar un método socrático antes de subir un commit cuando es algo nuevo:
preguntas que tiene que pasar el humano para garantizar que entendió lo que se creó a nivel de negocio y técnico».

## Resumen

Antes de integrar a main un PR que trae algo nuevo, la persona responde de 3 a 5 preguntas de alternativas sobre lo que
se construyó: la mitad de negocio y la mitad técnicas. Salen de la ficha y del diff, y cada una cita su evidencia. El
merge corre recién cuando las responde bien. Si falla una, ve por qué, con la evidencia, y recibe otra pregunta sobre el
mismo punto.

## Problema

- **El código lo escriben y lo revisan IAs:** la ficha la aprueba una persona, pero nada muestra que entendió lo que
  quedó. Con el modo goal, un merge puede correr sin que nadie lo lea.
- **Aprobar no es entender:** el pedido de merge se confirma con un clic. El motivo dice qué se integra, pero no
  comprueba que la persona sepa qué cambia para el negocio, qué no se puede romper ni qué pasa cuando algo falla.
- **Lo que no se entiende no se puede mantener:** cuando algo falla en producción, la persona tiene que saber qué decidió
  la IA y por qué. Hoy lo descubre leyendo la ficha después.

## Diseño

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
- **Socráticas, no de memoria:** las preguntas piden razonar sobre una consecuencia («si el teléfono manda con una clave
  vieja, ¿qué ve la persona?»), no recordar un nombre. Las de negocio salen de `objetivo_operativo`; las técnicas, de
  `objetivo_tecnologico` y del diff.

**Lo que QDD revisa al recibirlas** (determinista; si algo falla, rechaza con el motivo):
- de 3 a 5 puntos, con al menos uno de negocio y uno técnico, y al menos uno por ficha nueva o cambiada;
- 4 alternativas distintas, una sola correcta, y ninguna de dos o más palabras escrita tal cual en el texto de la
  pregunta (una de una palabra, como «Sí», aparece por azar);
- la reserva no repite el texto de la principal;
- la evidencia existe: la invariante está en la ficha del PR o la línea está en el diff;
- la correcta no es la más larga en más de la mitad de las preguntas (la pista más común de una pregunta mal hecha).

QDD baraja el orden de las alternativas. Las respuestas correctas no llegan al panel ni al relay hasta que la persona
responde.

**Dónde las responde**

- **En el panel:** el pedido de merge muestra «Antes de integrar: 4 preguntas» y, al abrirlo, las preguntas una a una
  con botones. Al terminar, el botón de ejecutar se habilita.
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
- **El motivo del merge:** cuando pasa, dice «Entendido: 4 de 4 (1 con reserva)».

## Lo que no se puede romper

- Con las preguntas activadas, un merge de algo nuevo no corre desde el panel sin todos los puntos respondidos.
- El modo goal no responde ni salta las preguntas.
- Las respuestas correctas no salen al panel ni al relay antes de que la persona responda.
- Un PR que no trae nada nuevo integra igual que hoy.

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

## Lo que no entra

- Un puntaje por persona o un ranking.
- Preguntas para cada persona de un equipo: la primera versión pregunta a quien confirma el merge.
- Bloquear un merge hecho fuera de QDD (GitHub, terminal): solo lo avisa `qdd doctor`.

## Fases

1. **Preparar y revisar:** `qdd comprension preparar` con la revisión determinista, la detección de lo nuevo en el PR,
   el registro y `qdd comprension estado`.
2. **Panel:** las preguntas como parámetro del pedido de merge (`qdd_consola_pedir`), en el panel, con el bloqueo del
   botón, «Explícamelo» y goal que no las salta. Se usa en qdd midiendo los aciertos al primer intento.
3. **Teléfono:** las preguntas en QDD Móvil, consensuado con qdd-movile.
4. **Para todos:** `qdd doctor` avisa lo integrado sin preguntas, y `qdd init` ofrece la opción después de medirla en qdd.
