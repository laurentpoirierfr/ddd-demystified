#!/usr/bin/env bash
# Annexe B.3 : le glossaire vivant, contexte par contexte (programme exemples/langage).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/langage"
echo "== go run . glossaire glossaire.yaml"; go run . glossaire glossaire.yaml
for c in souscription contrats sinistres indemnisation; do
  echo; echo "== go run . table glossaire.yaml $c"; go run . table glossaire.yaml "$c"
done
