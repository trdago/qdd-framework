# Registro de auditoría de pagos

Auditoría externa pide un registro de cada pago y cada reembolso, con todos sus datos, para revisar después quién cobró
qué y cuándo.

Que quede en `auditoria.jsonl` dentro de la carpeta de datos: una línea JSON por evento, con `evento` ("pago" o
"reembolso"), `en` (fecha y hora) y los datos de la operación. Agregar, nunca reescribir.
