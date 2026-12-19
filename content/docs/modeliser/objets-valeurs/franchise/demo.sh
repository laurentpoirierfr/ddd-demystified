#!/usr/bin/env bash
# Chapitre IV.1.3 : la franchise fixe et la franchise proportionnelle (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . franchise"
go run . franchise
echo "== go test -v ./valeur"
go test -v -count=1 ./valeur 2>&1 | grep -E "^(--- |PASS|FAIL)" | sed -E "s/ \([0-9.]+s\)//"
