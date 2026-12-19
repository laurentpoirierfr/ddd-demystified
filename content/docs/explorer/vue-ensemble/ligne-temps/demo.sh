#!/usr/bin/env bash
# Chapitre II.1.2 : vérifie le tableau d'Event Storming de la page, et en
# régénère le schéma (programme exemples/tableau).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/tableau"
for t in brouillon tableau; do
	go run . svg "$ici/$t.yaml" > "$ici/$t.svg"
	echo "== go run . verifie $t.yaml"
	go run . verifie "$ici/$t.yaml"
	echo "(code de sortie : $?)"
	echo
done
