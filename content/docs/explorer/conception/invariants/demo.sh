#!/usr/bin/env bash
# Chapitre II.3.2 : les agrégats du processus et leurs invariants (programme exemples/tableau).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/tableau"
echo "== go run . verifie ../agregats/tableau.yaml"
go run . verifie "$ici/../agregats/tableau.yaml" | sed -n '/^Agrégats/,/^Passages/p' | sed '$d'
