#!/usr/bin/env bash
# Chapitre V.3.2 : le contrat OpenAPI généré, et un champ renommé (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur. Modifie dto.go le temps de la démonstration, puis le remet.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
dto=internal/adapters/httpapi/dto.go spec=api/openapi.yaml
copie=$(mktemp -d)
cp "$dto" "$spec" "$copie"/
trap 'cp "$copie/dto.go" "$dto"; cp "$copie/openapi.yaml" "$spec"; rm -rf "$copie"' EXIT
filtre() { grep -E "^(--- |ok|FAIL|PASS)|_test.go:[0-9]+:" | sed -E "s/ \([0-9.]+s\)//; s/\t[0-9.]+s$//; s/^ +//"; }

echo "== le contrat versionné : api/openapi.yaml"
echo "lignes      : $(wc -l < "$spec")"
echo "opérations  : $(grep -c '^ *operationId:' "$spec")"
echo "schémas     : $(awk '/^  schemas:/{s=1;next} s&&/^    [A-Za-z]/{n++} END{print n}' "$spec")"
echo
echo "== le code et le contrat versionné concordent"
go test -count=1 -v -run 'TestOpenAPISpec' ./internal/adapters/httpapi 2>&1 | filtre
echo
echo "== renommer plafond_centimes en plafond, dans la commande modifier-plafond"
sed -i -E 's/(PlafondCentimes int64 +)`json:"plafond_centimes" minimum:"0" example:"500000"`/\1`json:"plafond" minimum:"0" example:"500000"`/' "$dto"
grep -q '`json:"plafond" minimum' "$dto" || { echo "le renommage n'a pas eu lieu" >&2; exit 1; }
go test -count=1 -run 'TestOpenAPISpec' ./internal/adapters/httpapi 2>&1 | filtre
echo
echo "== ce que le contrat régénéré change"
UPDATE_OPENAPI=1 go test -count=1 -run 'TestOpenAPISpec' ./internal/adapters/httpapi >/dev/null 2>&1
diff -u "$copie/openapi.yaml" "$spec" | grep -E "^[-+] " 
echo
echo "== un client écrit pour l'ancien contrat"
sortie=$(go test -count=1 -run 'TestCommandes' ./internal/adapters/httpapi 2>&1)
echo "$sortie" | grep -oE "^ +api_test.go:[0-9]+: [A-Z]+ [^ ]+ : [0-9]+" | sed -E "s/^ +//"
echo "$sortie" | grep -oE "location:[^ ]+ message:[^]]+" | sed -E "s/ value:.*//; s/^/  /"
