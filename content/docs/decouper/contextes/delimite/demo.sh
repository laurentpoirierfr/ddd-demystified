#!/usr/bin/env bash
# Chapitre III.2.2 : le modèle unique et les modèles par contexte (programme exemples/contextes).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/contextes"
echo "== go run . parcontexte"
go run . parcontexte
