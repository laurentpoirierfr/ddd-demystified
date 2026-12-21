#!/usr/bin/env bash
# Chapitre VII.3.3 : la délégation et les gestes sensibles. Dans Contrats,
# un plafond au-delà de la délégation d'un gestionnaire ; dans l'espace
# assuré (Chromium), Mme Martin change l'IBAN de son indemnité, après avoir
# confirmé son identité.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
ICI=$(cd "$(dirname "$0")" && pwd)
# La fenêtre d'une authentification « récente » : 5 min par défaut,
# 10 s ici, pour ne pas attendre.
preparer_autorisation AUTH_RECENT=10s
C=$SIDECAR_CONTRATS/v1/contrats
S=$SIDECAR_SINISTRES/v1/sinistres
ligne() { printf '  %s%*s : %s\n' "$1" $(( 58 - ${#1} )) '' "$2"; }
geste() {
  local libelle=$1
  shift
  en "$@"
  ligne "$libelle" "$CODE$(echo "$CORPS" | jq -r 'if .status then " « " + .detail + " »" else "" end' 2>/dev/null)"
}
plafond() { echo "{\"plafond_centimes\":$(( $1 * 100 ))}"; }
# euros N : 180000 → « 180 000 € ».
euros() { echo "$1" | sed ':a;s/\B[0-9]\{3\}\>/ &/;ta;s/$/ €/'; }
incendie() { euros "$(echo "$CORPS" | jq -r '.garanties[] | select(.nature == "incendie") | .plafond_centimes / 100')"; }

echo "== Le plafond incendie de H-1042 : 140 000 € ; délégation d'un gestionnaire : 150 000 €"
geste "M. Lefebvre le porte à 150 000 €" lefebvre PUT "$C/H-1042/garanties/incendie/plafond" "$(plafond 150000)"
geste "M. Lefebvre le porte à 200 000 €" lefebvre PUT "$C/H-1042/garanties/incendie/plafond" "$(plafond 200000)"
geste "Mme Garnier, gestionnaire senior, le porte à 200 000 €" garnier PUT "$C/H-1042/garanties/incendie/plafond" "$(plafond 200000)"
geste "M. Lefebvre le ramène à 180 000 €" lefebvre PUT "$C/H-1042/garanties/incendie/plafond" "$(plafond 180000)"
geste "Mme Martin le porte à 300 000 €" martin PUT "$C/H-1042/garanties/incendie/plafond" "$(plafond 300000)"
for _ in $(seq 100); do en lefebvre GET "$SIDECAR_SINISTRES/v1/couvertures/H-1042"; [ "$(echo "$CORPS" | jq -r .version)" = 4 ] && break; sleep 0.1; done
ligne "la couverture vue de Sinistres, version $(echo "$CORPS" | jq -r .version)" "incendie $(incendie)"

echo
echo "== Chacun son contrat"
geste "Mme Martin lit H-1042" martin GET "$C/H-1042"
geste "Mme Martin lit H-2077, le contrat de M. Durand" martin GET "$C/H-2077"
geste "Mme Martin résilie H-2077" martin POST "$C/H-2077/resiliation" '{"fin":"2026-12-31"}'
geste "Mme Martin liste les contrats" martin GET "$C?limite=5"
geste "M. Durand résilie H-2077" durand POST "$C/H-2077/resiliation" '{"fin":"2026-12-31"}'

# Le dossier du chapitre VII.3.2 : déclaré avec l'IBAN d'un compte clos,
# expertisé, refusé par Indemnisation.
en martin POST "$S" "{\"contrat\":\"H-1042\",\"nature\":\"degat-des-eaux\",\"survenu_le\":\"2026-04-02\",\"iban\":\"$COMPTE_CLOS\"}"
D=$(echo "$CORPS" | jq -r .numero)
en lefebvre POST "$S/$D/mission" '{"expert":"roussel"}'
en roussel POST "$S/$D/expertise" '{"dommages_centimes":345000}'
etat_attendu "$S/$D" coordonnees_a_rectifier || exit 1

echo
echo "== Dans l'espace assuré, Mme Martin change l'IBAN de $D"
navigateur "$ICI/reauth.js" "$D" || exit 1
etat_attendu "$S/$D" regle || exit 1
ligne "le dossier, après le nouveau virement" "$(echo "$CORPS" | jq -r .etat), $(euros "$(echo "$CORPS" | jq -r '.indemnite_centimes / 100')")"
cp "$BIN/sortie/confirmer.png" "$ICI/confirmer.png"
