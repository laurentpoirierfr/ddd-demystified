#!/usr/bin/env bash
# Chapitre II.5.1 : le glossaire et ses homonymes (programme exemples/langage).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/langage"
echo "== go run . glossaire glossaire.yaml"; go run . glossaire glossaire.yaml
