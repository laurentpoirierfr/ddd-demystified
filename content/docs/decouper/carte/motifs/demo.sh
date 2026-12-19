#!/usr/bin/env bash
# Chapitre III.3.1 : une carte fautive, refusée par le programme (programme exemples/strategie).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/strategie"
echo "== go run . carte rapport fautive.yaml"
go run . carte rapport "$ici/fautive.yaml" 2>&1 | grep -v "^exit status"
echo "(code de sortie : ${PIPESTATUS[0]})"
