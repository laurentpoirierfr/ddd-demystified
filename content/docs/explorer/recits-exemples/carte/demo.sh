#!/usr/bin/env bash
# Chapitre II.4.2 : la carte d'exemples de la règle d'expertise, dessinée (programme exemples/ateliers).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/ateliers"
go run . carte svg expertise/testdata/carte.yaml > "$ici/carte.svg"
echo "== carte expertise/testdata/carte.yaml"
grep -c '^      - cas:' expertise/testdata/carte.yaml | sed 's/^/exemples : /'
grep -c '^  - regle:' expertise/testdata/carte.yaml | sed 's/^/règles : /'
sed -n '/^questions:/,$p' expertise/testdata/carte.yaml | grep -c '^  - ' | sed 's/^/questions : /'
