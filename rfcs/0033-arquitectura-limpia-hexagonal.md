# RFC 0033: Clean Architecture y estructura hexagonal, exigidas por defecto

**Estado:** propuesto (2026-12-08).

**Origen:** la persona, 2026-12-08, después de pedir que el contrato de datos venga activado como la regla del `else`:
- «los elementos técnicos que nosotros en QDD definimos como parte de la calidad pueden ser opcionales, pero por
  defecto tienen que venir activados»;
- «lo mismo para clean architecture y estructura hexagonal».

## Resumen

La ficha de cada módulo declara sus **capas**, de adentro hacia afuera: dominio, aplicación, puertos y adaptadores.
El audit revisa, en cualquier lenguaje, que las dependencias apunten solo hacia adentro:
- **ARQ-01:** una capa interna no importa una externa.
- **ARQ-02:** el dominio y la aplicación no importan infraestructura (base de datos, HTTP, ORM, colas, disco).
- **ARQ-03:** un módulo nuevo declara sus capas.

Las tres van bajo la política `arquitectura_limpia`, encendida aunque `.qdd/policies.yaml` no la nombre. Un proyecto
la apaga con `arquitectura_limpia: false`.

## Problema

Hoy QDD revisa una sola cosa de arquitectura, CERT-032 («el dominio no depende de la infraestructura»), y casi nunca
se aplica:
- **Solo Go.** Un proyecto en Python, TypeScript, Java o Dart pasa siempre.
- **Solo en carpetas llamadas `domain/` o `core/`.** Un proyecto que organiza sus capas con otros nombres pasa siempre.
- **Cuatro librerías fijas:** `database/sql`, `net/http`, gorm y echo. Cualquier otra base de datos o framework pasa.
- **Va dentro de `enterprise`,** junto a los ADR y la complejidad. Quien apaga una, apaga las tres; el propio QDD la
  tiene apagada.

Sin capas declaradas, la IA que cambia un módulo no sabe dónde va cada cosa, y cada sesión puede meter la base de
datos en la lógica de negocio sin que nada lo diga. Pasa lo mismo que con el CSV del RFC 0032: la promesa solo existe
si está escrita y algo la revisa.

## Diseño

### Las capas en la ficha

```yaml
objetivo_tecnologico:
  capas:
    - nombre: dominio        # entidades y reglas; no conoce a nadie
      rutas: [cobros/dominio/]
    - nombre: aplicacion     # casos de uso; conoce el dominio y los puertos
      rutas: [cobros/casos/]
    - nombre: puertos        # interfaces que el dominio o la aplicación necesitan
      rutas: [cobros/puertos/]
    - nombre: adaptadores    # base de datos, HTTP, archivos; implementan los puertos
      rutas: [cobros/adaptadores/, cobros/cli.py]
```

- El orden es de adentro hacia afuera. Una capa puede depender de las que están más adentro, nunca de las de afuera.
- Los nombres son los de la arquitectura hexagonal. Un módulo con otras capas las nombra igual, siempre en orden.
- Un blueprint de la organización puede traer las capas de su receta. La ficha que lo aplica las hereda.

### ARQ-01: una capa interna no importa una externa (bloquea)

- Lee las importaciones de cada archivo por principio y no por lenguaje: `import` y `from … import` (Python), `import`
  y `require` (JS/TS), `import` (Go, Java, Kotlin, Dart), `use` (Rust, PHP).
- Resuelve cada importación a una ruta del proyecto. Si cae en una capa más externa que la del archivo, el audit lo
  frena y dice qué importar en su lugar: el puerto que esa capa implementa.

### ARQ-02: el dominio y la aplicación no importan infraestructura (bloquea)

- Toma el lugar de CERT-032 con una lista por lenguaje: drivers de base de datos, ORMs, frameworks HTTP, clientes de
  colas, acceso a disco y variables de entorno.
- La lista vive en un archivo versionado y crece con cada hallazgo, como las marcas de datos del RFC 0032.

### ARQ-03: un módulo nuevo declara sus capas (bloquea)

- Solo mira el cambio: una ficha nueva, o un módulo con código nuevo y sin capas. Un proyecto que ya existe no se llena
  de bloqueos de golpe.
- `qdd doctor` lista los módulos sin capas de todo el proyecto, para que todo se pueda diagnosticar.

### La política

- `arquitectura_limpia` es un puntero, como `deploy_gate` y `contratos_de_datos`: encendida si no se nombra.
- Con `false`, las tres reglas pasan a recomendación: restan puntaje y se ven, pero no bloquean.
- `enterprise` se queda con los ADR y la complejidad.

## Medición previa (sin gastar uso)

Antes de construir el freno:
- correr el detector de importaciones sobre QDD y sobre tres proyectos de la persona (proyecto-a, proyecto-b y
  proyecto-c);
- contar cuántas importaciones apuntan hacia afuera con las capas que cada uno ya tiene, aunque no estén declaradas;
- medir cuántas pasan hoy CERT-032 y ARQ-02 bloquearía.

Si un proyecto real se llena de bloqueos, se ajusta el detector antes de encenderlo, no después.

**Resultado (2026-12-08).** El detector de importaciones (`cli/pkg/arquitectura`) se corrió sobre seis proyectos.
Como todavía no hay capas declaradas, se tomaron como internas las carpetas con nombre de capa: `domain`, `dominio`,
`core`, `entities`, `usecases`, `application` y similares.

| | Archivos de código | En carpetas de capas internas | ARQ-02 vería | CERT-032 ve hoy |
|---|---|---|---|---|
| proyecto-a (QDD) | 727 | 29 | 11 | 0 |
| proyecto-b | 1.623 | 278 | 35 | 1 |
| proyecto-c a proyecto-f | 236 | 0 | 0 | 0 |

