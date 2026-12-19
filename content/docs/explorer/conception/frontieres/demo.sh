#!/usr/bin/env bash
# Chapitre II.3.3 : les passages d'un agrégat à l'autre (programme exemples/tableau).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/tableau"
echo "== go run . verifie ../agregats/tableau.yaml"
go run . verifie "$ici/../agregats/tableau.yaml" | sed -n '/^Passages/,/^Questions/p' | sed '$d'
