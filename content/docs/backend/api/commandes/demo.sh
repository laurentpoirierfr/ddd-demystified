#!/usr/bin/env bash
# Chapitre V.3.1 : chaque route de l'API, et l'événement qu'elle produit (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur : l'API tourne sur l'adaptateur en mémoire.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
echo "== les routes de l'API, dans l'ordre de la vie du contrat H-1042"
go test -count=1 -v -run 'TestChaqueRouteSonEvenement' ./internal/adapters/httpapi 2>&1 \
  | grep -E "^ +demo_test|^--- |^(PASS|FAIL)$" | sed -E "s/^ +demo_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
