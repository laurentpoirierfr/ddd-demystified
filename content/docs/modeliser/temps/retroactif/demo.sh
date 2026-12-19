#!/usr/bin/env bash
# Chapitre IV.6.2 : le dossier réglé avant l'avenant rétroactif, et son complément (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . retroactif"
go run . retroactif
