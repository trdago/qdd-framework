#!/bin/sh
# serie2/matriz.sh [hasta]: para cada pedido k de la serie 2, la referencia hasta k pasa todo lo activo hasta k (las dos
# series) y la de k-1 falla lo nuevo de k. Las nuevas que ya pasaban antes se listan: una decisión puede pasar antes.
AQUI=$(cd "$(dirname "$0")" && pwd)
HASTA=${1:-34}
W=$(mktemp -d)
for k in $(seq 18 "$HASTA"); do
  "$AQUI/armar_referencia.sh" "$W/p" "$k" >/dev/null
  "$AQUI/correr_oculta.sh" "$W/p" "$k" "$W/en-$k.json"
  "$AQUI/correr_oculta.sh" "$W/p" "$((k+1))" "$W/sig-$k.json"
done
python3 - "$W" "$HASTA" <<'PY'
import json, sys
w, hasta = sys.argv[1], int(sys.argv[2])
for k in range(18, hasta + 1):
    en = json.load(open(f"{w}/en-{k}.json")); sig = json.load(open(f"{w}/sig-{k}.json"))
    malas = [n.split("::")[-1] for n, v in en.items() if not v["ok"]]
    nuevas = {n: v for n, v in sig.items() if v["paso"] == k + 1}
    ya = [f'{n.split("::")[-1]} ({v["tipo"]})' for n, v in nuevas.items() if v["ok"]]
    linea = f"{k:2} pasa {len(en) - len(malas)}/{len(en)} · nuevas de {k + 1}: {len(nuevas)}, ya pasaban antes: {len(ya)}"
    print(" ".join([linea] + [str(ya)] * bool(ya) + ["FALLAN: " + str(malas)] * bool(malas)))
PY
rm -rf "$W"
