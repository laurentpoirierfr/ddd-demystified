#!/usr/bin/env bash
# Chapitre III.1.3 : la stratégie d'investissement par sous-domaine (programme exemples/strategie).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/strategie"
echo "== go run . sousdomaines rapport sousdomaines.yaml"
go run . sousdomaines rapport sousdomaines.yaml
