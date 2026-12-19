#!/usr/bin/env bash
# Chapitre V.3.3 : les refus tels que les voit le client, et le dialogue de l'ETag (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur : l'API tourne sur l'adaptateur en mémoire.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
for t in TestLesRefusEnHTTP TestDialogueETag; do
  echo "== $t"
  go test -count=1 -v -run "^$t\$" ./internal/adapters/httpapi 2>&1 \
    | grep -E "^ +(demo_test|  )|^--- |^(PASS|FAIL)$" | sed -E "s/^ +demo_test.go:[0-9]+: /  /; s/^ {9}/    /; s/ \([0-9.]+s\)//"
  echo
done
