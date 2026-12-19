#!/usr/bin/env bash
# Chapitre III.4.3 : une organisation fautive, refusée par le programme (programme exemples/strategie).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/strategie"
echo "== go run . equipes relations premier-jet.yaml \"premier jet\" carte.yaml"
go run . equipes relations "$ici/premier-jet.yaml" "premier jet" carte.yaml 2>&1 | grep -v "^exit status"
echo "(code de sortie : ${PIPESTATUS[0]})"
echo "== go run . equipes detail premier-jet.yaml \"premier jet\""
go run . equipes detail "$ici/premier-jet.yaml" "premier jet"
