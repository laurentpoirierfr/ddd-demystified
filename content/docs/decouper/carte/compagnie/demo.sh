#!/usr/bin/env bash
# Chapitre III.3.2 : la carte des contextes de la compagnie (programme exemples/strategie).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/strategie"
go run . carte svg carte.yaml > "$ici/carte.svg"
echo "== go run . carte rapport carte.yaml"
go run . carte rapport carte.yaml
