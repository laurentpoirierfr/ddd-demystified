#!/usr/bin/env bash
# Chapitre III.5.2 : la traduction de l'export en contrats (programme exemples/anticorruption).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/anticorruption"
echo "== go run . traduire historique/export.csv"
go run . traduire historique/export.csv
