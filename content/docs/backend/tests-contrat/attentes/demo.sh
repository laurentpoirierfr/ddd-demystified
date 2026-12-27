#!/usr/bin/env bash
# Chapitre V.10.2 : les attentes de Sinistres, déduites de son décodeur.
# ./demo.sh > resultats.txt
# Nécessite Go, rsync et jq ; aucun conteneur. Travaille sur une copie jetable.
source "$(dirname "$0")/../copie.sh"
S=sinistres/internal/adapters/messaging
A="$SINISTRES/api/attentes-contrats.json"

echo "== les attentes de Sinistres, déduites de son code"
essai sinistres ./internal/adapters/messaging 'TestLesAttentesSontAJour$'
echo
echo "== l'en-tête du fichier api/attentes-contrats.json"
jq -c '{consommateur, producteur, topic, entetes, inconnus}' "$A" | sed 's/^/  /'
echo
echo "== ce que Contrats publie, et ce que Sinistres en lit"
ECH="$COPIE/echantillons"; mkdir -p "$ECH"
(cd "$CONTRATS" && ECHANTILLONS="$ECH" go test -count=1 -run 'TestEchantillons$' ./internal/adapters/messaging >/dev/null)
for nom in plafond-modifie souscrit; do
  f=$(ls "$ECH"/contrat.$nom.v*.json)
  publies=$(jq -r '.donnees | [paths(scalars) | map(if type == "number" then "[]" else . end) | join(".") | gsub("\\.\\[\\]"; "[]")] | unique | .[]' "$f")
  lus=$(jq -r --arg n "$nom" '.evenements[] | select(.nom == $n) | .champs[] | select(.sorte != "array") | .chemin' "$A")
  echo "  contrat.$nom :"
  echo "    publiés et lus :  $(comm -12 <(sort <<<"$publies") <(sort <<<"$lus") | wc -l)"
  echo "    publiés, non lus : $(comm -23 <(sort <<<"$publies") <(sort <<<"$lus") | paste -sd' ')"
done
echo
echo "== Sinistres veut lire le téléphone de l'assuré"
changer $S/events.go 's/^(\t\tCourriel string `json:"courriel"`)$/\1\n\t\tTelephone string `json:"telephone"`/'
echo "  ses tests :"
resultat sinistres ./internal/adapters/messaging 'TestLesAttentesSontAJour$'
echo "  le fichier régénéré (UPDATE_ATTENTES=1), et ce qui change :"
(cd "$SINISTRES" && UPDATE_ATTENTES=1 go test -count=1 -run 'TestLesAttentesSontAJour$' ./internal/adapters/messaging >/dev/null)
chemins() { jq -r '.evenements[] | select(.nom == "souscrit") | .champs[] | "\(.chemin) (\(.sorte))"' "$1"; }
diff <(chemins "$RACINE/exemples/sinistres/api/attentes-contrats.json") <(chemins "$A") | grep -E '^[<>]' | sed 's/^>/    souscrit, champ lu en plus :/; s/^</    souscrit, champ lu en moins :/'
true
