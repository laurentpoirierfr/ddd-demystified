#!/usr/bin/env bash
# Chapitre VII.2.3 : un sidecar oauth2-proxy devant chaque service. Les
# gestes de VII.1.2 depuis le réseau, rejoués devant le sidecar de
# Sinistres ; ce que le service reçoit de l'appelant ; ce que le sidecar ne
# fait pas ; et ce qu'il coûte.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
ICI=$(cd "$(dirname "$0")" && pwd)
demarrer || exit 1
demarrer_securise
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
MARTIN=$(jeton martin)
# code JETON MÉTHODE URL [CORPS] : le seul statut HTTP de l'appel.
code() {
  local auth=()
  [ -n "$1" ] && auth=(-H "Authorization: Bearer $1")
  curl -s -o /dev/null -w '%{http_code}' "${auth[@]}" -X "$2" -H 'Content-Type: application/json' ${4:+-d "$4"} "$3"
}
DOSSIERS="$SIDECAR_SINISTRES/v1/sinistres?contrat=H-1042"

echo "== Devant Sinistres, le sidecar vérifie le jeton"
echo "  sans jeton                                 : $(code '' GET "$DOSSIERS")"
# Un caractère changé au milieu de la signature (le dernier caractère
# base64url ne porte que des bits de remplissage, ignorés au décodage).
SIG=$(echo "$MARTIN" | cut -d. -f3)
M=$(( ${#SIG} / 2 ))
C=${SIG:$M:1}; [ "$C" = A ] && C=B || C=A
ALTERE="$(echo "$MARTIN" | cut -d. -f1-2).${SIG:0:$M}$C${SIG:$((M + 1))}"
echo "  le jeton de Mme Martin, signature altérée  : $(code "$ALTERE" GET "$DOSSIERS")"
SANS_SIGNATURE="$(printf '{"alg":"none","typ":"JWT"}' | base64 | tr -d '=\n' | tr '/+' '_-').$(echo "$MARTIN" | cut -d. -f2)."
echo "  le même contenu, sans signature (alg none) : $(code "$SANS_SIGNATURE" GET "$DOSSIERS")"
INTRANET=$(jeton martin intranet)
echo "  un jeton de l'intranet, sans audience      : $(code "$INTRANET" GET "$DOSSIERS") (aud : $(revendications "$INTRANET" | jq -c '.aud'))"
echo "  le jeton de Mme Martin                     : $(code "$MARTIN" GET "$DOSSIERS")"

echo
echo "== Ce que le service reçoit de l'appelant (un service écho derrière un sidecar)"
python3 "$ICI/echo.py" 18199 &
PIDS[echo]=$!
sidecar echo 18153 http://127.0.0.1:18199 sinistres || exit 1
curl -s -H "Authorization: Bearer $MARTIN" http://127.0.0.1:18153/ |
  jq -r 'to_entries[] | select(.key | test("^X-Forwarded-(User|Email|Preferred-Username)$|^Authorization$"))
    | "  \(.key): \(if .key == "Authorization" then (.value[0:13] + "…") elif .key == "X-Forwarded-User" then "(un identifiant opaque)" else .value end)"' | sort
echo "  X-Forwarded-User = sub de Martin : $( [ "$(curl -s -H "Authorization: Bearer $MARTIN" http://127.0.0.1:18153/ | jq -r '."X-Forwarded-User"')" = "$(revendications "$MARTIN" | jq -r .sub)" ] && echo oui || echo non)"
FAUX=$(curl -s -H "Authorization: Bearer $MARTIN" -H "X-Forwarded-User: lefebvre" -H "X-Forwarded-Email: lefebvre@example.com" \
  -H "X-Forwarded-Groups: gestionnaire" http://127.0.0.1:18153/)
echo "  en-têtes falsifiés par l'appelant (lefebvre, gestionnaire) : reçu $(echo "$FAUX" | jq -r '."X-Forwarded-Email"'), groupes $(echo "$FAUX" | jq -r '."X-Forwarded-Groups" // "aucun"')"

echo
echo "== Ce que le sidecar ne fait pas"
appel_avec() { CORPS=$(curl -s -w '\n%{http_code}' -H "Authorization: Bearer $1" -X "$2" -H 'Content-Type: application/json' ${4:+-d "$4"} "$3"); CODE=${CORPS##*$'\n'}; CORPS=${CORPS%$'\n'*}; }
appel_avec "$MARTIN" POST "$SIDECAR_SINISTRES/v1/sinistres" \
  '{"contrat":"H-1042","nature":"degat-des-eaux","survenu_le":"2026-04-02","iban":"FR28 3000 4000 0312 3456 7890 15"}'
DOSSIER=$(echo "$CORPS" | jq -r .numero)
echo "  Mme Martin déclare $DOSSIER                          : $CODE"
echo "  Mme Martin expertise elle-même $DOSSIER, 1 000 000 € : $(code "$MARTIN" POST "$SIDECAR_SINISTRES/v1/sinistres/$DOSSIER/expertise" '{"dommages_centimes":100000000}')"
echo "  M. Durand lit le dossier $DOSSIER de Mme Martin     : $(code "$(jeton durand)" GET "$SIDECAR_SINISTRES/v1/sinistres/$DOSSIER")"
echo "  sans jeton, sur le port du service, sans le sidecar : $(code '' GET "$SINISTRES/v1/sinistres?contrat=H-1042")"

echo
echo "== Ce qu'il coûte : 200 lectures d'un dossier, une à la fois"
# mediane URL [JETON] : la durée médiane, en millisecondes.
mediane() {
  local auth=()
  [ -n "${2:-}" ] && auth=(-H "Authorization: Bearer $2")
  for _ in $(seq 200); do curl -s -o /dev/null -w '%{time_total}\n' "${auth[@]}" "$1"; done |
    sort -g | LC_ALL=C awk '{ t[NR] = $1 } END { printf "%.1f ms", t[int((NR + 1) / 2)] * 1000 }' | tr . ,
}
echo "  directement      : médiane $(mediane "$SINISTRES/v1/sinistres/$DOSSIER")"
echo "  par le sidecar   : médiane $(mediane "$SIDECAR_SINISTRES/v1/sinistres/$DOSSIER" "$MARTIN")"
