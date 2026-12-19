#!/usr/bin/env bash
# Chapitre IV.5.1 : la prime de cinq prospects, et ses dépendances (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
echo "== go run . tarif"
go run . tarif
echo "== go list -f {{.ImportPath}} : {{join .Imports \", \"}} ./enfouie ./regles"
go list -f "{{.ImportPath}} : {{join .Imports \", \"}}" ./enfouie ./regles | sed "s#github.com/laurentpoirierfr/ddd-demystified/exemples/##g"
