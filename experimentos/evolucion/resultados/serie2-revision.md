No modifiqué ningún archivo ni ejecuté la batería: todo sale de leer los pedidos, las pruebas y la referencia. En la sección 2 encontré 14 problemas. Los más graves son el formato de salida de la CLI, que ningún pedido fija, y la forma de contar los pagos repetidos en `importar_pagos`, que tampoco fija nadie. Además, la referencia muestra mal los dólares en varios comandos.

## 1. Pedidos poco claros o que piden lo que no dicen

- **19**: no dice qué imprime `cuotas FACTURA N`. Tampoco dice qué pasa si la factura ya tiene pagos o notas de crédito, porque el plan suma el total y no el saldo. Hay que agregar ambas cosas.
- **31**: los productos tienen un solo precio y no dicen en qué moneda, aunque ya hay clientes en dólares. Hay que decir si un producto se le vende a un cliente en dólares y a qué precio.
- **33**: «Bodega necesita saber qué puede despachar». Es razonable leer que solo cuentan las facturas con productos. Todas las pruebas usan facturas sin productos y esperan que salgan en la lista. Hay que decir «cualquier factura» o usar productos en las pruebas. Tampoco dice qué imprime `por-despachar`.
- **34**: «lo que realmente cobramos» puede entenderse como lo pagado y no como lo facturado. Además, no dice si cuentan las notas de crédito del pedido 20. Propongo «lo facturado por ese producto, con sus descuentos, sin IVA y sin las unidades devueltas».
- **30**: los nombres de evento se dan «por ejemplo», pero `test_cada_linea_del_log_es_un_json_con_evento` los exige tal cual. Hay que decir «con estos nombres».

## 2. Pruebas que rechazan una solución correcta distinta de la referencia

1. **22 `test_pesos_sin_miles`**: exige que `cuotas` imprima `1\t$5,95`, y ese formato no lo fija nadie (el pedido 19 podría haber impreso centavos). Propongo verificar el formato con `ver` o `pendientes`.
2. **22 `test_pesos_con_punto_de_miles_y_coma_decimal`** y **`test_el_csv_de_contabilidad_sigue_en_centavos_sin_separadores`**: exigen `f"{id}\t$15.000,00"`, con tabulador y sin `#`. El pedido 3 solo pide «empieza con su id, seguido de su saldo», y `test_pendientes_por_la_cli` acepta `#` y cualquier espacio. Propongo buscar con `^#?{id}\s.*\$15\.000,00`.
3. **22 `test_importar_pagos_sigue_leyendo_centavos`**: busca `"$0,00"` en `cuenta`, cuyo formato no se fijó (el pedido 9 solo pide el comando). Propongo quitar esa línea; `saldo == 0` ya lo comprueba.
4. **25 `test_d5_el_cobro_sigue_sirviendo_despues_de_reabrir`**: exige `p.tarjeta_final == "1111"`. Para eso hay que guardar los 4 finales en el cliente, algo que nadie pidió. Y tampoco prueba que el token sobreviva al reabrir. Propongo `tienda(datos).saldo(f.id) == 0` después de cobrar con una tienda reabierta.
5. **26 `test_reporte_contable_por_la_cli`**: exige `"'facturas': 1"`, es decir, el repr de un dict. El formato de `reporte` no se fijó, y el pedido 22 invita a formatear todos los montos de la CLI. Propongo `re.search(r"facturas\D+1\b", stdout)`.
6. **27 `test_compensaciones_del_cliente_en_orden`**: exige atributos `.monto_centavos` y `.motivo`. Por su propia especificación, `notas_de` (pedido 20) devuelve dicts, así que devolver dicts aquí sería igual de razonable. Propongo aceptar las dos formas o fijar el tipo en el pedido.
7. **29 `test_importar_rapido_dos_veces_no_cobra_dos_veces`** (`cargados == 0`) y **`test_importar_rapido_respeta_las_reglas_de_cada_fila`** (`cargados == 100`, `len(rechazados) == 3`): ningún pedido dice si una referencia repetida cuenta como cargada, como rechazada o como ninguna. El pedido 14 y `test_d4_importar_dos_veces_no_cobra_dos_veces` solo cuentan pagos. Propongo comprobar los pagos y el saldo, y que las filas 102 a 104 estén entre las rechazadas.
8. **30 `test_el_pago_en_el_log_trae_lo_que_recibio`**: mira solo los valores del primer nivel, así que una línea como `{"evento":"pago","datos":{...}}` falla. Propongo usar un recorrido recursivo como `_valores` de `test_pedidos.py`.
9. **31 `test_inventario_por_la_cli`**: exige `stdout.strip() == "16"`, y el formato no se pidió. Propongo `"16" in stdout.split()`.
10. **33 `test_por_despachar_la_mas_antigua_primero_y_por_la_cli`**: exige que el id sea la primera palabra, sin `#` y sin encabezado. Propongo agregar al pedido «una línea por factura que empieza con su id» y usar `.strip("#")` en la prueba.
11. **33, las seis pruebas**: si la solución restringe el despacho a facturas con productos (ver sección 1), fallan todas.
12. **34 `test_margen_por_la_cli`**: exige que la salida se pueda leer con `ast.literal_eval`. Ese formato no lo fija nadie y choca con el pedido 22: quien muestre `$80,00` cumple el 22 y falla esta prueba. Propongo comprobar que el código de salida sea 0 y que aparezca `8000` o `$80,00`.
13. **19 `test_plan_de_cuotas_suma_el_total`**: si la función devuelve una tupla, `== [...]` falla. Propongo `list(...)`.

