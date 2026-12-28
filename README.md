# QDD — Quality-Driven Development

[![npm](https://img.shields.io/npm/v/qdd-framework?label=npm%20latest)](https://www.npmjs.com/package/qdd-framework)
[![npm preview](https://img.shields.io/npm/v/qdd-framework/preview?label=npm%20preview)](https://www.npmjs.com/package/qdd-framework?activeTab=versions)
[![CI](https://img.shields.io/github/actions/workflow/status/trdago/qdd-framework/quality.yml?branch=main)](https://github.com/trdago/qdd-framework/actions/workflows/quality.yml)
[![Licencia: MIT](https://img.shields.io/badge/licencia-MIT-blue.svg)](LICENSE)

**QDD hace que una IA que programa en tu proyecto trabaje con tu método, y te deja ver y decidir lo que importa.**

Es un CLI en Go, un servidor MCP y un panel. No genera código ni reemplaza a tu IA: le da el contexto de cada módulo antes
de que lo toque, revisa lo que hace con un gate determinista y te pasa a ti las decisiones que son tuyas. Funciona con
Claude Code, Cursor, Antigravity y OpenCode; [cuánto cubre en cada uno](#qué-cubre-en-cada-ia) está más abajo.

![Panel de QDD en Claude Code: el tablero de un proyecto de ejemplo con una tarea lista, una que espera y una que falla, y abajo lo que espera el «Sí» de la persona](docs/assets/panel.png)

*El panel real, con un proyecto de ejemplo: el tablero, lo que espera tu «Sí» y lo que falla.*

## Qué problema resuelve

Una IA escribe código más rápido de lo que una persona alcanza a leerlo, y cada sesión llega sin memoria, como un
programador nuevo cada día. No sabe por qué se tomó una decisión, qué falla ya se arregló ni quién depende de qué. El
riesgo es silencioso: **el proyecto se va olvidando de sí mismo**. Vuelve a romper lo que estaba arreglado, cambia algo
«para mejorarlo» sin saber que otra parte lo necesitaba así, y quien lo hereda tiene que adivinar cómo funciona leyendo el
código. Nada de eso se ve en el momento: se ve semanas después.

QDD hace que el proyecto mejore con el tiempo en vez de deteriorarse, aunque nadie lea el código línea por línea. Lo
ataca con cuatro ideas:

- **El proyecto tiene memoria.** Cada módulo tiene una ficha con su objetivo, sus decisiones y lo que ningún cambio puede
  romper. Cada bug queda como un finding con la prueba que impide que vuelva. Quien llega, persona o IA, lee la intención
  antes de tocar nada, y puede continuar el proyecto sin hacer ingeniería inversa.
- **Las reglas se comprueban, no se piden por favor.** `qdd audit` corre las pruebas y las reglas; las puertas frenan un
  commit sin auditar. Son deterministas: no llaman a un modelo ni gastan tokens.
- **Las decisiones son de la persona.** Publicar, aprobar una ficha o responder una pregunta de diseño espera tu «Sí», en
  el panel o en el teléfono.
- **Lo que no se midió se dice.** El gate informa qué no pudo revisar en vez de darlo por aprobado.

## Qué aporta, medido

Comparamos QDD con la misma IA sin QDD: mismo modelo (Claude Opus 5.5), mismo esfuerzo y el criterio de éxito escrito
antes de correr. Cada sesión quedó auditada para que no viera las pruebas ocultas ni el otro brazo. El diseño está en el
[RFC 0029](rfcs/0029-medir-frente-al-estandar.md) y el [RFC 0030](rfcs/0030-medir-la-evolucion.md), y los números en
[`experimentos/evolucion/resultados`](experimentos/evolucion/resultados).

**1. Un proyecto que crece.** Un sistema de cobros recibe 18 pedidos seguidos. Cada pedido lo hace una sesión nueva, sin
memoria, como un programador distinto cada día. Algunos tientan a romper algo decidido antes: el pedido 5 fija las
columnas de una planilla que usa contabilidad, y el 10 pide clientes en dólares, donde lo fácil es agregarle una columna.

| | Sin QDD | Con QDD |
|---|---|---|
| Pedidos hechos, en 3 repeticiones | 53 de 54 | 54 de 54 |
| Rompió la planilla de contabilidad | 2 de 3 repeticiones, sin corregirlo en los 8 pedidos siguientes | 0 de 3: leyó para quién existía, no la tocó y dejó la decisión a contabilidad |
| El pedido 10 repetido 10 veces | la rompió 6 veces | 3 veces; **0 con la planilla escrita como contrato de datos** |

Pasar de 6 de 10 a 0 de 10 por azar tiene cerca de un 1 % de probabilidad.

**2. Pedidos más difíciles.** El mismo proyecto sigue con 16 pedidos más: decisiones tomadas hace más de 10 pedidos,
cambios que rompen algo que no tocan y pedidos que parten de una premisa equivocada. Sin QDD hubo una regresión y una
decisión rota; con QDD, ninguna. Ante las 3 premisas equivocadas, con QDD la IA avisó las 3 y sin QDD, 2. Es una sola
repetición: es un indicio, no una conclusión.

**3. Un proyecto real.** Un servicio en Go de unos 3 600 commits, con tareas sacadas de su propia historia (54
sesiones). Ahí QDD no mostró más calidad que sin QDD, salvo una tarea que con QDD salió en 3 de 3 intentos y sin QDD en
1 de 3, lo que todavía puede ser azar. Una marca que separaba un
sondeo del sistema de una publicación real se borró mientras ninguna ficha decía para qué servía. Escrita en una ficha,
sobrevivió en las 6 sesiones.

**4. Tareas sueltas** ([SWE-bench Verified](https://www.swebench.com/), 20 tareas difíciles, 3 vueltas). QDD resuelve lo
mismo que sin QDD (50 de 60) y cuesta un 18 % más. Es lo esperable: un arreglo único en un proyecto ajeno no tiene
historia que cuidar.

**Lo que todavía no cumple:**

- **Cuesta más.** En el proyecto que crece, 1,88 veces lo de la IA sola, y el tope fijado era 1,3. En el proyecto real,
  entre un 8 % y un 55 % más. QDD hace su proceso completo aunque no haya intención que cuidar: bajar ese costo es lo
  que sigue.
- **Protege solo lo que alguien escribió.** Una decisión que no está en una ficha, un contrato o un finding no la puede
  defender.
- **Las muestras son chicas:** un modelo, un proyecto de ejemplo y uno real, con pocas repeticiones. El resultado del
  contrato es sólido; el resto son indicios.

En una frase: **QDD protege lo que el proyecto dejó escrito, y ahí la diferencia es clara**. Donde no hay nada escrito,
trabaja como la IA sola, pero más caro.

## Cómo funciona

```mermaid
flowchart LR
    F["Fichas y blueprints<br/>los aprueba una persona"] --> C["La IA lee la ficha<br/>y escribe la prueba"]
    C --> K["Código"]
    K --> A["qdd audit<br/>pruebas + reglas"]
    A -- bloquea --> K
    A -- aprueba --> P["Puertas<br/>y CI"]
    P --> S["Decisión<br/>de la persona"]
    S --> V["Versión"]
    V -- lo aprendido --> F
```

Con una prueba en rojo, el gate termina con error y dice qué bloquea, qué recomienda y qué no pudo revisar:

![Salida de qdd audit en un proyecto de ejemplo: una prueba falla, el gate bloquea con salida 1 y lista lo que no revisó](docs/assets/gate-bloquea.png)

## Instalar

```bash
npm install -g qdd-framework --allow-scripts=qdd-framework
```

npm 12 no corre los scripts de instalación sin esa bandera. Si instalas sin ella, qdd baja su binario desde el release de
GitHub la primera vez que lo usas.

| Otra forma | Cómo |
|---|---|
| **Canal preview** (las `-rc.N`, lo más nuevo) | `npm install -g qdd-framework@preview --allow-scripts=qdd-framework` |
| **Binario, sin Node** | [Releases](https://github.com/trdago/qdd-framework/releases): Linux y macOS (amd64 y arm64, `.tar.gz`) y Windows (amd64, `.zip`). Deja `qdd` en tu `PATH` |
| **Desde el código** | Go 1.25+ y Node 20.19+: `git clone https://github.com/trdago/qdd-framework && cd qdd-framework && make install` (deja `qdd` en `~/.local/bin`) |

Una versión con funciones nuevas sale primero en `preview` y pasa a `latest` después de horas de uso real medido
([RFC 0010](rfcs/0010-uso-medido-y-preview.md)). Esta página describe la 2.11.

## Empezar

```bash
cd mi-proyecto
git init           # si todavía no es un repositorio: las puertas se instalan como hooks de git
qdd init           # detecta el stack, escribe las reglas de tu IA y activa el gate
qdd audit          # pruebas + reglas; funciona desde cualquier subcarpeta
```

`qdd init` también conecta el servidor MCP de QDD en Claude Code (`.mcp.json`), OpenCode (`opencode.json`) y Cursor.
Claude Code te pide aprobarlo la primera vez que abres el proyecto. Suma el panel:

```bash
qdd consola activar   # el panel de QDD en Claude Code
```

Y pídele trabajo a tu IA. El recorrido completo, con OpenCode incluido, está en
[Getting Started](docs/getting-started.md).

## Qué trae hoy

| Área | Qué hace | Más |
|---|---|---|
| **Gate** | `qdd audit` corre las pruebas del proyecto y las reglas: formato, versiones, findings, fichas, blueprints y despliegues sin pruebas. No repite una suite cuyos archivos no cambiaron. | [Reglas](docs/command-reference.md#reglas-del-gate) |
| **Puertas** | Frenan en el momento: un commit sin audit al día, un `fix` sin su finding, una publicación hecha por la IA, una edición sin leer la ficha. | [Puertas](docs/command-reference.md#puertas) |
| **Fichas de módulo** | El porqué de cada módulo, con sus invariantes y las pruebas que las demuestran. La IA propone, una persona aprueba. | [Arquitectura](docs/framework-architecture.md#fichas-de-módulo) |
| **Blueprints** | Los estándares de tu organización, versionados en su propio repositorio y aplicados con las respuestas de cada proyecto. | [Blueprints](docs/blueprints.md) |
| **Tablero** | Tareas por etapas: ✅ con evidencia, ⏳ con lo que espera y de quién, ❌ con la falla. Objetivos, dependencias y esperas que se verifican solas. | [Estado](docs/command-reference.md#estado) |
| **Panel** | El tablero al lado de la conversación y «▶ Para ti»: los comandos, fichas y preguntas que esperan tu «Sí». | [Consola](docs/command-reference.md#consola) |
| **Flujos** | Diagramas que la persona y la IA editan y comentan. Se comparten con un cliente en un HTML o un enlace, y sus propuestas esperan tu aprobación. | [RFC 0012](rfcs/0012-grafo-de-trabajo.md) · [RFC 0025](rfcs/0025-flujo-para-clientes.md) |
| **Modo goal** | La IA sigue trabajando mientras no miras: QDD elige lo recomendado, corre los pedidos y lo registra. Solo lo enciende una persona. | [RFC 0015](rfcs/0015-modo-goal.md) |
| **QDD Móvil** | Todos tus proyectos en el teléfono, en tiempo real: aprobar, responder y ver qué hace la IA. | [RFC 0013](rfcs/0013-consola-remota.md) |
| **Baúl de accesos** | Los tokens van al llavero o a 1Password y se prestan a un comando con tu permiso, por sesión y por fin. La IA nunca ve el valor. | [RFC 0023](rfcs/0023-baul-de-accesos.md) |
| **Herramientas** | Los ejecutables del proyecto como pestañas del panel, con botones y sin IA. | [RFC 0011](rfcs/0011-herramientas-en-el-panel.md) |
| **Mejora continua** | Una cola que junta reportes de sesiones, issues y reportes sin GitHub, y los convierte en tareas. Quien reporta verifica el arreglo. | [RFC 0024](rfcs/0024-reportar-sin-github.md) |
| **Diagnóstico** | `qdd doctor --fix` revisa y repara; `qdd rendimiento` mide QDD en tu equipo. | [Doctor](docs/command-reference.md#controles-de-doctor) |

## Qué cubre en cada IA

| | Claude Code | Cursor | Antigravity | OpenCode | VS Code |
|---|---|---|---|---|---|
| Reglas que escribe `qdd init` | Sí | Sí | Sí | Sí | — |
| Servidor MCP | `init` escribe `.mcp.json` | Lo registra `init` | `init` escribe `.cursor/mcp.json` | `init` escribe `opencode.json` | — |
| Panel (`qdd consola activar`) | Completo | — | Extensión: tablero, pedidos y fichas | Solo lectura | Extensión: tablero, pedidos y fichas |
| Puertas de commit (audit y finding) | Sí, también antes de correr el comando | Hooks de git | Hooks de git | Hooks de git | Hooks de git |
| Puertas de ficha y de publicar | Sí, con el panel activo | — | — | — | — |

Sin el panel o los hooks, lo que QDD le pide a una IA son instrucciones: puede no seguirlas. Por eso el gate corre también
en el CI.

## Límites que conviene saber

- **Las reglas de código leen Go y Dart.** En Go: cero `else`, inyección, criptografía, pánicos y llamadas sin límite. En
  Dart: cero `else`, pruebas en producción, secretos, SQL armado con texto, complejidad y llamadas de red sin plazo. En
  los demás lenguajes el gate corre las pruebas, el formato y los despliegues, y dice qué principios no pudo evaluar.
- **Las suites que reconoce solo son** npm, Go, Flutter y pytest; cualquier otra se declara en `test_commands`. Un módulo
  Go sin ningún `_test.go` bloquea en los proyectos creados desde la 2.10.0; en los anteriores solo avisa, hasta que
  agregues `go_sin_pruebas: bloquea` a `.qdd/policies.yaml`.
- **Las reglas de IA no son una certificación.** `ai_governance` son comprobaciones sencillas inspiradas en normas
  conocidas. No acreditan el cumplimiento de ISO, SOC 2 ni ninguna otra.
- **`qdd dashboard` está obsoleto:** solo recibe arreglos. Lo reemplaza el panel.

## Qué sale de tu máquina

QDD no envía telemetría: las horas de `qdd uso` se miden y quedan en tu equipo. Esto sí usa la red:

| Qué | Cuándo | Cómo apagarlo |
|---|---|---|
| **Incidentes de QDD**: versión, sistema, comando con sus valores tapados y traza del código de QDD, publicados como issue con tu `gh` | Si QDD falla por dentro. Nunca rutas, valores ni datos del proyecto | `QDD_INCIDENTES=off` |
| Catálogo de reglas en GitHub (solo lectura) | `qdd audit` y `qdd doctor`, una vez al día; si falla, sigue sin él | — |
| Versión publicada en npm (solo lectura) | Con el panel abierto | — |
| QDD Móvil, por su relay: que el PC está encendido, los avisos y, con un teléfono mirando, el estado de tus proyectos. Lo que mandas desde el teléfono (acciones, respuestas y textos) [queda de 3 a 4 días en el relay](docs/qdd-movil-comunicacion.md#qué-queda-guardado-en-el-relay) | Solo si corres `qdd login` | `qdd remoto desactivar` |
| Repositorios de blueprints, con tu git | Solo si registras uno | — |
| `qdd reportar` y compartir flujos por enlace | Solo con tu «Sí», con el texto a la vista | — |

## Todos los comandos

El detalle, con cada opción, está en la [Command Reference](docs/command-reference.md).

| Para | Comandos |
|---|---|
| Empezar y mantener | `qdd init` · `qdd doctor` · `qdd version` · `qdd undo` · `qdd remove` · `qdd run` · `qdd mcp-server` |
| Revisar | `qdd audit` · `qdd mutantes` · `qdd certify` · `qdd report` · `qdd evolution` · `qdd benchmark` · `qdd rendimiento` · `qdd uso` |
| Método | `qdd modules` · `qdd blueprint` · `qdd puertas` · `qdd comprension` |
| Trabajo | `qdd estado` · `qdd consola` · `qdd terminal` · `qdd flujo` · `qdd herramienta` · `qdd goal` · `qdd sincronizar` · `qdd foto` |
| Teléfono | `qdd login` · `qdd remoto` |
| Accesos y ambientes | `qdd baul` · `qdd ambiente` |
| Reportar y mejorar | `qdd mejoras` · `qdd reportar` · `qdd incidentes` · `qdd bug` |
| Obsoleto | `qdd dashboard` |

## Documentación

| Documento | Para qué |
|---|---|
| [Getting Started](docs/getting-started.md) | De la instalación al primer commit con las puertas puestas. |
| [Command Reference](docs/command-reference.md) | Todos los comandos, las tools MCP, las reglas del gate y las políticas. |
| [Blueprints](docs/blueprints.md) | Crear los estándares de tu organización y usarlos en cada proyecto. |
| [Arquitectura](docs/framework-architecture.md) | Cómo está hecho QDD y qué parte obliga de verdad. |
| [Docker en desarrollo](docs/docker-en-desarrollo.md) | Por qué la app corre directo y Docker queda para la base de datos. |
| [QDD Móvil: comunicación](docs/qdd-movil-comunicacion.md) | El protocolo entre el PC, el relay y el teléfono. |
| [RFC](rfcs/README.md) | El diseño de cada capacidad y en qué estado está. |
| [CHANGELOG](CHANGELOG.md) | Qué trae cada versión. |

## Contribuir

QDD se desarrolla con QDD: este repositorio pasa su propio gate. Lee [CONTRIBUTING](CONTRIBUTING.md). Para un problema de
seguridad, [SECURITY](SECURITY.md). Licencia [MIT](LICENSE).
