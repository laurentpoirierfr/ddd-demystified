#!/usr/bin/env bash
# Chapitre IV.1.2 : construire, comparer et répartir des objets-valeurs (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . valeurs"
go run . valeurs
