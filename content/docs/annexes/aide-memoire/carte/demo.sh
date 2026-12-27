#!/usr/bin/env bash
# Annexe C.3 : la carte des contextes de la compagnie, vérifiée (programme exemples/strategie).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/strategie"
echo "== go run . carte rapport carte.yaml"
go run . carte rapport carte.yaml
