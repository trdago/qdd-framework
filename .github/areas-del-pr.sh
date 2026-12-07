#!/bin/sh
# Qué áreas toca un PR, para que el CI corra lo pesado solo donde hace falta (RFC 0020, «El CI de un PR»).
# Uso: areas-del-pr.sh <evento> <rama base>. Escribe go=, ui= y npm= (true o false), una por línea, para $GITHUB_OUTPUT.
# Lo estructural no pasa por aquí: corre siempre. Ante la duda, todo: otro evento que un PR, una base que git no conoce
# o un cambio en el propio CI o en el Makefile.
set -u

todo() {
	printf 'go=true\nui=true\nnpm=true\n'
	exit 0
}

[ "$1" = pull_request ] || todo
cambiados=$(git diff --name-only "$2"...HEAD 2>/dev/null) || todo
printf '%s\n' "$cambiados" | grep -qE '^(\.github/|Makefile$)' && todo

area() {
	printf '%s\n' "$cambiados" | grep -qE "$2" && { echo "$1=true"; return; }
	echo "$1=false"
}

area go '^(cli/|\.qdd/core/|e2e/)'
area ui '^cli/ui/'
area npm '^npm/'
