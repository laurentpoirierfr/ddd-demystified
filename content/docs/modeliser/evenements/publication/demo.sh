#!/usr/bin/env bash
# Chapitre IV.4.3 : trois façons de publier, avec des pannes (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . publication"
go run . publication
