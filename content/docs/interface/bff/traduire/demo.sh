#!/usr/bin/env bash
# Chapitre VI.1.3 : ce que le BFF de l'espace assuré garde, écarte et laisse
# passer ; et ce qu'il ne fait pas, décider (système des chapitres V.4 à V.6,
# exemples/espace-assure).
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
demarrer || exit 1
demarrer_bff espace-assure 127.0.0.1:18145
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
IBAN='"iban":"FR76 3000 6000 0112 3456 7890 189"'
appel POST "$ESPACE/api/espace/H-1042/sinistres" "{\"nature\":\"degat-des-eaux\",\"survenu_le\":\"2026-03-14\",$IBAN}"

# champs JSON : les chemins des champs (les tableaux réduits à leur premier
# élément), un par ligne.
champs() { jq -r '[paths(type != "object" and type != "array") | map(if type == "number" then "[]" else . end) | join(".")] | unique | .[]'; }
echo "== Les champs, chez les services et dans la réponse du BFF"
curl -s "$CONTRATS/v1/contrats/H-1042" | champs | sed 's/^/contrat./' > "$BIN/source"
curl -s "$SINISTRES/v1/sinistres?contrat=H-1042" | jq '.items' | champs | sed 's/^\[\]/sinistres.[]/' >> "$BIN/source"
curl -s "$ESPACE/api/espace/H-1042" | champs > "$BIN/bff"
echo "  $(wc -l < "$BIN/source") champs chez Contrats et Sinistres, $(wc -l < "$BIN/bff") dans la réponse du BFF"
echo "  écartés par le BFF :"
export LC_ALL=C # le même ordre pour sort et comm
# Les champs repris sous un autre nom comptent comme gardés.
sed -E 's/^contrat\.assure\.nom$/contrat.titulaire/; s/^contrat\.bien\.adresse$/contrat.adresse/; s/^sinistres\.\[\]\.historique\.\[\]\.le$/sinistres.[].depuis/' "$BIN/source" | sort -u > "$BIN/source.tri"
sort -u "$BIN/bff" > "$BIN/bff.tri"
comm -23 "$BIN/source.tri" "$BIN/bff.tri" | sed 's/^/    /'
echo "  repris sous un autre nom : assure.nom → titulaire, bien.adresse → adresse, la date de la dernière ligne de l'historique → depuis"

essai() {
  appel POST "$ESPACE/api/espace/H-1042/sinistres" "$2"
  echo "  $1 : $CODE $(echo "$CORPS" | jq -c 'if .status then {detail, errors: (.errors // [] | map(.location + " : " + .message))} | with_entries(select(.value != [])) else {numero, etat, motif} | with_entries(select(.value != null)) end')"
}
echo
echo "== Déclarer depuis l'espace : le BFF relaie, Sinistres décide"
avant=$(wc -l < "$BIN/sinistres-api.log")
essai "un vol, que le contrat ne couvre pas" "{\"nature\":\"vol\",\"survenu_le\":\"2026-04-02\",$IBAN}"
essai "un IBAN dont la clé est fausse      " '{"nature":"degat-des-eaux","survenu_le":"2026-04-02","iban":"FR76 3000 6000 0112 3456 7890 198"}'
essai "un sinistre survenu dans le futur   " "{\"nature\":\"degat-des-eaux\",\"survenu_le\":\"2099-01-01\",$IBAN}"
essai "un contrat glissé dans la saisie    " "{\"nature\":\"vol\",\"survenu_le\":\"2026-04-02\",\"contrat\":\"H-2077\",$IBAN}"
echo "  requêtes reçues par Sinistres : $(tail -n +$((avant + 1)) "$BIN/sinistres-api.log" | jq -r 'select(.msg == "request" and .method == "POST") | .status' | paste -sd' ')"

echo
echo "== Ce que le BFF importe : ni le domaine de Contrats, ni celui de Sinistres"
cd "$RACINE/exemples/espace-assure"
echo "  paquets des exemples contrats ou sinistres parmi ses dépendances : $(go list -deps ./... | grep -cE 'exemples/(contrats|sinistres)/')"
echo "  lignes de Go, tests exclus :"
for d in internal/compose internal/proxy internal/web cmd/bff; do
  printf '    %-18s %4d\n' "$d" "$(cat $(ls $d/*.go | grep -v _test.go) | wc -l)"
done
