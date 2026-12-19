#!/usr/bin/env bash
# Chapitre II.4.1 : le récit de la déclaration par téléphone, vérifié et dessiné (programme exemples/ateliers).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/ateliers"
go run . recit svg "$ici/recit.yaml" > "$ici/recit.svg"
echo "== go run . recit verifie recit.yaml"
go run . recit verifie "$ici/recit.yaml"
