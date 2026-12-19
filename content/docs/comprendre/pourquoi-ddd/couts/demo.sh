#!/usr/bin/env bash
# Chapitre I.1.3 : ce que coûte le modèle du domaine, en lignes de Go.
#   ./demo.sh > resultats.txt
# Compte les lignes non vides et hors commentaires. Nécessite awk.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/pourquoi"
lignes() { cat "$@" | awk 'NF && $1 !~ /^\/\//' | wc -l; }
printf '%-28s %6s\n' "Fichiers" "Lignes"
printf '%-28s %6s\n' "anemique/*.go" "$(lignes anemique/*.go)"
printf '%-28s %6s\n' "domaine/*.go (hors tests)" "$(lignes $(ls domaine/*.go | grep -v _test))"
printf '%-28s %6s\n' "domaine/*_test.go" "$(lignes domaine/*_test.go)"
