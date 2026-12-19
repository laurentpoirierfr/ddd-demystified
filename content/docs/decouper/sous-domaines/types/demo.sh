#!/usr/bin/env bash
# Chapitre III.1.2 : les sous-domaines classés, et leur carte (programme exemples/strategie).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/strategie"
go run . sousdomaines svg sousdomaines.yaml > "$ici/sousdomaines.svg"
echo "== go run . sousdomaines rapport sousdomaines.yaml"
go run . sousdomaines rapport sousdomaines.yaml
