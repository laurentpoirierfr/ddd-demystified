#!/usr/bin/env bash
# Chapitre IV.2.1 : identité d'une entité, égalité d'un objet-valeur (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . identite"
go run . identite
