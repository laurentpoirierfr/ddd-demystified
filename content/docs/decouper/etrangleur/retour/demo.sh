#!/usr/bin/env bash
# Chapitre III.6.3 : les tests de l'aiguillage, le retour arrière, et ce qui reste dans l'ancien système (programme exemples/anticorruption).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/anticorruption"
echo "== go test -v ./etrangleur"
go test -v -count=1 ./etrangleur 2>&1 | grep -E "^(=== RUN|--- |ok|FAIL|PASS)" | sed -E "s/ \([0-9.]+s\)//; s/\t[0-9.]+s$//"
echo "== go run . rendre historique/export.csv"
go run . rendre historique/export.csv
