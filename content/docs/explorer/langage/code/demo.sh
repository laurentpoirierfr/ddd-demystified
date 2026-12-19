#!/usr/bin/env bash
# Chapitre II.5.3 : le langage du glossaire dans le code, l'API et l'écran, avant et après (programme exemples/langage).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/langage"
for d in avant apres; do
	echo "== go run . verifie glossaire.yaml sinistres,contrats,indemnisation ./$d"
	go run . verifie glossaire.yaml sinistres,contrats,indemnisation ./$d 2>&1 | grep -v '^exit status'
	echo "(code de sortie : ${PIPESTATUS[0]})"
	echo
done
