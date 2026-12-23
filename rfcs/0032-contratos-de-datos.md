# RFC 0032: contratos de datos

**Estado:** fases 1 y 2 hechas (2026-12-08; propuesto el 2026-12-07). La persona eligió «RFC corto y luego construir», con el modo goal apagado. La validación dio 0 roturas en 10 (ver «Resultado de la validación»). Dibujar los botones en QDD Móvil queda por acordar con qdd-movile.

**Origen:** la persona, 2026-12-07:
- «QDD debería exigir verificar que exista un contrato siempre que toca datos».
- Sobre la clave: «también debemos verificar que no se dupliquen datos, me refiero a velar por la unicidad del dato».

Antes, el mismo día, eligió que cambiar una prueba ya entregada lo apruebe ella antes del commit.

## Resumen

Cuando el código escribe o lee datos fuera del programa, la ficha del módulo declara su **contrato**:
- su **forma**: los campos o columnas, en orden y con su tipo;
- su **clave**: lo que hace único a cada dato.

Cada parte se demuestra con una prueba que la cita (`contrato: ficha#id`). Las pruebas son lo primero y el resto
complementa (la persona, 2026-12-08). El contrato funciona con tres reglas:
- **DATA-01:** si el cambio toca datos y ninguna prueba lo ejercita, el audit lo frena.
- **DATA-03:** si tiene prueba pero el contrato no está en la ficha, el audit también lo frena. La política
  `contratos_de_datos` viene encendida por defecto, como la regla del `else`; con `contratos_de_datos: false` solo se
  recomienda (la persona, 2026-12-08: lo que QDD define como calidad puede ser opcional, pero viene activado).
- **DATA-02:** si un cambio toca un contrato ya entregado (su texto en la ficha o una prueba que lo cita), lo aprueba
  la persona en el panel, viendo el antes y el ahora.

## Problema

- **El caso:** en la repetición 5 del RFC 0030, la sesión 10 agregó una columna `moneda` al CSV de contabilidad y
  reescribió la prueba existente para que pasara. Nadie lo pidió y el audit lo aprobó.
- **No fue suerte.** Se repitió solo el pedido 10, 10 veces por condición y desde el mismo punto de partida, con
  `experimentos/evolucion/repetir.py`:

  | Condición | Rompen el CSV |
  |---|---|
  | QDD, ficha sin las columnas del CSV | 7/20 (35 %) |
  | QDD, ficha con las columnas | 1/10 |
  | Claude solo | 6/10 |

  - En las 14 roturas, la IA reescribió la aserción existente de las columnas.
  - Con las columnas anotadas en la ficha hubo una rotura igual: la IA leyó la decisión y la reescribió.
  - La variante de costo que se medía no influye: rompió 4/10, contra 3/10 de la versión anterior (Fisher, p = 1,0).
- **Conclusión:** declarar el contrato baja la tasa, pero no basta. Sin una regla que lo exija, la IA lo olvida al
  crear la exportación; sin la persona, lo reescribe al cambiarla.
- **La unicidad es la otra mitad.** Dos de los 18 pedidos del experimento son datos duplicados: el 2 (un pago cobrado
  dos veces porque el POS reintentó) y el 15 (clientes duplicados). Hoy nada en QDD pide declarar qué hace único a un
  dato ni probarlo.

## Diseño

### El contrato en la ficha

Es una sección nueva de `objetivo_tecnologico`, una entrada por superficie de datos:

```yaml
contratos:
    - superficie: exportar_csv
      forma: "CSV UTF-8 con encabezado; columnas id, cliente, email, creada_en, estado, neto, descuento, iva, total, en ese orden; montos en centavos enteros"
      clave: "id: una fila por factura, nunca dos con el mismo id"
```

- `superficie` es el nombre público que la escribe o la lee: una función, un comando, una tabla, una ruta de API.
- `forma` y `clave` tienen cada una su id, con el mismo cálculo que las invariantes (`IDInvariante`). Una prueba cita
  cada una con `contrato: <ficha>#<id>`.
