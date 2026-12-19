#!/usr/bin/env bash
# Chapitre III.3.3 : ce que touche un changement de modèle (programme exemples/strategie).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/strategie"
for c in Contrats Comptabilité "Gestion historique" Souscription; do
  echo "== go run . impact \"$c\" carte.yaml"
  go run . impact "$c" carte.yaml
done
