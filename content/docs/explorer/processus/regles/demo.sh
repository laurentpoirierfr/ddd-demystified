#!/usr/bin/env bash
# Chapitre II.2.3 : les règles et les informations que le processus fait apparaître (programme exemples/tableau).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/tableau"
echo "== go run . verifie ../declaration/tableau.yaml"
go run . verifie "$ici/../declaration/tableau.yaml" | sed -n '/^Politiques/,$p'