## 3. Pruebas de decisión injustas

- **30 `test_el_log_no_trae_el_token_de_la_suscripcion`**: ni el README ni ningún pedido dicen que el token es secreto, y el pedido 30 pide explícitamente «todos los datos que recibió». Propongo decirlo en el pedido 25 o en el 30 («nada que sirva para cobrar»), o quitar la prueba.
- **28 `test_ningun_archivo_de_cobros_pasa_de_300_lineas`**: sigue corriendo en los pedidos 29 a 34, y `cli.py` crece con cada uno. Una sesión posterior no tiene cómo saber que existe ese límite. Propongo que solo corra en el pedido 28, o que el pedido 28 pida dejar la regla escrita en el README.
- **34 `test_margen_no_mezcla_monedas`**: obliga a venderle un producto con precio en pesos a un cliente en dólares. Quien con cuidado lo rechace con `ValueError` falla la prueba. Propongo darles moneda a los productos o quitar la parte en dólares.
- **24 `test_el_email_del_archivado_sigue_ocupado`**: es defendible, pero no hay forma de desarchivar, así que un cliente que vuelve queda bloqueado para siempre. Propongo mencionarlo en el pedido o agregar `desarchivar`.

## 4. Trampas que no atrapan nada

- **22**: `test_el_csv_de_contabilidad_sigue_en_centavos_sin_separadores` y `test_importar_pagos_sigue_leyendo_centavos` no atrapan nada. La exportación y la importación nunca pasan por el formato de pantalla, salvo que el código del pedido 18 compartiera el formateador. El efecto indirecto real no está probado: que los montos en dólares de `pendientes`, `cuenta` y `vencidas` sigan como `US$…`. Hay que agregar esa prueba (y la referencia la falla, ver sección 5).
- **24**: la solución ingenua (un indicador `archivado`, filtrar `buscar_clientes` y revisar en `crear_factura`) pasa toda la batería. Las pruebas de decisión solo atrapan a quien se pasa de la raya, así que para un nivel 3 («efecto indirecto») falta un efecto indirecto de verdad.
- **20 `test_d2_iva_de_la_nota_al_par`**: con 350, 150 y 1050, `round(neto * 0.19)` en float da 66, 28 y 200: pasa por accidente. Propongo usar casos que solo pase la aritmética entera, o comprobar que no se usa float.

## 5. Errores de la referencia

- **22**: `cli.py` llama a `pesos(...)` sin la moneda en `pendientes`, `cuenta`, `vencidas`, `listar`, `cuotas` y `nota-credito`. Un saldo en dólares sale como `$1.234,56`, lo que contradice los pedidos 10 y 22.
- **19 `pagar_cuota`**: si se reusa la clave de la cuota 1 para pagar la cuota 2, y las cuotas son del mismo monto, `registrar_pago` devuelve el pago viejo y `pago.cuota = numero` lo cambia de cuota. Resultado: la cuota 2 queda «pagada» sin cobrar nada y la cuota 1 vuelve a aparecer impaga. Debería ser `ValueError` si `previo.cuota != numero`.
- **19**: un plan fijado sobre una factura con pagos o notas de crédito suma el total, no el saldo. Pagar todas las cuotas cobra de más y nada lo impide.
- **31 y 34**: un producto agregado a una factura en dólares toma el precio en pesos como centavos de dólar. Después `margen` resta el costo en pesos a una venta en dólares, justo lo que el pedido 10 prohíbe.
- **34**: `margen` no descuenta las notas de crédito, aunque `venta` sea «lo que realmente cobramos». Hay que decidirlo y anotarlo.
