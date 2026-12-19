#!/usr/bin/env bash
# Chapitre IV.4.1 : les événements produits par une suite de commandes (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . evenements"
go run . evenements
echo "== go test -v -run Evenement ./contrat"
go test -v -count=1 -run Evenement ./contrat 2>&1 | grep -E "^(--- |PASS|FAIL)" | sed -E "s/ \([0-9.]+s\)//"
