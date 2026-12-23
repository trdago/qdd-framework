#!/bin/sh
# armar_referencia.sh <destino> <k>: la solución de referencia hasta el pedido k, como repo git con un commit por pedido.
set -e
AQUI=$(cd "$(dirname "$0")" && pwd)
rm -rf "$1"; cp -r "$AQUI/base" "$1"
find "$1" -name __pycache__ -prune -exec rm -rf {} +
G="git -C $1 -c user.name=ref -c user.email=ref@local -c core.hooksPath=/dev/null"
$G init -q -b main; $G add -A; $G commit -qm base
i=1
while [ "$i" -le "$2" ]; do
  n=$(printf %02d "$i")
  $G apply "$AQUI/referencia/$n.diff"; $G add -A; $G commit -qm "$n"
  i=$((i+1))
done
