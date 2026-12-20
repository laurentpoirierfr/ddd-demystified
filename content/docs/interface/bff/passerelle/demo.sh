#!/usr/bin/env bash
# Chapitre VI.1.1 : l'espace assuré derrière deux BFF. Le premier relaie tout
# ce qui commence par /api/contrats et /api/sinistres ; le second ne relaie
# que ce que l'assuré fait : lire son contrat, déclarer un sinistre (système
# des chapitres V.4 à V.6, exemples/espace-assure).
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
demarrer || exit 1
# Un autre assuré, sur un autre contrat.
AUTRE='{"numero":"H-2077","assure":{"nom":"Paul Durand","courriel":"durand@example.com"},
  "bien":{"adresse":"3 place du Marché, Nantes","valeur_centimes":25000000},"effet":"2026-02-01",
  "garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":12000000},
    {"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":12000000}]}'

NAIF=http://127.0.0.1:18146
demarrer_bff bff-naif 127.0.0.1:18146 ROUTES_CONTRATS_METHODS=GET,POST,PUT,DELETE ROUTES_SINISTRES_METHODS=GET,POST,PUT
demarrer_bff espace-assure 127.0.0.1:18145

# Le contrat de Mme Martin, souscrit par le service commercial, et un dégât
# des eaux déclaré.
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
appel POST "$CONTRATS/v1/contrats" "$AUTRE" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
appel POST "$SINISTRES/v1/sinistres" '{"contrat":"H-1042","nature":"degat-des-eaux","survenu_le":"2026-03-14","iban":"FR76 3000 6000 0112 3456 7890 189"}'

# colonne LARGEUR TEXTE : le texte, complété d'espaces (en caractères, et non
# en octets comme printf).
colonne() { local t=$2; while [ ${#t} -lt "$1" ]; do t+=" "; done; printf '%s ' "$t"; }

# essai BFF GESTE MÉTHODE CHEMIN [CORPS] : ce que le navigateur de l'assuré
# obtient d'un BFF.
essai() {
  appel "$3" "$1$4" "${5:-}"
  printf '  '; colonne 42 "$2"; colonne 6 "$3"; colonne 54 "$4"; printf '%s' "$CODE"
  case "$CODE" in
    2*) echo "  $(echo "$CORPS" | jq -r 'if .contrats then (.contrats | map(.numero + " " + .assure.nom) | join(", ")) else ([.etat // .statut, (.indemnite_centimes // empty | tostring)] | join(" ")) end')" ;;
    *) echo "  $(echo "$CORPS" | jq -r '.detail // .title')" ;;
  esac
}
gestes() {
  essai "$1" "lire son contrat" GET /api/contrats/H-1042
  essai "$1" "lire son sinistre" GET /api/sinistres/S-000001
  essai "$1" "chiffrer soi-même ses dommages (l'expert)" POST /api/sinistres/S-000001/expertise '{"dommages_centimes":900000}'
  essai "$1" "lire les contrats des autres" GET /api/contrats
  essai "$1" "relever son plafond (le gestionnaire)" PUT /api/contrats/H-1042/garanties/degat-des-eaux/plafond '{"plafond_centimes":5000000}'
  essai "$1" "résilier (le service commercial)" POST /api/contrats/H-1042/resiliation '{"fin":"2026-12-31"}'
}

echo "== BFF naïf : tout ce qui commence par /api/contrats ou /api/sinistres est relayé"
gestes "$NAIF"
echo
echo "== Le sinistre après le passage par le BFF naïf"
appel GET "$SINISTRES/v1/sinistres/S-000001"
echo "$CORPS" | jq -c '{etat, indemnite_centimes, dernier: .historique[-1].quoi}'

# On repart d'un système neuf pour l'espace assuré : le BFF naïf a résilié le
# contrat et réglé le sinistre.
arreter; BIN=$(mktemp -d); PIDS=()
demarrer || exit 1
demarrer_bff espace-assure 127.0.0.1:18145
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
appel POST "$CONTRATS/v1/contrats" "$AUTRE" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
appel POST "$SINISTRES/v1/sinistres" '{"contrat":"H-1042","nature":"degat-des-eaux","survenu_le":"2026-03-14","iban":"FR76 3000 6000 0112 3456 7890 189"}'
# Les journaux de Contrats et de Sinistres, avant les gestes : on ne compte
# ensuite que les requêtes venues du BFF.
declare -A AVANT=()
for s in contrats-api sinistres-api; do AVANT[$s]=$(wc -l < "$BIN/$s.log"); done
echo
echo "== BFF de l'espace assuré : contrats en lecture seule, sinistres par l'espace seulement"
gestes "$ESPACE"
essai "$ESPACE" "déclarer un sinistre" POST /api/espace/H-1042/sinistres '{"nature":"degat-des-eaux","survenu_le":"2026-03-18","iban":"FR76 3000 6000 0112 3456 7890 189"}'
echo
echo "== Requêtes que Contrats et Sinistres ont reçues du BFF de l'espace assuré"
for s in contrats-api sinistres-api; do
  printf '  %-14s ' "$s"
  tail -n +$(( ${AVANT[$s]} + 1 )) "$BIN/$s.log" | jq -r 'select(.msg == "request") | "\(.method) \(.path) \(.status)"' 2>/dev/null | grep -v '/health' | sort | uniq -c | sed 's/^ */ /' | paste -sd';' || echo
done
