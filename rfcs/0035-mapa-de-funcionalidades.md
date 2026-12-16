# RFC 0035: el mapa de funcionalidades, siempre al día

**Estado:** propuesto (2026-12-15).

**Origen:** la persona, 2026-12-15: equipos de ingeniería grandes mantienen en cada proyecto un mapa de funcionalidades,
«para que tenga un mapa actualizado de cómo funciona desde el punto de vista del usuario; quizás usando flujos los
podemos generar». El modo goal eligió escribir el RFC antes de construir nada (la opción recomendada).

## Resumen

Cada proyecto tiene un flujo especial, el **mapa**. Cada nodo es una funcionalidad dicha como la vive quien usa el
producto («la persona aprueba un pedido desde el teléfono»), agrupada por recorrido. El nodo apunta a las promesas que
la cumplen (invariantes de las fichas, `ficha#id`) y de ahí sale todo lo demás, sin que nadie lo escriba dos veces:

- dónde vive en el código: las rutas de esas fichas;
- cómo se sabe que funciona: las pruebas que citan esas promesas;
- cuándo llegó o cambió: la versión y los findings de esas promesas.

`qdd doctor` y `qdd audit` avisan cuando el mapa se desfasa: una promesa nueva que ningún nodo cubre, o un nodo que
apunta a una promesa que ya no existe. La IA propone los nodos y la persona los aprueba, para que el mapa hable en su
idioma y no en el del código.

## Problema

Hoy QDD sabe mucho de cada módulo y poco del producto entero:

- Las fichas dicen qué promete cada módulo, pero en el idioma del código y repartido en 44 fichas. Nadie puede leer
  319 invariantes para saber qué hace QDD.
- Los flujos dibujan bien un recorrido, pero se escriben a mano y nada avisa cuando el código los deja atrás. Hay uno
  solo, y es una propuesta.
- Quien llega al proyecto (una persona o una sesión nueva de la IA) no tiene dónde ver qué hace el producto, qué parte
  está rota hoy y qué cambió en la última versión. Es justo lo que hace falta para evolucionar un proyecto sin repetir
  fallas y con relevo.

## Medición previa (sin gastar uso)

Sobre QDD mismo, el 2026-12-15:

| | Cantidad |
|---|---|
| Fichas aprobadas | 44 |
| Invariantes en ellas | 319 |
| Invariantes citados por al menos una prueba | 318 |
| Invariantes que ya hablan de la persona, el panel o el teléfono (búsqueda de palabras) | ~111 |
| Flujos guardados | 1 |

- El estado de cada nodo se puede calcular para casi todo: 318 de 319 promesas tienen prueba.
- Un nodo por invariante serían 319 nodos: demasiado para leer. Agrupar es necesario; un tercio de las promesas ya
  está escrito desde el usuario y sirve de semilla para los nombres.
- La fase 1 mide cuántos nodos salen y cuántas promesas quedan sin nodo antes de exigir nada.

## Diseño

### El mapa es un flujo

Se guarda como cualquier flujo, en `.qdd/project/flujos/mapa.yaml`, y se ve en la pestaña Flujos del panel y en el
teléfono, con lo que ya existe: grupos por recorrido, niveles, comentarios, ítems y propuestas.

Cada nodo gana un campo, `promesas`, con los invariantes que la funcionalidad cumple:

```yaml
- id: aprobar-desde-el-telefono
  tipo: resultado
  grupo: telefono
  nombre: La persona aprueba un pedido desde el teléfono
  promesas: [remoto#549ed912, estado#6730bbfa]
```

El mapa no copia nada de las fichas: lo que muestra de cada nodo se calcula al leerlo.

### Lo que se calcula de cada nodo

- **Estado:** ✅ si todas sus promesas tienen prueba y la última vez que corrieron pasaron; ❌ si alguna falló;
  «sin medir» si falta prueba o resultado. Nunca se inventa un ✅. QDD hoy no guarda el resultado de cada prueba,
  solo qué suites enteras pasaron con qué archivos (RFC 0020). Por eso la fase 1 dice «con prueba», «sin prueba»,
  «sin promesas» o «desfasado» (cita una promesa que ya no existe), y el ✅ / ❌ llega cuando se guarde el
  resultado por prueba.
- **Dónde vive:** las fichas de sus promesas, con sus rutas.
- **Desde cuándo:** la primera versión que trajo cada promesa y la última que la cambió, de git.

### Al día, de forma determinista

Dos reglas, que corren al final de la revisión, como el resto (nunca antes de editar):

- **MAP-01, promesa sin mapa:** un invariante agregado después de que existe el mapa que ningún nodo cita. Dice cuál y
  sugiere el nodo más parecido por grupo y por ficha.
- **MAP-02, mapa desfasado:** un nodo cita una promesa que ya no existe (se borró o cambió de id).

`qdd doctor` las lista y `doctor --fix` arregla lo que es mecánico: si una promesa cambió de id y su texto calza con
una sola de la misma ficha, cambia la cita.