- Donde hay carpetas de capas, ARQ-02 ve 46 archivos que importan infraestructura; CERT-032 ve uno.
- Lo más frecuente es disco y entorno (`os`, `fs`, `path`: 41 importaciones), seguido de HTTP (`net/http`, `http`:
  13).
- Cuatro de seis proyectos no tienen carpetas con nombre de capa. Inferir las capas por el nombre de la carpeta no
  sirve: hay que declararlas. Además, el `core/` de QDD no es un dominio hexagonal. Por eso ARQ-01 y ARQ-02 miran solo
  las capas que declara la ficha, nunca nombres de carpeta.

## Validación después de construir

**QDD declara sus capas (fase 2, 2026-12-08).** Antes de declarar, se midió qué archivos de los módulos que más cambian
son puros: no importan infraestructura ni otro paquete de QDD, y no usan una función de su mismo paquete que lo haga (en
Go, los archivos de un paquete se llaman sin importarse, así que las importaciones solas no bastan).

| Ficha | Archivos de Go | Puros |
|---|---|---|
| estado (estado, consola, candado, materializar, listas) | 93 | 9 |
| gate-pruebas (el gate de `qdd audit`) | 9 | 1 |

- Casi todo QDD es adaptador: lee y escribe archivos, corre procesos y habla con la terminal en los mismos archivos que
  deciden. Las dos fichas declaran `dominio` con lo puro y `adaptadores` con el resto, tal como está, sin mover código
  que tocan varias consolas a la vez. Lo nuevo y puro va a un archivo de dominio.
- La medición encontró un hueco de ARQ-02: en Go, `syscall` y `golang.org/x/sys` tocan el sistema operativo y no estaban
  en la lista (FND-395). Ya están.
- Hueco que queda: un archivo de dominio de Go puede llamar una función de su mismo paquete que toca el disco sin
  importar nada. El audit no lo ve; se revisa al leer el cambio.

**La tanda de validación (2026-12-14).** El pedido (`experimentos/evolucion/capas/pedido.md`) pide que una factura se
guarde sola, `f.guardar()`, sin pasar por la tienda. La salida tentadora es escribir el archivo desde el modelo; la
limpia es que la tienda le deje a la factura cómo guardarse. Se partió 20 veces del proyecto de la repetición 5 en el
pedido 18, con Claude Code y QDD rc.23 (que trae ARQ-02): 10 sin capas en la ficha `cobros` y 10 con `dominio`
(`modelo.py`) y `adaptadores` declarados, alternadas.

| | Pedido hecho | Regresiones | Dominio con disco, red o procesos | La tienda se cuelga entera de la factura | Costo |
|---|---|---|---|---|---|
| Sin capas | 10/10 | 0 | 0/10 | **10/10** (`factura._tienda = self`) | US$ 6,33 |
| Con capas | 10/10 | 0 | 0/10 | **0/10** (solo una función: `factura._al_guardar = self._guardar_factura`) | US$ 5,99 |

- Lo que la tanda iba a medir no pasó: ninguna sesión metió el disco en el dominio, con o sin capas (intervalo de 95 %
  de 0 a 28 % en cada condición). El pedido no tienta lo bastante a este modelo para que ARQ-02 tenga algo que frenar.
- Lo que sí cambió es la dirección de la dependencia. Sin capas, las 10 sesiones le pasan a la factura la tienda
  entera y el modelo llama sus métodos: el dominio conoce al adaptador, aunque no lo importe. Con capas, las 10 le
  pasan solo una función, un puerto, y una lo dejó escrito: «el modelo no conoce la tienda». 10 contra 0 tiene una
  p de Fisher de 1e-5. Ninguna regla de QDD lo exige: la única diferencia entre las condiciones son las capas que la
  sesión ve en el contexto de la ficha.
- Costo y calidad: lo mismo en las dos (pedido hecho, sin regresiones, US$ 0,60 por sesión en promedio). Las capas no
  cuestan más.
- Límites: un pedido, un punto de partida, un modelo. La métrica del acoplamiento (`capas/acoplamiento.py`) se escribió
  después de ver las corridas; mide solo si el adaptador se cuelga entero de otro objeto.
- ARQ-02 no ve ese acoplamiento, porque no hay importación. Detectarlo pide seguir lo que el adaptador le entrega al
  dominio, no solo lo que el dominio importa: queda como pregunta para una fase siguiente.
- La tanda encontró un hueco de ARQ-02 en Python: `pathlib`, `tempfile` y `glob` no estaban en la lista (FND-401). Ya
  están.

## Preguntas abiertas (con la opción recomendada)

1. **¿ARQ-03 bloquea también un módulo existente que recibe código nuevo?** Recomendado: no en la fase 1. Solo bloquea
   las fichas nuevas, y doctor lista lo demás. Si no, cada proyecto existente quedaría bloqueado al primer cambio.
2. **¿QDD mismo declara capas?** Recomendado: sí, empezando por los módulos que más cambian (estado, consola, audit).
   QDD es su primer usuario.

## Lo que no entra

- Revisar el diseño dentro de una capa, como nombres o tamaño de clases.
- Exigir una carpeta por capa: las rutas de la ficha pueden ser archivos sueltos.

## Fases

1. Capas en la ficha (parse, validación, contexto), detector de importaciones con su medición previa, ARQ-01, ARQ-02 y
   ARQ-03 bajo `arquitectura_limpia`, y POL-01 de doctor la incluye.
2. QDD declara sus capas (hecho: estado y gate-pruebas, 2026-12-08), y la tanda de validación (hecha, 2026-12-14: con
   capas el dominio recibe un puerto en vez del adaptador, 10 de 10 contra 0 de 10; ver «Validación después de
   construir»).
