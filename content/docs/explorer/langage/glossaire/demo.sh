#!/usr/bin/env bash
# Chapitre II.5.2 : les termes du contexte des sinistres (programme exemples/langage).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/langage"
echo "== go run . table glossaire.yaml sinistres"; go run . table glossaire.yaml sinistres
