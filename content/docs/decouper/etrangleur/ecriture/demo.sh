#!/usr/bin/env bash
# Chapitre III.6.2 : la double écriture comparée au propriétaire unique (programme exemples/anticorruption).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur. Tirage à graine fixe : la sortie est la même à chaque exécution.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/anticorruption"
echo "== go run . doubler"
go run . doubler