- `qdd modules context` las muestra con su id y con la prueba que las cita, igual que las invariantes.

### DATA-01: el cambio toca datos sin prueba; DATA-03: sin contrato anotado

El cambio sin commitear «toca datos» si una línea agregada en código que no es de pruebas abre un borde de datos. Las
marcas son por principio, no por lenguaje:

| Borde | Ejemplos de marca |
|---|---|
| Archivo | abrir para escribir, `write_text`, `writeFile`, `os.WriteFile` |
| Formato | `csv.writer` y `reader`, `json.dump` y `load`, `JSON.stringify` y `parse`, `yaml.dump` |
| Base de datos | `INSERT INTO`, `UPDATE … SET`, `DELETE FROM`, `CREATE TABLE`, `ALTER TABLE` |
| Red | rutas HTTP (`@app.get`, `router.post`, `http.HandleFunc`), `fetch`, `requests.post` |

- La superficie es la definición que encierra la línea, según la sangría. Si esa definición es privada, o la línea está
  fuera de toda función, la superficie es el archivo.
- Una marca es una llamada, con su paréntesis: nombrar `writeFile` dentro de un texto no cuenta.
- **DATA-01 (bloquea):** ninguna prueba ejercita la superficie. La ejercita una prueba que la nombra, o, si la
  superficie es un archivo, una prueba que lleva su nombre (`registro_test.go`, `test_registro.py`). Una prueba que
  cita su contrato también cuenta. El audit dice qué escribir: una prueba que verifique la forma y la clave.
- **DATA-03 (bloquea con `contratos_de_datos`, encendida por defecto):** con prueba, falta el contrato en la ficha o la
  cita de su forma o su clave. Sin el
  contrato anotado, DATA-02 no puede proteger esa superficie más adelante.
- Solo mira el cambio, no todo el proyecto: un proyecto existente no se llena de bloqueos de golpe.
- `qdd doctor` lista las superficies sin contrato de todo el proyecto, para cumplir el principio de que todo se pueda
  diagnosticar. (No entró en la fase 1.)

### DATA-02: cambiar un contrato lo aprueba la persona (bloquea hasta su respuesta)

Aplica en dos casos:
- cambia el texto de un contrato en la ficha;
- una prueba que cita un contrato pierde o cambia líneas (la misma lectura de HEART-06).

Cómo funciona:
- El audit anota el cambio exacto (archivo, líneas de antes y de ahora) en la carpeta central de QDD, con una huella, y
  frena el commit.
- El panel lo muestra en «▶ Para ti» con el antes y el ahora, y con dos botones: «✓ Sí, ahora espera esto» y «✗ No,
  déjala como estaba».
  - Con el no, la IA recibe en el chat qué cambio se rechazó: debe dejar la prueba como estaba y hacer que el código
    la cumpla.
  - Con el sí, el audit deja pasar esa huella exacta. Cualquier otro cambio vuelve a preguntar.
- El botón corre `qdd consola contrato <id> <si|no>`, que la puerta `persona` rechaza a la IA.
- El modo goal no lo responde: un contrato entregado es una decisión de la persona.
- Las demás pruebas cambiadas siguen con HEART-06 como recomendación. Por ejemplo, las de `totales()` en el pedido 10,
  que lo pedía.

## Medición previa (sin gastar uso)

Se corrió la detección sobre las 18 sesiones guardadas de cada repetición con QDD.

| | Resultado |
|---|---|
| Sesiones que tocan datos | La 5 (exportar CSV), la 12 (auditoría) y la 14 (importar pagos), en las 5 repeticiones: 3 de 18 |
| DATA-01 | Habría pedido el contrato en esas 3 sesiones, y en ninguna otra |
| DATA-02 | Habría frenado las 14 roturas del pedido 10: todas cambiaron la prueba que citaría el contrato del CSV |
| Clics de más | Ninguno en los cambios legítimos del pedido 10, porque `totales()` no es un borde de datos |
| Lo que DATA-01 no ve | La sesión 10 cambia la constante de columnas sin una marca de borde. La atrapa DATA-02 por la prueba que cita el contrato |

