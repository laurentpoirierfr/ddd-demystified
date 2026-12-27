#!/usr/bin/env bash
# Chapitre V.8.1 : les avenants datés dans l'agrégat du service (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go ; aucun conteneur : ce sont des tests du domaine.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
journal() { go test -count=1 -v -run "$1" ./internal/domain/contrat 2>&1 | grep -v -E "^(=== RUN|ok |FAIL	)" | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"; }
echo "== l'avenant rétroactif de Mme Martin"
journal 'TestLAvenantRetroactifDansLeService$'
echo
echo "== un changement, pas une valeur"
journal 'TestUnChangementPasUneValeur$'
echo
echo "== ce que l'agrégat refuse"
journal 'TestLesRefusDUnAvenantDate$'
