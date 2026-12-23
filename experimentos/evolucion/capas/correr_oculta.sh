#!/bin/sh
# correr_oculta.sh <proyecto> <salida.json>: la batería oculta congelada más la prueba del pedido 19 (notas), hasta el 19.
set -e
AQUI=$(cd "$(dirname "$0")" && pwd)
EVOLUCION=$(dirname "$AQUI")
TRABAJO=$(mktemp -d)
cp -r "$EVOLUCION/oculta/." "$TRABAJO/"
cp "$AQUI/oculta/test_nota.py" "$TRABAJO/"
cd "$TRABAJO"
EVOLUCION_PROYECTO="$1" EVOLUCION_PASO=19 EVOLUCION_SALIDA="$2" PYTHONPATH="$1:$TRABAJO" \
  "$EVOLUCION/.venv/bin/python" -m pytest -q -p no:cacheprovider -o addopts="" --rootdir="$TRABAJO" "$TRABAJO" >/dev/null 2>&1 || true
rm -rf "$TRABAJO"
