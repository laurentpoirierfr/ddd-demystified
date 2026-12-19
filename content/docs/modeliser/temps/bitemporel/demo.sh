#!/usr/bin/env bash
# Chapitre IV.6.3 : l'historique bitemporel, ses lignes et ses lectures (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . bitemporel"
go run . bitemporel
echo "== go test -v ./temps"
go test -v -count=1 ./temps 2>&1 | grep -E "^(--- |PASS|FAIL)" | sed -E "s/ \([0-9.]+s\)//"
