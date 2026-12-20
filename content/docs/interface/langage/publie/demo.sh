#!/usr/bin/env bash
# Chapitre VI.3.2 : le langage publié par Sinistres (les natures, les états
# d'un dossier), de son contrat OpenAPI jusqu'aux mots de l'écran. Dans une
# copie jetable : un langage incomplet, puis un état nouveau.
#   ./demo.sh > resultats.txt
# Nécessite Go, Python 3, rsync, et Docker ou Podman.
. "$(dirname "$0")/../copie.sh"
ETATS='enum:"en_expertise,reglement_demande,coordonnees_a_rectifier,regle,sans_indemnite,refuse,annulation_demandee,a_recouvrer"'
NATURE_SIN='Nature     string            `json:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle"`'

echo "== Ce que l'écran sait dire"
cd "$BFF/frontend/src"
echo "  natures : $(sed -n '/^const natures: Record<Nature, string>/,/^}/p' api.ts | tail -n +2 | grep -c ':')"
echo "  états, avec un mot et une explication chacun : $(sed -n '/^export const etats: Record<Etat/,/^}/p' api.ts | tail -n +2 | grep -c 'mot:')"

echo
echo "== Sinistres publie la nature d'un dossier sans en donner la liste (comme avant ce chapitre)"
remplacer "$SIN/internal/adapters/httpapi/sinistres.go" "$NATURE_SIN" 'Nature     string            `json:"nature"`'
(cd "$SIN" && make -s openapi >/dev/null 2>&1)
gotest "$BFF" -run TestLangagePublie ./internal/compose | sed 's/^/  /'
remplacer "$SIN/internal/adapters/httpapi/sinistres.go" 'Nature     string            `json:"nature"`' "$NATURE_SIN"
(cd "$SIN" && make -s openapi >/dev/null 2>&1)

echo
echo "== Sinistres ajoute un état : en_contestation (l'assuré conteste l'expertise)"
remplacer "$SIN/internal/adapters/httpapi/sinistres.go" "$ETATS" "${ETATS%\"},en_contestation\""
(cd "$SIN" && make -s openapi >/dev/null 2>&1) && echo "  Sinistres : make openapi"
echo "  le BFF, sans rien changer :"
gotest "$BFF" -run TestLangagePublie ./internal/compose | sed 's/^/    /'

echo
echo "== Le BFF reprend l'état dans son contrat"
remplacer "$BFF/internal/compose/compose.go" "$ETATS" "${ETATS%\"},en_contestation\""
cd "$BFF"
make -s openapi >/dev/null 2>&1 && echo "  make openapi"
gotest "$BFF" -run 'TestLangagePublie|TestOpenAPISpec' ./internal/compose | sed 's/^/    /'
make -s web-types >/dev/null 2>&1 && echo "  make web-types"
echo "  tsc, sur l'application :"
tsc | sed -E 's/^/    /'
