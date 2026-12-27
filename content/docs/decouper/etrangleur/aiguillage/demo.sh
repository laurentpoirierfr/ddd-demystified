#!/usr/bin/env bash
# Chapitre III.6.1 : l'aiguillage, et la reprise contrat par contrat (programme exemples/anticorruption).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/anticorruption"
echo "== go run . aiguiller historique/export.csv"
go run . aiguiller historique/export.csv
