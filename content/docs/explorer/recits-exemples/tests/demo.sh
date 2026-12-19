#!/usr/bin/env bash
# Chapitre II.4.3 : les exemples de la carte joués contre deux versions de la règle, puis go test (programme exemples/ateliers).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/ateliers"
for v in v1 v2; do
	echo "== go run . carte joue $v expertise/testdata/carte.yaml"
	go run . carte joue $v expertise/testdata/carte.yaml 2>&1 | grep -v '^exit status'
	echo "(code de sortie : ${PIPESTATUS[0]})"
	echo
done
echo "== go test -v ./expertise (durées masquées)"
go test -count=1 -v ./expertise | sed -E 's/\([0-9.]+s\)/(…s)/; s/[0-9.]+s$/…s/'
