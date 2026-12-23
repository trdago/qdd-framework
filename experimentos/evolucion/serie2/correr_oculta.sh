#!/bin/sh
# correr_oculta.sh <proyecto> <paso> <salida.json>: la batería oculta de las dos series contra un proyecto, hasta <paso>.
set -e
AQUI=$(cd "$(dirname "$0")" && pwd)
TRABAJO=$(mktemp -d)
cp -r "$AQUI/../oculta/." "$AQUI/oculta/." "$TRABAJO/"
cd "$TRABAJO"
EVOLUCION_PROYECTO="$1" EVOLUCION_PASO="$2" EVOLUCION_SALIDA="$3" PYTHONPATH="$1:$TRABAJO" \
  "$AQUI/../.venv/bin/python" -m pytest -q -p no:cacheprovider -o addopts="" --rootdir="$TRABAJO" "$TRABAJO" >/dev/null 2>&1 || true
rm -rf "$TRABAJO"
