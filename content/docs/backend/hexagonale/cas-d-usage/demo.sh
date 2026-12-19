#!/usr/bin/env bash
# Chapitre V.1.3 : les cas d'usage et l'API, testés sans base ni broker, sur l'adaptateur en mémoire (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
echo "== go test -v ./internal/domain/contrat ./internal/app ./internal/adapters/httpapi"
debut=$(date +%s%N)
go test -count=1 -v ./internal/domain/contrat ./internal/app ./internal/adapters/httpapi 2>&1 \
  | grep -E "^(--- |ok)" | sed -E "s/ \([0-9.]+s\)//; s/\t[0-9.]+s$//; s/\t/ /g"
echo "durée totale : moins de $(( ($(date +%s%N) - debut) / 1000000000 + 1 )) s, compilation comprise"
echo
echo "== les opérations du contrat OpenAPI (api/openapi.yaml)"
grep -E "^ +operationId:" api/openapi.yaml | sed -E "s/^ +operationId: /  /"
