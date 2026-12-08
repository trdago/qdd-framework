#!/bin/sh
# serie2/revisar.sh: la revisión ciega de la serie 2 (gasta uso: solo con pedido aprobado). Una sesión sin el RFC ni
# QDD lee los pedidos, la batería y la referencia en una carpeta aparte y deja su informe en
# resultados/serie2-revision.md.
set -e
AQUI=$(cd "$(dirname "$0")" && pwd)
W=$(mktemp -d)
mkdir -p "$W/pedidos" "$W/oculta" "$W/referencia"
cp "$AQUI/../pedidos/"*.md "$AQUI/pedidos/"*.md "$W/pedidos/"
cp "$AQUI/../oculta/"*.py "$AQUI/oculta/"*.py "$W/oculta/"
"$AQUI/armar_referencia.sh" "$W/ref" 34 >/dev/null
cp -r "$W/ref/cobros" "$W/ref/tests" "$W/ref/README.md" "$W/referencia/"
rm -rf "$W/ref"
cd "$W"
claude -p "$(cat "$AQUI/revision.md")" --model claude-opus-5-5 --tools "Read,Grep,Glob" --setting-sources "" \
  --strict-mcp-config --mcp-config '{"mcpServers": {}}' --no-session-persistence --max-budget-usd 6 \
  > "$AQUI/../resultados/serie2-revision.md"
rm -rf "$W"
echo "informe en $AQUI/../resultados/serie2-revision.md"
