#!/usr/bin/env bash
# Chapitre V.8.3 : suspendre, et la couverture à une date, par l'API ; ce qu'en fait Sinistres (exemples/contrats, exemples/sinistres).
#   ./demo.sh > resultats.txt
# Nécessite Go ; aucun conteneur : l'API tourne sur l'adaptateur en mémoire.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples"
echo "== les avenants datés par l'API de Contrats"
(cd contrats && go test -count=1 -v -run 'TestLesAvenantsDatesParLAPI$' ./internal/adapters/httpapi 2>&1 | grep -v -E "^(=== RUN|ok |FAIL	)" | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//")
echo
echo "== la suspension dans l'agrégat"
(cd contrats && go test -count=1 -v -run 'TestLaSuspension$' ./internal/domain/contrat 2>&1 | grep -v -E "^(=== RUN|ok |FAIL	)" | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//")
echo
echo "== ce que Sinistres fait de ces faits, tant qu'il ne les a pas appris"
(cd sinistres && go test -count=1 -v -run 'TestCeQueSinistresFaitDesAvenantsDates$' ./internal/adapters/messaging 2>&1 | grep -v -E "^(=== RUN|ok |FAIL	)" | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//")
