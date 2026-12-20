#!/usr/bin/env bash
# Chapitre VI.1.2 : l'écran « mon contrat » de l'espace assuré, composé par le
# BFF à partir de Contrats et de Sinistres ; ce qu'il coûte, et ce qu'il
# devient quand l'un des deux tombe (système des chapitres V.4 à V.6,
# exemples/espace-assure).
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman. Les durées varient d'un
# passage à l'autre.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
demarrer || exit 1
demarrer_indemnisation
demarrer_bff espace-assure 127.0.0.1:18145

# Le contrat de Mme Martin, et trois sinistres déclarés depuis son espace :
# le premier est expertisé puis réglé, le deuxième (un vol) n'est pas
# couvert, le troisième attend l'expert.
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
IBAN='"iban":"FR76 3000 6000 0112 3456 7890 189"'
appel POST "$ESPACE/api/espace/H-1042/sinistres" "{\"nature\":\"degat-des-eaux\",\"survenu_le\":\"2026-03-14\",$IBAN}"
appel POST "$ESPACE/api/espace/H-1042/sinistres" "{\"nature\":\"vol\",\"survenu_le\":\"2026-04-02\",$IBAN}"
appel POST "$ESPACE/api/espace/H-1042/sinistres" "{\"nature\":\"degat-des-eaux\",\"survenu_le\":\"2026-06-11\",$IBAN}"
appel POST "$SINISTRES/v1/sinistres/S-000001/expertise" '{"dommages_centimes":200000}' # le geste de l'expert
for _ in $(seq 100); do appel GET "$SINISTRES/v1/sinistres/S-000001"; [ "$(echo "$CORPS" | jq -r .etat)" = regle ] && break; sleep 0.2; done

echo "== GET /api/espace/H-1042 : une requête du navigateur, deux appels du BFF"
appel GET "$ESPACE/api/espace/H-1042"
echo "$CODE"
echo "$CORPS" | jq -c '.contrat | {numero, titulaire, statut, garanties: [.garanties[].nature]}'
echo "$CORPS" | jq -c '.sinistres[] | {numero, nature, etat, motif, indemnite_centimes} | with_entries(select(.value != null))'
echo "$CORPS" | jq -c '{partial}'

echo
echo "== Sans BFF, le navigateur ferait lui-même les deux appels"
taille() { curl -s "$1" | wc -c; }
printf '  %-42s %6s octets\n' "GET Contrats /v1/contrats/H-1042" "$(taille "$CONTRATS/v1/contrats/H-1042")"
printf '  %-42s %6s octets\n' "GET Sinistres /v1/sinistres?contrat=H-1042" "$(taille "$SINISTRES/v1/sinistres?contrat=H-1042")"
printf '  %-42s %6s octets\n' "GET BFF /api/espace/H-1042" "$(taille "$ESPACE/api/espace/H-1042")"

# mediane N COMMANDE… : la médiane, en millisecondes, de N exécutions.
mediane() {
  local n=$1; shift
  for _ in $(seq "$n"); do "$@"; done | LC_ALL=C sort -g | LC_ALL=C awk '{ v[NR] = $1 } END { printf "%.2f ms\n", v[int((NR + 1) / 2)] }'
}
duree() { curl -s -o /dev/null -w '%{time_total}\n' "$1" | LC_ALL=C awk '{ print $1 * 1000 }'; }
l_un_puis_l_autre() {
  LC_ALL=C awk -v a="$(duree "$CONTRATS/v1/contrats/H-1042")" -v b="$(duree "$SINISTRES/v1/sinistres?contrat=H-1042")" 'BEGIN { print a + b }'
}
echo
echo "== Durée de l'écran, médiane de 200 chargements (même machine, cache chaud)"
for _ in $(seq 20); do duree "$ESPACE/api/espace/H-1042" >/dev/null; l_un_puis_l_autre >/dev/null; done
echo "  Contrats seul                    $(mediane 200 duree "$CONTRATS/v1/contrats/H-1042")"
echo "  Sinistres seul                   $(mediane 200 duree "$SINISTRES/v1/sinistres?contrat=H-1042")"
echo "  les deux, l'un après l'autre     $(mediane 200 l_un_puis_l_autre)"
echo "  le BFF, les deux en parallèle    $(mediane 200 duree "$ESPACE/api/espace/H-1042")"

echo
echo "== Sinistres arrêté : l'écran reste utile"
arreter_service sinistres-api
appel GET "$ESPACE/api/espace/H-1042"
echo "$CODE"
echo "$CORPS" | jq -c '{contrat: .contrat.numero, sinistres, partial, warnings}'

echo
echo "== Contrats arrêté aussi : sans contrat, pas d'écran"
arreter_service contrats-api
appel GET "$ESPACE/api/espace/H-1042"
echo "$CODE"
echo "$CORPS" | jq -c .
echo "  ce que dit le journal du BFF :"
jq -r 'select(.msg == "composition failed" or .msg == "partial espace") | "  \(.level) \(.msg) : \(.err)"' "$BIN/espace-assure.log" | sed -E 's/127\.0\.0\.1:[0-9]+/127.0.0.1:…/g'
