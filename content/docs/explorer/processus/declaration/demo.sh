#!/usr/bin/env bash
# Chapitre II.2.2 : le processus de déclaration de sinistre, vérifié et dessiné (programme exemples/tableau).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/tableau"
go run . svg "$ici/tableau.yaml" > "$ici/tableau.svg"
echo "== go run . verifie tableau.yaml"
go run . verifie "$ici/tableau.yaml"
