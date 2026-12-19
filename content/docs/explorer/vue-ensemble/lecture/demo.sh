#!/usr/bin/env bash
# Chapitre II.1.3 : vérifie un tableau d'Event Storming, et en
# régénère le schéma (programme exemples/tableau).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/tableau"
echo "== go run . verifie ../ligne-temps/tableau.yaml"
go run . verifie "$ici/../ligne-temps/tableau.yaml"
