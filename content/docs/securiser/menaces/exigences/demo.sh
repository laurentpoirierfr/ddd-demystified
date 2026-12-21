#!/usr/bin/env bash
# Chapitre VII.1.3 : la cible tirée du registre des menaces
# (exemples/securite/menaces.yaml) : les sept exigences, puis, pour chaque
# acteur, les opérations qu'il doit pouvoir faire. Les chapitres VII.2, VII.3 et VII.7 la mettent en œuvre.
#   ./demo.sh > resultats.txt
# Nécessite Go.
set -euo pipefail
RACINE=$(cd "$(dirname "$0")/../../../../.." && pwd)
cd "$RACINE/exemples/securite"
export GOWORK=off
go run . | sed -n '/^== Par exigence/,/^$/p'
go run . -droits
