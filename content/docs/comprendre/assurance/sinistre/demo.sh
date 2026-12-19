#!/usr/bin/env bash
# Chapitre I.2 : go run . decompte (programme exemples/assurance).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/assurance"
echo "== $(go version)"
echo "== go run . decompte"
go run . decompte
