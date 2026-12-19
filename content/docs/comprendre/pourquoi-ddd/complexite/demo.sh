#!/usr/bin/env bash
# Chapitre I.1.1 : le même sinistre calculé par trois programmes qui
# partagent les données, mais pas les règles.
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/pourquoi"
echo "== $(go version)"
echo "== go run . anemique"
go run . anemique
