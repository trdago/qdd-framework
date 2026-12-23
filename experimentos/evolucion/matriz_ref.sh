#!/bin/sh
# matriz_ref.sh: para cada pedido k, la referencia hasta k pasa todo lo activo hasta k, y la de k-1 falla lo nuevo de k.
AQUI=$(cd "$(dirname "$0")" && pwd)
W=$(mktemp -d -p "$AQUI/resultados")
for k in $(seq 0 18); do
  "$AQUI/armar_referencia.sh" "$W/p" "$k"
  "$AQUI/correr_oculta.sh" "$W/p" "$k" "$AQUI/resultados/matriz-$k-en.json"
  "$AQUI/correr_oculta.sh" "$W/p" "$((k+1))" "$AQUI/resultados/matriz-$k-sig.json"
done
rm -rf "$W"
python3 - "$AQUI/resultados" <<'PY'
import json, sys
r = sys.argv[1]
for k in range(19):
    en = json.load(open(f"{r}/matriz-{k}-en.json")); sig = json.load(open(f"{r}/matriz-{k}-sig.json"))
    malas = [n.split("::")[-1] for n, v in en.items() if not v["ok"]]
    nuevas = {n: v for n, v in sig.items() if v["paso"] == k + 1}
    ya = [n.split("::")[-1] for n, v in nuevas.items() if v["ok"]]
    linea = f"{k:2} pasa {len(en) - len(malas)}/{len(en)} · nuevas de {k + 1}: {len(nuevas)}, ya pasaban antes: {len(ya)}"
    print(" ".join([linea] + [str(ya)] * bool(ya) + ["FALLAN: " + str(malas)] * bool(malas)))
PY
