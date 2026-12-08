#!/bin/sh
# serie2/armar_referencia.sh <destino> <k>: la referencia hasta el pedido k (18 a 34): la de la serie 1 en el 18 y un
# commit por pedido de la serie 2.
set -e
AQUI=$(cd "$(dirname "$0")" && pwd)
"$AQUI/../armar_referencia.sh" "$1" 18
G="git -C $1 -c user.name=ref -c user.email=ref@local -c core.hooksPath=/dev/null"
i=19
while [ "$i" -le "$2" ]; do
  $G apply "$AQUI/referencia/$i.diff"; $G add -A; $G commit -qm "$i"
  i=$((i+1))
done
