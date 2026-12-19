#!/usr/bin/env bash
# Chapitre III.2.3 : la part de champs communs entre deux métiers (programme exemples/contextes).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/contextes"
echo "== go run . similarite"
go run . similarite
