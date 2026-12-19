#!/usr/bin/env bash
# Chapitre IV.4.2 : un événement dans son enveloppe ; événements maigres ou riches (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . contenu"
go run . contenu
