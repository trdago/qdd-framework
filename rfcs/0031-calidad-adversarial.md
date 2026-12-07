# RFC 0031: calidad adversarial

**Estado:** propuesto (2026-12-07). La persona pidió escribirlo. Cada fase que gaste uso de Claude espera su
aprobación, con el costo a la vista.

**Origen:** la persona, 2026-12-07: «¿conoces el concepto de pruebas adversarial? ¿tiene sentido que lo agreguemos para
asegurar calidad en QDD?». Antes, el mismo día: «siempre primero es la calidad, sin calidad no sirven las mejoras».

## Resumen

Hoy la misma IA escribe el código y las pruebas que lo demuestran. Si entiende mal el pedido, las pruebas nacen con el
mismo error. Si una prueba le estorba, la cambia. Una prueba adversarial la escribe o la ejecuta alguien que **intenta
romper** el cambio, sin compartir los supuestos de quien lo hizo.

Este RFC lo trae a QDD en cuatro fases, de la más barata a la más cara. Cada una se mide antes de seguir: primero
calidad, después tiempo y costo.

## Problema

- **El caso que lo motiva (RFC 0030, repetición 5).**
  - Con QDD, la sesión 5 agregó `exportar_csv` sin anotar su formato en la ficha.
  - La sesión 10 agregó una columna al CSV y cambió su propia prueba para que pasara.
  - `qdd audit` aprobó las dos, y el formato quedó roto 9 sesiones.
  - Lo detectaron las **pruebas ocultas** del experimento. Las escribió otro, sin ver el código, a partir de lo que se
    pidió. Eso ya es una prueba adversarial, y vio lo que QDD no vio.
- **FND-379 tapa este caso, no la causa.** HEART-05 y HEART-06 avisan cuando falta la ficha o cuando cambia una prueba
  que ya existía. No dicen si las pruebas nuevas son buenas: una prueba débil, escrita por quien escribió el código,
  pasa igual.
- **Contar pruebas no es medir pruebas.** En la serie 1 del RFC 0030, QDD deja más pruebas que Claude solo (224 contra
  138), pero nada dice cuántos errores atraparía cada una.

## Diseño

### Fase 1 · Mutantes sobre lo que cambió (determinista, sin IA)

`qdd mutantes [rutas]` mete errores pequeños en las líneas que cambiaron y corre las pruebas de la ficha del módulo
(`pruebas.comandos`). Si las pruebas siguen pasando con el error puesto, el mutante **sobrevivió**: esa línea no está
protegida.

- **Operadores de texto, no de un lenguaje.** Invertir una comparación (`<` ↔ `<=`, `==` ↔ `!=`), cambiar `+` por `-`
  o `true` por `false`, cambiar un número, borrar una línea que no es una declaración. Así funciona en cualquier
  lenguaje sin instalar nada. Un mutante que no compila o no carga no cuenta como atrapado: se informa aparte.
- **Solo el cambio.** Se mutan las líneas de `git diff HEAD` y, en un PR, las de la rama contra su base. Hay un tope de
  mutantes por corrida y de tiempo por mutante, para que cueste segundos o pocos minutos.
- **Determinista y diagnosticable.** La misma entrada da los mismos mutantes, en el mismo orden. Cada sobreviviente
  sale con `archivo:línea`, la mutación y el comando que lo dejó pasar, para reproducirlo a mano.
- **Medición sin gastar uso.** Se corre sobre los proyectos que ya dejó el RFC 0030: repeticiones 1 a 5, con y sin
  QDD. Responde una pregunta concreta: ¿las pruebas con QDD atrapan más mutantes que las de Claude solo, o solo son más?

### Fase 2 · El audit lo recomienda

Con la fase 1 medida, `qdd audit` recomienda (sin bloquear) cuando un mutante sobrevive en una línea que cambió y su
ficha tiene una invariante sobre ese código. Pasa a bloquear solo si una repetición muestra que mejora la calidad sin
meter ruido.

### Fase 3 · Quien prueba no es quien construye

Un segundo agente recibe **solo el pedido y la ficha** (objetivo, decisiones, invariantes). No ve el código ni las
pruebas del primero, y escribe pruebas que intentan romper lo prometido.

- Cada prueba suya que falla es un finding, con su regresión.
- Cada invariante queda citada (`contrato: <ficha>#<id>`) por una prueba que no escribió el autor.
- Es llevar al proyecto lo que hacen las pruebas ocultas del experimento.
- Cuesta uso: se estima entre 20 y 40 % más por sesión. Se mide con una repetición completa del RFC 0030 (unos
  US$ 10), como pedido que la persona confirma. Vale si baja las regresiones, aunque suba el costo.

### Fase 4 · Revisión adversarial antes del merge

Antes de pedir el merge, un revisor sin el contexto del autor busca qué puede romper el cambio, y QDD lo registra en el
PR. Si encuentra algo real, es un finding y el merge espera. Hoy existe en parte (`/code-review`); falta que el método
lo pida y deje su rastro.

## Relación con otras propuestas

- **Editar fichas por dirección** (idea de la persona, 2026-12-07). La IA diría solo «qué y dónde», y una herramienta
  determinista escribiría y devolvería el bloque de arriba para verificar. Apunta a lo mismo que este RFC: que la IA no
  pueda saltarse ni acomodar lo ya prometido. Va en su propio RFC.
- **RFC 0030** es la vara. Cada fase se juzga con sus índices: primero pedidos hechos, aceptación, regresiones y
  pruebas; después tiempo y costo.

## Alternativas descartadas

- **Usar como base una herramienta de mutantes por lenguaje** (Stryker, mutmut, go-mutesting). Son más completas, pero
  atan QDD a una herramienta por lenguaje y a instalarla en cada proyecto. Quedan como opción: si el proyecto ya tiene
  una, la fase 1 puede usarla.
- **Bloquear desde el primer día.** Un mutante equivalente (uno que no cambia el comportamiento) o una prueba lenta
  frenarían commits legítimos. Primero se mide el ruido.
- **Pedirle a la misma IA que «piense como atacante».** Comparte el contexto y los supuestos de quien escribió el
  código, así que no es adversarial.

## Lo que no entra

- Pruebas de seguridad ofensivas (pentest, inyección de prompts): son otra disciplina y otro RFC.
- Cambiar el modelo o el esfuerzo según la fase.

## Fases

1. `qdd mutantes` sobre el cambio, con sus pruebas, y medición sobre los proyectos del RFC 0030. No gasta uso.
2. Recomendación en el audit, medida en una repetición.
3. Agente que prueba sin ver el código, medido en una repetición (pedido con su costo).
4. Revisión adversarial registrada antes del merge.