### Quién lo escribe

- **Primera vez:** `qdd mapa proponer` arma un borrador: un nodo por grupo de promesas de la misma ficha que hablan del
  usuario, con un nombre en lenguaje de la persona que escribe la IA. Llega como propuestas a «Para ti», con el
  mecanismo del RFC 0025, y la persona aprueba, cambia o descarta cada una.
- **Después:** cuando MAP-01 avisa, la IA propone dónde va la promesa nueva y la persona lo aprueba. La IA nunca
  cambia el mapa sin esa aprobación, igual que con las fichas.

### La evolución

`qdd mapa cambios <desde> [<hasta>]` dice, entre dos versiones, qué funcionalidades llegaron, cuáles cambiaron (una de
sus promesas cambió) y cuáles se rompieron. Va en las notas de cada versión y en la pestaña del mapa.

### La política

`mapa_de_funcionalidades`, encendida por defecto como el resto de las reglas de calidad. Un proyecto sin mapa no ve
avisos: las reglas empiezan cuando existe `mapa.yaml`. Con `false` no corren.

## Alternativas

- **Un documento en markdown:** se lee bien, pero nada avisa cuando queda viejo. Es lo que el mapa quiere evitar.
- **Un nodo por invariante, generado solo:** siempre al día, pero 319 nodos en el idioma del código no son un mapa.
- **Que el mapa reemplace al objetivo operativo de las fichas:** las fichas siguen siendo la fuente de las promesas; el
  mapa solo las agrupa como las vive el usuario.

## Preguntas abiertas (con la opción recomendada)

1. **¿MAP-01 bloquea o avisa?** Recomendado: avisa en la fase 1 y bloquea desde la fase 2, cuando la medición diga
   cuántas promesas nuevas quedan sin nodo en una semana de trabajo.
2. **¿Toda promesa necesita nodo?** Recomendado: no. Una promesa interna (de formato, de un archivo) se marca
   `interna` en la ficha y MAP-01 no la pide; solo las que se ven desde afuera van al mapa.
3. **¿Un mapa por proyecto o varios?** Recomendado: uno, con grupos por recorrido. Varios mapas vuelven a repartir lo
   que se quería juntar.

## Lo que no entra

- Dibujar pantallas o maquetas: el mapa dice qué hace el producto, no cómo se ve.
- Medir el uso real de cada funcionalidad (analítica): sería otra fuente de datos y otro RFC.
- Generar el mapa de un proyecto sin fichas: sin promesas no hay de dónde calcular el estado.

## La medición de la fase 1b (2026-12-15)

Sobre una copia de QDD, con las 44 fichas de la rama:

| Medida | Valor |
|---|---|
| Promesas de fichas aprobadas | 325 |
| Las que hablan de quien usa el producto (búsqueda de palabras de `qdd mapa proponer`) | 117, en 28 fichas |
| Internas, que sin `--todas` no piden nodo | 208 |
| Ficha con más promesas que se ven desde afuera | estado, 21; luego remoto 12, flujo 11, goal 10 |
| Con un nodo por ficha (28 nodos, 117 promesas): nodos con prueba | 28 de 28 |
| Promesas con fecha de origen en git / con versión | 114 / 111 de 117 |
| `qdd mapa` con ese mapa | 2,7 s |
| `qdd mapa revisar` (corre en `qdd audit`) con ese mapa / sin mapa | 0,17 s / 0,03 s |

- Un nodo por ficha da un mapa de 28 nodos: se lee. Las fichas grandes (estado, remoto, flujo, goal) conviene
  partirlas en dos o tres funcionalidades cada una; `qdd mapa proponer` deja a la IA partir el grupo.
- Tres promesas no encuentran su origen porque el YAML las guarda con comillas escapadas: quedan sin fecha, no con una
  inventada.
- `qdd mapa revisar` empezó en 2,7 s porque buscaba las pruebas y el origen de cada promesa, que los avisos no usan; se
  separó antes de integrar.

## Fases

1. Por partes:
   - 1a (construida, 2026-12-15): el campo `promesas` en los nodos; `qdd mapa [--json]` con el estado (con o sin
     prueba, sin promesas, desfasado), las fichas y las rutas de cada nodo; `qdd mapa revisar`; y MAP-01 y MAP-02 como
     aviso en `qdd audit` bajo `mapa_de_funcionalidades`.
   - 1b (construida, 2026-12-15): desde cuándo (fecha y primera versión, de git), `qdd mapa proponer` y las
     propuestas `agregar` y `modificar` con `promesas`, que la persona ve antes de aprobar. Medida sobre una copia de
     QDD (abajo). Falta que la persona apruebe los nodos del mapa de QDD.
2. El resultado de cada prueba guardado al correr, para pasar de «con prueba» a ✅ / ❌. MAP-01 bloquea bajo `mapa_de_funcionalidades` si la medición lo justifica, y `doctor --fix` arregla las citas.
3. `qdd mapa cambios` y el mapa en las notas de cada versión.
