#!/usr/bin/env bash
# Chapitre VII.1.1 : le registre des menaces (exemples/securite/menaces.yaml),
# confronté aux contrats OpenAPI de Contrats, Sinistres et l'espace assuré.
# Puis, dans une copie jetable : une opération ajoutée à Sinistres, sans
# entrée dans le registre.
#   ./demo.sh > resultats.txt
# Nécessite Go et rsync.
set -uo pipefail
RACINE=$(cd "$(dirname "$0")/../../../../.." && pwd)
export GOWORK=off
cd "$RACINE/exemples/securite" && go run . 2>&1

C=$(mktemp -d)
trap 'rm -rf "$C"' EXIT
mkdir -p "$C/exemples"
rsync -a "$RACINE/exemples/securite" "$C/exemples/"
for m in contrats sinistres espace-assure; do
  mkdir -p "$C/exemples/$m/api" && cp "$RACINE/exemples/$m/api/openapi.yaml" "$C/exemples/$m/api/"
done
echo
echo "== Sinistres publie une nouvelle opération : clôturer un dossier"
python3 - "$C/exemples/sinistres/api/openapi.yaml" <<'PY'
import sys
p = sys.argv[1]
s = open(p).read()
ajout = '''  /v1/sinistres/{numero}/cloture:
    post:
      operationId: cloturer-sinistre
      summary: Clôturer un dossier
'''
s = s.replace("paths:\n", "paths:\n" + ajout, 1)
open(p, "w").write(s)
PY
(cd "$C/exemples/securite" && go test -count=1 . 2>&1) | grep -E '^\s+registre_test|^(ok|FAIL)\s' | sed -E 's/^\s+/  /; s/\t[0-9.]+s$//'
