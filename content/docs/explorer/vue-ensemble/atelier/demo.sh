#!/usr/bin/env bash
# Chapitre II.1.1 : vérifie le tableau d'Event Storming de la page, et en
# régénère le schéma (programme exemples/tableau).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/tableau"
go run . svg "$ici/legende.yaml" > "$ici/legende.svg"
go run . verifie "$ici/legende.yaml"
