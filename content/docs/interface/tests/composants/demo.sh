#!/usr/bin/env bash
# Chapitre VI.4.1 : les tests de composants de l'espace assuré (Vitest,
# Testing Library, jsdom), devant un faux BFF typé par le contrat. Puis, dans
# une copie jetable : le contrat change, et les données de test le suivent.
#   ./demo.sh > resultats.txt
# Nécessite Go, Python 3, rsync, et Docker ou Podman.
. "$(dirname "$0")/../../langage/copie.sh"
vitest() {
  docker run --rm --userns=keep-id -e HOME=/tmp --volume "$BFF/frontend:/app" --workdir /app \
    docker.io/library/node:24-alpine npx vitest run --reporter=verbose 2>&1 | sed -E 's/\x1b\[[0-9;]*m//g'
}

echo "== Les tests de composants"
vitest | grep -E '^ +[✓×]|Tests +[0-9]|Duration' | sed -E 's/^ +/  /; s/ [0-9]+ms$//'

echo
echo "== Le contrat renomme indemnite_centimes en indemnite (types régénérés)"
remplacer "$BFF/internal/compose/compose.go" 'Indemnite int64     `json:"indemnite_centimes"`' 'Indemnite int64     `json:"indemnite"`'
(cd "$BFF" && make -s openapi >/dev/null 2>&1 && make -s web-types >/dev/null 2>&1)
echo "  tsc, sur l'application et ses tests :"
tsc | sed 's/^/    /'
