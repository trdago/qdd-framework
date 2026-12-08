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
.venv/bin/python serie2/mutantes.py                          # 24 trampas atrapadas, 4 alternativas aceptadas
./serie2/matriz.sh                                           # la referencia, paso a paso
.venv/bin/python serie2/evolucion2.py --rep 0 --simular --raiz /var/tmp/qdd-evolucion/serie2   # el arnés con la referencia
.venv/bin/python -m pytest -q pruebas                        # las pruebas del arnés
```

Gastan uso, solo con un pedido aprobado por la persona: `serie2/revisar.sh` (una sesión), `serie2/evolucion2.py --rep 1`
(32 sesiones, del orden de US$ 25) y `serie2/juez.py --rep 1` (6 juicios cortos).

La batería de la referencia en el paso 34: 161 pruebas, las dos series. Importar 2 000 pagos tardaba 198 s en la
referencia del paso 28; la del 29 lo hace en 0,3 s guardando una vez por archivo.
