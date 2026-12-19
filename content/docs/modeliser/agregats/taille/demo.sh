#!/usr/bin/env bash
# Chapitre IV.2.3 : un grand agrégat ou trois petits, sur une année simulée (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . taille"
go run . taille
