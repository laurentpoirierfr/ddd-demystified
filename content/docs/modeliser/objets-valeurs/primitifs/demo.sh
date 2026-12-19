#!/usr/bin/env bash
# Chapitre IV.1.1 : la règle d'indemnité en types primitifs, et en objets-valeurs (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . primitifs"
go run . primitifs
echo "== go build -tags casse ./casse"
go build -tags casse ./casse 2>&1
echo "(code de sortie : $?)"
