#!/usr/bin/env bash
# Chapitre VII.5.1 : où vont les données de Mme Martin ? Après les gestes du
# chapitre VII.4, l'inventaire de chaque lieu où elles se trouvent.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
. "$(dirname "$0")/../../tracer/scenario.sh"
. "$(dirname "$0")/../inventaire.sh"

echo "== Les données personnelles de Mme Martin, lieu par lieu"
inventaire
