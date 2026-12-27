#!/usr/bin/env bash
# Chapitre V.9.3 : le devis sans compte par l'API, son explication, les grilles réservées (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go ; aucun conteneur : l'API tourne sur l'adaptateur en mémoire.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
echo "== le devis par l'API"
go test -count=1 -v -run 'TestLeDevisParLAPI$' ./internal/adapters/httpapi 2>&1 | grep -v -E "^(=== RUN|ok |FAIL	)" | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
