#!/usr/bin/env bash
# Chapitre III.4.2 : les relations de la carte, devenues relations entre équipes (programme exemples/strategie).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/strategie"
echo "== go run . equipes relations equipes.yaml \"par contexte\" carte.yaml"
go run . equipes relations equipes.yaml "par contexte" carte.yaml
