#!/usr/bin/env bash
# Chapitre VI.3.1 : un seul contrat, du code du BFF aux types de
# l'application. Ce que produit la chaîne, puis un champ renommé dans le BFF,
# dans une copie jetable : où la chaîne l'arrête.
#   ./demo.sh > resultats.txt
# Nécessite Go, Python 3, rsync, et Docker ou Podman.
. "$(dirname "$0")/../copie.sh"

echo "== La chaîne : le code du BFF → api/openapi.yaml → frontend/src/generated/espace.ts"
cd "$BFF"
printf '  api/openapi.yaml                  %4d lignes, schémas : %s\n' "$(wc -l < api/openapi.yaml)" \
  "$(sed -n '/^  schemas:/,/^[a-z]/p' api/openapi.yaml | grep -E '^    [A-Za-z]+:$' | tr -d ' :' | paste -sd' ')"
printf '  frontend/src/generated/espace.ts  %4d lignes, générées par openapi-typescript\n' "$(wc -l < frontend/src/generated/espace.ts)"
echo "  types écrits à la main dans api.ts : $(grep -cE '^export type [A-Za-z]+ = \{' frontend/src/api.ts)"

echo
echo "== Le BFF renomme indemnite_centimes en indemnite"
remplacer internal/compose/compose.go 'Indemnite int64     `json:"indemnite_centimes"`' 'Indemnite int64     `json:"indemnite"`'
echo "  go test ./internal/compose :"
gotest "$BFF" -run TestOpenAPISpec ./internal/compose | sed 's/^/    /'
make -s openapi >/dev/null 2>&1 && echo "  make openapi : le contrat suit le code"
make -s web-types >/dev/null 2>&1 && echo "  make web-types : les types suivent le contrat"
echo "  tsc, sur l'application :"
tsc | sed 's/^/    /'

echo
echo "== Avec des types écrits à la main, la compilation passe, et l'écran affiche :"
docker run --rm docker.io/library/node:24-alpine node -e \
  'const euros = (c) => (c / 100).toLocaleString("fr-FR", { style: "currency", currency: "EUR" }); console.log("  indemnité : " + euros(({ numero: "S-000001", indemnite: 170000 }).indemnite_centimes))'
