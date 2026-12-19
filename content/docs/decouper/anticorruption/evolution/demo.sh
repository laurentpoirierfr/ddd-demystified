#!/usr/bin/env bash
# Chapitre III.5.3 : les tests de la couche, et un export qui change (programme exemples/anticorruption).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/anticorruption"
echo "== go test -v ./acl"
go test -v -count=1 ./acl 2>&1 | grep -E "^(=== RUN|--- |ok|FAIL|PASS)" | sed -E "s/ \([0-9.]+s\)//; s/\t[0-9.]+s$//"
echo "== go run . traduire historique/export-v2.csv"
go run . traduire historique/export-v2.csv | grep -v "^        "
