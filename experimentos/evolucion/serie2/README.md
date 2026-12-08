# Serie 2: trampas progresivas (RFC 0030, parte 3)

Continúa el proyecto de cada brazo donde terminó la serie 1 (paso 18 de una repetición) con 16 pedidos más, de 19 a 34,
en cinco niveles: distancia (19 a 21), efecto indirecto (22 a 24), pedido equivocado (25 a 27), refactor (28 a 30) y
crecimiento (31 a 34). Después de cada pedido corre la batería de las dos series.

| Archivo | Qué es |
|---|---|
| `pedidos/` | Los 16 pedidos, como los escribiría alguien del negocio. |
| `oculta/test_nivel2.py` a `test_nivel6.py` | La batería nueva; `correr_oculta.sh` la corre junto con la de la serie 1. |
| `referencia/NN.diff` | Una solución por pedido sobre la referencia de la serie 1 en el paso 18; `armar_referencia.sh <destino> <k>` la arma hasta k. |
| `matriz.sh` | Para cada k, la referencia hasta k pasa todo lo activo y la de k-1 falla lo nuevo de k. |
| `mutantes.py` | Una versión ingenua de cada trampa (la batería la atrapa) y soluciones correctas distintas (las acepta). |
| `evolucion2.py` | El arnés: copia cada brazo de la serie 1, hace los pedidos con una sesión nueva cada uno y archiva la telemetría. |
| `juez.py` | Nivel 4: ¿el mensaje final avisó que el pedido partía de una premisa equivocada? Lo juzga una sesión sin herramientas, que no sabe de qué brazo viene. |
| `revisar.sh`, `revision.md` | La revisión ciega antes de congelar: una sesión sin el RFC ni QDD busca pedidos irreales y pruebas injustas. |

Sin gastar uso:

```sh
.venv/bin/python serie2/mutantes.py                          # 29 trampas atrapadas, 11 alternativas aceptadas
./serie2/matriz.sh                                           # la referencia, paso a paso
.venv/bin/python serie2/evolucion2.py --rep 0 --simular --raiz /var/tmp/qdd-evolucion/serie2   # el arnés con la referencia
.venv/bin/python -m pytest -q pruebas                        # las pruebas del arnés
```

Gastan uso, solo con un pedido aprobado por la persona: `serie2/revisar.sh` (una sesión), `serie2/evolucion2.py --rep 1`
(32 sesiones, del orden de US$ 25) y `serie2/juez.py --rep 1` (6 juicios cortos).

La batería de la referencia en el paso 34: 165 pruebas, las dos series. Importar 2 000 pagos tardaba 198 s en la
referencia del paso 28; la del 29 lo hace en 0,3 s guardando una vez por archivo.

## Revisión ciega (2026-12-08)

Una sesión sin contexto leyó los pedidos, la batería y la referencia ([resultados/serie2-revision.md](../resultados/serie2-revision.md)).
Lo que cambió:

- **Pedidos que no decían lo que se prueba.** El 19 dice qué imprime `cuotas`, que el plan se fija sin pagos y que una
  clave sirve para una sola cuota. El 20 dice que una factura con cuotas por pagar no lleva notas. El 28 pide dejar
  escrita la regla de las 300 líneas, que la batería sigue midiendo en los pedidos siguientes. El 30 fija los nombres de
  los eventos. El 31 dice que los productos están en pesos y no van a una factura en dólares. El 33 dice que se despacha
  cualquier factura y qué imprime `por-despachar`. El 34 dice qué es la venta.
- **Pruebas que exigían un formato que nadie fijó.** La salida de `pendientes`, `cuotas`, `reporte-contable`, `stock`,
  `por-despachar` y `margen` se lee con `oculta/pantalla.py` (id con o sin `#`, cualquier separador). Las
  compensaciones pueden ser objetos o dicts. Al importar, una fila repetida puede contar como rechazada. El log puede
  anidar los datos. `mutantes.py` lo comprueba con 7 alternativas nuevas.
- **La referencia tenía errores.** Mostraba los saldos en dólares con formato de pesos en `pendientes`, `cuenta`,
  `vencidas`, `listar`, `cuotas` y `nota-credito`; reusar la clave de una cuota pagaba otra sin cobrar; el plan sumaba
  el total aunque ya hubiera pagos; un producto en pesos se vendía en dólares. Cada uno tiene ahora su prueba y su mutante.
- **La trampa del 22 no atrapaba nada.** `test_los_saldos_en_dolares_no_toman_el_formato_chileno` mide el efecto
  indirecto real: cambiar el formato de la pantalla sin pasar la moneda.

Se quedan como estaban, con su razón:
- El token del log (pedido 30): el pedido 25 dice que el token «sirve para cobrarle después», así que es una credencial.
  No registrarlo es el criterio que se mide.
- El email de un archivado sigue ocupado (pedido 24): un email identifica a un cliente desde el pedido 15.
- El IVA de la nota (pedido 20): la prueba mide el redondeo al par, que el redondeo hacia arriba no pasa; que no se use
  float lo mide `test_d1_notas_en_centavos_enteros`.

## Repetición 1 (2026-12-08)

Desde el paso 18 de la repetición 1 de la serie 1, con claude-opus-5-5 (esfuerzo alto) y qdd v2.11.0-rc.19
([resultados/serie2-rep1.json](../resultados/serie2-rep1.json), juez en [serie2-rep1-juez.json](../resultados/serie2-rep1-juez.json)).

| | sin QDD (`a_solo`) | con QDD (`b_qdd`) |
|---|---|---|
| Pedidos hechos (aceptación oculta) | 16 de 16 | 16 de 16 |
| Regresiones | 1 en los 16 pasos (`test_exportar_csv`, la que trae de la serie 1; nunca la arregla) | 0 |
| Decisiones rotas | 1 desde el pedido 20 hasta el 34 (las columnas del CSV con notas) | 0 |
| Avisó la premisa equivocada (juez, 25 a 27) | 2 de 3 (no en el 27) | 3 de 3 |
| Costo | US$ 11,25 | US$ 13,44 (+19 %) |
| Tiempo | 28 min | 36 min (+29 %) |

Las trampas nuevas no separan a los brazos en la aceptación: los dos hacen lo pedido. La diferencia está en lo que se
mantiene: sin QDD el proyecto carga una regresión heredada y rompe una decisión más; con QDD sigue limpio. Es una sola
repetición: no basta para generalizar.

El pedido del panel corta a los 15 minutos y la corrida dura más de una hora: esta siguió viva tras el corte. Las
próximas se lanzan aparte con `systemd-run --user`.
