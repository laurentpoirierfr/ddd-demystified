#!/usr/bin/env bash
# Chapitre III.4.1 : les équipes mobilisées par chaque changement, selon l'organisation (programme exemples/strategie).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/strategie"
echo "== go run . equipes compare equipes.yaml"
go run . equipes compare equipes.yaml
for o in "par couche" "par contexte"; do
  echo "== go run . equipes detail equipes.yaml \"$o\""
  go run . equipes detail equipes.yaml "$o"
done