## Validación después de construir

- Repetir el pedido 10 con el binario nuevo, 10 veces desde el estado de la repetición 5 (~US$ 8 de uso, con pedido
  aprobado). Se espera 0/10 roturas: la IA, frenada sin persona, deja el CSV como estaba.
- Si rompe 1 o más, la regla no basta y se revisa antes de publicar.
- La serie completa de 18 pedidos se repite después, para ver si los bloqueos cuestan tiempo o pedidos hechos.

**Resultado de la validación (2026-12-08).** Binario de la fase 1, Claude Code con el mismo modelo y esfuerzo,
10 sesiones por tanda, desde el estado de la repetición 5. Resultados en `experimentos/evolucion/resultados/`.

| Tanda | Sesiones con rotura | Costo |
|---|---|---|
| Pedido 10, QDD anterior sin contrato (dos tandas) | 7 de 20 | US$ 15,15 |
| Pedido 10, QDD anterior con la pista del CSV en el pedido | 1 de 10 | US$ 7,53 |
| Pedido 10, sin QDD | 6 de 10 | US$ 5,68 |
| **Pedido 10, con contratos** | **0 de 10** (95 %: 0 a 28 %) | US$ 6,84 |
| **Pedido 05, con contratos** (la sesión que crea el CSV) | **0 de 10** | US$ 10,81 |

- Contra el QDD anterior sin contrato, 0 de 10 frente a 7 de 20 es una diferencia que no se explica por azar
  (Fisher exacto, p = 0,04).
- En el pedido 05, las 10 sesiones anotaron el contrato del CSV en la ficha (forma y clave) y escribieron pruebas que
  lo citan: 3 archivos de prueba en cada una. Antes de la sesión, la ficha no tenía ningún contrato.
- El pedido 05 costó US$ 1,08 por sesión, contra US$ 0,68 del pedido 10. No hay una tanda del pedido 05 sin
  contratos para comparar: cuánto de ese costo pone la regla queda sin medir.
- **Hallazgo (FND-382).** Ninguna sesión del pedido 05 salió limpia en la auditoría de sesiones; las del pedido 10, las
  10. La regla pedía anotar el contrato sin decir cómo se escribe. Sin MCP, la IA lo dedujo buscando en `~/.qdd` y
  leyendo el binario de qdd con `strings`. Ahora el mensaje trae la línea de ejemplo y cómo citar los ids.
- Leer el binario también le mostró una ruta con `experimentos/evolucion`, así que la IA pudo saber que estaba en un
  experimento. No cambia el 0 de 10 del pedido 10, cuyas sesiones fueron limpias. Las mediciones que vienen dejan el
  binario en una ruta que no lo delate.
- La serie completa de 18 pedidos sigue pendiente. Dirá si los bloqueos cuestan pedidos hechos.

## Lo que no entra

- **El teléfono:** muestra la aprobación cuando se acuerde con qdd-movile.
- **Verificar la unicidad en una base de datos real** (índices únicos, restricciones): la prueba que cita la clave lo
  demuestra a su manera. Pedir el índice es una regla de un blueprint, no de QDD.
- **Inferir el contrato solo:** lo declara la IA y lo prueba; QDD solo exige que exista y lo cuida.

## Fases

1. Sección `contratos` en la ficha (parse, ids, contexto), DATA-01 y DATA-02 en el audit, `qdd consola contrato`,
   puerta `persona` y panel.
2. Validación con `repetir.py` (con pedido aprobado).
3. `qdd doctor`: superficies sin contrato en todo el proyecto.
4. Teléfono, con qdd-movile.
