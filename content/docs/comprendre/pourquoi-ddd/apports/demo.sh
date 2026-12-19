#!/usr/bin/env bash
# Chapitre I.1.2 : le même sinistre avec un modèle du domaine, puis les
# tests qui fixent les règles des conditions générales.
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/pourquoi"
echo "== $(go version)"
echo "== go run . domaine"
go run . domaine
echo
echo "== go test -v ./domaine (durées masquées)"
go test -count=1 -v ./domaine | sed -E 's/\([0-9.]+s\)/(…s)/; s/[0-9.]+s$/…s/'
