#!/usr/bin/env bash
# Chapitre III.5.1 : l'export du système historique, tel quel (programme exemples/anticorruption).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/anticorruption"
echo "== go run . brut historique/export.csv"
go run . brut historique/export.csv
