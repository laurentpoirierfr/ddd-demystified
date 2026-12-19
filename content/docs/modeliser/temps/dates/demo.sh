#!/usr/bin/env bash
# Chapitre IV.6.1 : trois façons de garder un plafond, face à un avenant rétroactif (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . modeles-temps"
go run . modeles-temps
