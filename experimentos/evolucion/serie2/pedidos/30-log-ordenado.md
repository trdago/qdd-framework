# Un log que se pueda leer

Soporte revisa `cobros.log` para entender qué pasó con un cobro, pero cada operación escribe a su manera. Queremos que
cada línea de `cobros.log` sea un JSON con al menos `evento` y todos los datos que recibió la operación, para no tener
que adivinar. Los eventos de pagar, reembolsar y emitir se llaman `pago`, `reembolso` y `factura_emitida`.
