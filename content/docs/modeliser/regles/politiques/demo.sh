#!/usr/bin/env bash
# Chapitre IV.5.3 : le barème selon la date, une politique réactive, et les tests (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . politiques"
go run . politiques
echo "== go test -v ./regles"
go test -v -count=1 ./regles 2>&1 | grep -E "^(--- |PASS|FAIL)" | sed -E "s/ \([0-9.]+s\)//"
