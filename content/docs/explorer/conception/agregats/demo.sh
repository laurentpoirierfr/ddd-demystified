#!/usr/bin/env bash
# Chapitre II.3.1 : un premier jet refusé, puis le processus avec ses agrégats (programme exemples/tableau).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/tableau"
for t in premier-jet tableau; do
	go run . svg "$ici/$t.yaml" > "$ici/$t.svg"
	echo "== go run . verifie $t.yaml"
	go run . verifie "$ici/$t.yaml" 2>&1 | grep -v '^exit status'
	echo "(code de sortie : ${PIPESTATUS[0]})"
	echo
done
