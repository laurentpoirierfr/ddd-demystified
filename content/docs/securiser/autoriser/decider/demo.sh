#!/usr/bin/env bash
# Chapitre VII.3.2 : Sinistres décide. Le dossier de Mme Martin, de la
# déclaration au règlement refusé, rejoué par chaque personne du realm,
# devant le sidecar ; puis ce qui reste ouvert sans lui.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
preparer_autorisation
S=$SIDECAR_SINISTRES/v1/sinistres
# geste LIBELLÉ PERSONNE MÉTHODE URL [CORPS] : le statut, et le motif d'un refus.
geste() {
  local libelle=$1
  shift
  en "$@"
  local motif
  motif=$(echo "$CORPS" | jq -r 'if .status then " « " + .detail + " »" else "" end' 2>/dev/null)
  ligne "$libelle" "$CODE$motif"
}
# ligne LIBELLÉ VALEUR : une ligne alignée (printf compte les octets, pas
# les lettres : compléter à la main).
ligne() { printf '  %s%*s : %s\n' "$1" $(( 50 - ${#1} )) '' "$2"; }

echo "== Mme Martin déclare un dégât des eaux, avec l'IBAN d'un compte clos"
en martin POST "$S" "{\"contrat\":\"H-1042\",\"nature\":\"degat-des-eaux\",\"survenu_le\":\"2026-04-02\",\"iban\":\"$COMPTE_CLOS\"}"
D=$(echo "$CORPS" | jq -r .numero)
ligne "Mme Martin déclare" "$CODE $D, $(echo "$CORPS" | jq -r .etat)"
geste "M. Durand déclare sur le contrat de Mme Martin" durand POST "$S" '{"contrat":"H-1042","nature":"vol","survenu_le":"2026-04-02","iban":"FR28 3000 4000 0312 3456 7890 15"}'
geste "M. Durand déclare sur un contrat qui n'existe pas" durand POST "$S" '{"contrat":"H-9999","nature":"vol","survenu_le":"2026-04-02","iban":"FR28 3000 4000 0312 3456 7890 15"}'
geste "M. Durand lit $D" durand GET "$S/$D"
geste "M. Durand lit S-999999, qui n'existe pas" durand GET "$S/S-999999"
geste "M. Durand liste les dossiers de H-1042" durand GET "$S?contrat=H-1042"
geste "Mme Martin liste les dossiers de H-1042" martin GET "$S?contrat=H-1042"

echo
echo "== L'expertise : qui chiffre les dommages ?"
geste "M. Roussel, expert, avant toute mission" roussel POST "$S/$D/expertise" '{"dommages_centimes":345000}'
geste "Mme Martin se missionne M. Roussel" martin POST "$S/$D/mission" '{"expert":"roussel"}'
geste "M. Lefebvre, gestionnaire, missionne M. Roussel" lefebvre POST "$S/$D/mission" '{"expert":"roussel"}'
ligne "  expert du dossier" "$(echo "$CORPS" | jq -r .expert)"
geste "Mme Martin expertise son dossier, 1 000 000 €" martin POST "$S/$D/expertise" '{"dommages_centimes":100000000}'
geste "M. Lefebvre expertise" lefebvre POST "$S/$D/expertise" '{"dommages_centimes":345000}'
geste "Mme Petit, une autre experte" petit POST "$S/$D/expertise" '{"dommages_centimes":345000}'
geste "M. Roussel lit le dossier" roussel GET "$S/$D"
geste "M. Roussel expertise, 3 450 €" roussel POST "$S/$D/expertise" '{"dommages_centimes":345000}'

echo
echo "== Indemnisation refuse le virement : le compte est clos"
etat_attendu "$S/$D" coordonnees_a_rectifier || exit 1
ligne "état du dossier" "$(echo "$CORPS" | jq -r .etat)"
geste "M. Lefebvre change l'IBAN de l'indemnité" lefebvre PUT "$S/$D/coordonnees" '{"iban":"FR28 3000 4000 0312 3456 7890 15"}'
geste "M. Roussel change l'IBAN de l'indemnité" roussel PUT "$S/$D/coordonnees" '{"iban":"FR28 3000 4000 0312 3456 7890 15"}'
geste "M. Durand change l'IBAN de l'indemnité" durand PUT "$S/$D/coordonnees" '{"iban":"FR28 3000 4000 0312 3456 7890 15"}'
echo "  (Mme Martin le changera au chapitre VII.3.3, après avoir confirmé son identité)"

echo
echo "== Le pilotage"
geste "Mme Martin lit le tableau de bord" martin GET "$SIDECAR_SINISTRES/v1/tableau"
geste "Mme Martin lit la couverture de H-1042" martin GET "$SIDECAR_SINISTRES/v1/couvertures/H-1042"
geste "M. Lefebvre lit le tableau de bord" lefebvre GET "$SIDECAR_SINISTRES/v1/tableau"

echo
echo "== Sans le sidecar, sur le port du service"
CORPS=$(curl -s -w '\n%{http_code}' "$SINISTRES/v1/sinistres/$D"); CODE=${CORPS##*$'\n'}
ligne "sans en-tête d'identité (anonyme), lire $D" "$CODE"
CORPS=$(curl -s -w '\n%{http_code}' -H 'X-Forwarded-Email: lefebvre@example.com' -H 'X-Forwarded-Groups: gestionnaire' \
  "$SINISTRES/v1/sinistres/$D"); CODE=${CORPS##*$'\n'}
ligne "avec des en-têtes forgés (gestionnaire)" "$CODE"
