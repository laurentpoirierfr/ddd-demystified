#!/usr/bin/env bash
# Chapitre IV.5.2 : une spécification pour valider, expliquer et sélectionner (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . eligibilite"
go run . eligibilite
