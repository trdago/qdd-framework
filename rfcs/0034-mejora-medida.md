# RFC 0034: lo nuevo y la mejora, y una mejora siempre medida

**Estado:** fases 2 y 3 construidas (2026-12-12): el campo `mejoras`, MED-01, MED-02, la política `mejora_medida` y
`qdd_sprint`, que pregunta nueva o mejora. La fase 2 pasó por su propia regla: tocó código de cuatro fichas y cada una
sumó su promesa. Falta la fase 4: medir una semana de uso.

**Origen:** la persona, 2026-12-12: «me gustaría que qdd pudiera determinar si es funcionalidad nueva o es mejora de
funcionalidad; si es mejora se tiene que medir la mejora y dejar registro de lo que significó la mejora documentado».
Eligió el criterio por ficha y que una mejora sin medición frene el audit final («Por ficha, frena sin medir»).

## Resumen

Al final de un cambio, `qdd audit` mira el código que cambió dentro de las rutas de una ficha aprobada. Si el cambio no
es un arreglo, la ficha tiene que decir qué fue:

- **Funcionalidad nueva:** la ficha suma una promesa (un invariante). Si la promesa es de un módulo nuevo, es una ficha
  nueva.
- **Mejora:** la ficha suma un registro en `mejoras`, con qué mejoró, cómo se midió, el valor de antes, el de después,
  que la calidad se mantuvo y qué significa para quien usa el módulo.

Si no hay ninguna de las dos, el audit no pasa (MED-01-SIN-DECLARAR) y dice cómo declararlo. Si hay un registro de
mejora incompleto, tampoco pasa (MED-02-MEJORA-SIN-MEDIR). La revisión es al final, como pide el diseño del método:
nunca frena antes de editar.

## Por qué no basta con deducirlo del diff

Se midió en los últimos 300 PRs integrados del repositorio de QDD (desde el 2026-11-05):

| Criterio | Nueva | Arreglo | Mejora | Sin código |
|---|---|---|---|---|
| Archivo o definición pública nueva = nueva | 163 | 53 | 5 | 79 |
| Ficha o invariante nuevo = nueva | 67 | 111 | 43 | 79 |

Con el primer criterio casi todo es «nueva», porque una mejora también agrega funciones. Con el segundo, 43 PRs quedan
como mejora, pero al leer sus títulos muchos son funcionalidades nuevas que no anotaron su promesa en la ficha, como un
detector nuevo o una tecla nueva del panel. La intención solo la sabe quien hizo el cambio. Lo que QDD sí puede exigir
de forma determinista es que esa intención quede escrita en la ficha, de una de las dos formas, antes del commit.

Con esta regla, esos 43 PRs habrían tenido que declararse. Los que eran nuevos habrían dejado su promesa escrita, que
es justo lo que faltó en la parte 2 del RFC 0030: ninguna ficha decía para qué servía la marca de sonda.

## Qué cuenta como arreglo y qué no se mira

- **Arreglo:** el cambio agrega o modifica un finding en `.qdd/project/findings/`. Ya tiene su prueba de regresión
  por el método.
- **No se mira:** un cambio sin código (documentación, pruebas, fichas, datos de QDD) y el código fuera de toda ficha
  aprobada (eso ya lo cuida HEART-03).

## El registro de una mejora

```yaml
mejoras:
    - fecha: 2026-12-12
      que: el aviso del análisis se arma tres veces más rápido
      metrica: milisegundos por aviso
      antes: 120
      despues: 40
      como: go test -run '^$' -bench Aviso ./internal/avisos
      calidad: pasan las mismas pruebas, sin regresiones
      significa: el resumen diario de 50 avisos sale en 2 s y no en 6
```

- `antes` y `despues` son números de la misma métrica, medidos con el mismo comando (`como`): `antes` sobre el commit
  anterior y `despues` sobre el cambio.
- `calidad` es obligatorio. Una mejora de costo o de tiempo solo cuenta si las tareas terminadas y las regresiones
  quedan iguales.
- `significa` traduce el número a lo que gana quien usa el módulo. Es lo que la persona lee.
- El registro vive en la ficha, así que la próxima sesión ve qué se mejoró, cuánto y cómo volver a medirlo.

## Reglas

| Regla | Cuándo | Efecto |
|---|---|---|
| MED-01-SIN-DECLARAR | Código cambiado dentro de una ficha aprobada, sin finding, sin invariante nuevo y sin registro de mejora nuevo | Frena |
| MED-02-MEJORA-SIN-MEDIR | Un registro de mejora nuevo al que le falta un campo, o con `antes` o `despues` que no son números | Frena |

Las dos vienen encendidas (`mejora_medida`, como las demás reglas de calidad) y se apagan con `mejora_medida: false`.
`qdd doctor` avisa que está encendida y cómo apagarla. En adopción gradual se recomiendan mientras el proyecto no nombre
la política.

## `qdd sprint`

El sprint pregunta primero si es funcionalidad nueva o una mejora, con la ficha del módulo a la vista. Si es mejora,
pide la métrica y el comando antes de empezar, para medir el «antes» sobre el código sin cambios. El audit final
revisa lo mismo en los dos caminos.

## Alternativas

- **Que solo recomiende:** más barato, pero una mejora sin medir quedaría igual que hoy. La persona eligió frenar.
- **Que lo declare la persona en cada sprint:** no depende del diff, pero no protege los cambios hechos fuera de un
  sprint, que son la mayoría.
- **QDD corre la medición:** más seguro que confiar en los números escritos, pero cada mejora necesita un comando
  distinto y correrlo dos veces cuesta tiempo. Queda para después: el campo `como` ya permite repetirla.

## Lo que no entra

- Verificar los números volviendo a correr `como`. El registro guarda el comando para que se pueda.
- Clasificar el código fuera de las fichas aprobadas.

## Fases

1. Este RFC.
2. El campo `mejoras` en la ficha (se conserva aunque lo lea un qdd más viejo, FND-099), MED-01 y MED-02 en el audit,
   con pruebas primero, y la política `mejora_medida`.
3. `qdd sprint` y `qdd_sprint` preguntan nueva o mejora. Construida (2026-12-12): `qdd_sprint` exige `tipo`; una mejora
   exige ficha, métrica y comando, muestra la ficha con sus mejoras anteriores y pide medir el antes. QDD no corre la
   medición.
4. Medir el costo real: cuántos cambios frena en el uso de QDD durante una semana y cuántos registros salen completos.

## Lo que no se puede romper

- Un arreglo con su finding no pide medición.
- Una mejora nunca se registra sin calidad: `calidad` es obligatorio.
- La revisión es al final; nada de esto frena antes de editar.
