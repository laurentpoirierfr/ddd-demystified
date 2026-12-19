#!/usr/bin/env bash
# Chapitre III.2.1 : les champs du contrat unique utilisés par chaque métier (programme exemples/contextes).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/contextes"
echo "== go run . usages"
go run . usages
