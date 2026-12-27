#!/usr/bin/env bash
# Chapitre V.9.1 : les règles du tarif dans le service (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go ; aucun conteneur : ce sont des tests du domaine.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
journal() { go test -count=1 -v -run "$1" ./internal/domain/tarif 2>&1 | grep -v -E "^(=== RUN|ok |FAIL	)" | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"; }
echo "== la règle du chapitre IV.5, portée dans le service"
journal 'TestLaRegleDuChapitreIV5$'
echo
echo "== la grille se choisit à deux dates"
journal 'TestLaGrilleSeChoisitADeuxDates$'
echo
echo "== ce que le devis refuse"
journal 'TestLesRefusDuDevis$'
