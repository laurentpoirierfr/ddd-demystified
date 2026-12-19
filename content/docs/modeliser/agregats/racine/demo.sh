#!/usr/bin/env bash
# Chapitre IV.2.2 : un contrat sans racine, une racine qui fuit, et la racine (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . racine"
go run . racine
echo "== go test -v ./contrat"
go test -v -count=1 ./contrat 2>&1 | grep -E "^(--- |PASS|FAIL)" | sed -E "s/ \([0-9.]+s\)//"
