#!/usr/bin/env bash
# VIII.7.1 : une nouvelle garantie, dommages électriques, dans le bon ordre.
# Le système part de la version 1.0.0 ; Sinistres passe en 1.1.0, puis
# Contrats. Un contrat avec la nouvelle garantie, un sinistre, l'expertise.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../evolution.sh"
installer >/dev/null || exit 1
depart || exit 1
ouvrir || exit 1
sinistres_ouvrir || exit 1
trap 'sinistres_fermer; fermer' EXIT
T=$(jeton lefebvre)
versions() { ligne "versions" "Contrats $(version_de contrats-api), Sinistres $(version_de sinistres-api), schéma de Contrats $(schema_contrats)"; }

echo "== Avant : la version 1.0.0 partout"
versions
N0=$(numero)
appel "$T" POST "$API/v1/contrats" "$(souscription "$N0" "$INCENDIE,$CATNAT,$ELECTRIQUES")"
ligne "souscrire, avec la garantie" "$CODE"
refus | sed 's/^/    /'
N1=$(numero)
appel "$T" POST "$API/v1/contrats" "$(souscription "$N1" "$INCENDIE,$CATNAT")"
ligne "souscrire, sans elle" "$CODE ($N1)"
ligne "Sinistres connaît le contrat" "$(couverture "$N1")"
en martin@example.com assure POST /v1/sinistres "$(declaration "$N1" dommages-electriques)"
ligne "déclarer des dommages électriques" "$CODE"
refus | sed 's/^/    /'

echo
echo "== Sinistres d'abord"
contexte sinistres "$NOUVELLE" || exit 1
# Le port-forward suit un pod : celui de l'ancienne version est parti.
sinistres_fermer; sinistres_ouvrir || exit 1
versions
en martin@example.com assure POST /v1/sinistres "$(declaration "$N1" dommages-electriques)"
ligne "déclarer, sur ce même contrat" "$CODE, $(jq -r '"\(.etat) : \(.motif)"' <<<"$CORPS" | sed "s/contrat $N1, //")"

echo
echo "== Puis Contrats"
contexte contrats "$NOUVELLE" || exit 1
versions
N2=$(numero)
appel "$T" POST "$API/v1/contrats" "$(souscription "$N2" "$INCENDIE,$CATNAT,$ELECTRIQUES")"
ligne "souscrire, avec la garantie" "$CODE ($N2)"
jq -r '.garanties[] | select(.nature == "dommages-electriques") |
  "    \(.nature) : franchise \(.franchise.fixe_centimes / 100) €, plafond \(.plafond_centimes / 100) €, vétusté \(.vetuste_pourcent) %"' <<<"$CORPS"
ligne "Sinistres connaît le contrat" "$(couverture "$N2")"
ligne "vétusté, gardée par Sinistres" "$(vetuste_sinistres "$N2" dommages-electriques) %"
en martin@example.com assure POST /v1/sinistres "$(declaration "$N2" dommages-electriques)"
S=$(jq -r .numero <<<"$CORPS")
ligne "déclarer des dommages électriques" "$CODE, $(jq -r .etat <<<"$CORPS")"
en dupont@assurance.example gestionnaire POST "/v1/sinistres/$S/mission" '{"expert":"roussel"}'
en roussel@assurance.example expert POST "/v1/sinistres/$S/expertise" '{"dommages_centimes":120000}'
ligne "expertise : 1 200 € de dommages" "$CODE, indemnité $(jq -r '.indemnite_centimes / 100' <<<"$CORPS") €"
en dupont@assurance.example gestionnaire GET "/v1/sinistres/$S"
jq -r '.historique[] | .quoi' <<<"$CORPS" | grep '^expertise' | sed 's/^/    /'

echo
echo "== Le journal des contrats"
ligne "$N1 (Contrats 1.0.0)" "$(types_de contrats "$N1" | paste -sd ' ')"
ligne "$N2 (Contrats 1.1.0)" "$(types_de contrats "$N2" | paste -sd ' ')"
