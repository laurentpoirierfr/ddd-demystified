#!/usr/bin/env bash
# Chapitre V.4.1 : Contrats publie dans le journal, Sinistres suit ; Redpanda arrêté, l'outbox garde les événements.
#   ./demo.sh > resultats.txt
# Nécessite Go, Docker ou Podman, curl et jq. Ports 55441, 54241, 18141 à 18143.
# Les délais en millisecondes varient d'un passage à l'autre.
. "$(dirname "$0")/../systeme.sh"
demarrer

# attendre_version V : attend que Sinistres ait la couverture H-1042 en version V, et rend le délai.
attendre_version() {
  local t0; t0=$(ms)
  for _ in $(seq 600); do
    appel GET "$SINISTRES/v1/couvertures/H-1042"
    [ "$CODE" = 200 ] && [ "$(jq .version <<<"$CORPS")" = "$1" ] && { echo $(( $(ms) - t0 )); return; }
    sleep 0.05
  done
  echo "jamais"
}

echo "== 1. Souscrire chez Contrats, lire chez Sinistres"
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION"; echo "POST /v1/contrats (Contrats)          → $CODE"
d=$(attendre_version 1)
appel GET "$SINISTRES/v1/couvertures/H-1042"
echo "GET /v1/couvertures/H-1042 (Sinistres) → $CODE, $d ms après"
jq -c '{contrat, effet, garanties: [.garanties[] | {nature, plafond_centimes}]}' <<<"$CORPS"
for n in 1 2 3 4 5; do
  d0=$(ms); appel POST "$CONTRATS/v1/contrats" "${SOUSCRIPTION/H-1042/H-200$n}"
  for _ in $(seq 600); do appel GET "$SINISTRES/v1/couvertures/H-200$n"; [ "$CODE" = 200 ] && break; sleep 0.02; done
  echo "souscription H-200$n, système chaud → Sinistres après $(( $(ms) - d0 )) ms"
done
echo

echo "== 2. Redpanda s'arrête ; Contrats continue d'accepter les commandes"
docker stop -t 1 "$RP" >/dev/null
sleep 1
appel GET "$CONTRATS/health/ready"; echo "sonde de Contrats                     → $CODE"
appel PUT "$CONTRATS/v1/contrats/H-1042/garanties/degat-des-eaux/plafond" '{"plafond_centimes":500000}'
echo "PUT plafond dégât des eaux 5 000 €    → $CODE"
appel POST "$CONTRATS/v1/contrats/H-1042/garanties" '{"nature":"vol","franchise":{"fixe_centimes":15000},"plafond_centimes":800000}'
echo "POST garantie vol                     → $CODE"
appel POST "$CONTRATS/v1/contrats/H-1042/changement-de-bien" '{"adresse":"8 quai des Chartrons, Bordeaux","valeur_centimes":32000000}'
echo "POST changement de bien               → $CODE"
echo "événements en attente dans l'outbox   : $(sql contrats 'SELECT count(*) FROM watermill_outbox')"
appel GET "$SINISTRES/v1/couvertures/H-1042/verification?nature=vol&date=2026-06-01"
echo "Sinistres, « le vol est-il couvert ? » → $(jq -c '{couvert, motif}' <<<"$CORPS")"
echo

echo "== 3. Un événement tel qu'il attend dans l'outbox"
sql contrats "SELECT payload FROM watermill_outbox ORDER BY \"offset\" LIMIT 1" \
  | jq '{destination_topic, metadata, data: (.payload | @base64d | fromjson)}'
echo

echo "== 4. Redpanda revient ; le relais vide l'outbox, Sinistres rattrape"
docker start "$RP" >/dev/null
d=$(attendre_version 4)
echo "Sinistres à jour (version 4) après    : $d ms"
echo "événements en attente dans l'outbox   : $(sql contrats 'SELECT count(*) FROM watermill_outbox')"
appel GET "$SINISTRES/v1/couvertures/H-1042"
jq -r '.changements[] | "  " + .quoi' <<<"$CORPS"
appel GET "$SINISTRES/v1/couvertures/H-1042/verification?nature=vol&date=2026-06-01"
echo "Sinistres, « le vol est-il couvert ? » → $(jq -c '{couvert, plafond: .garantie.plafond_centimes}' <<<"$CORPS")"
echo
echo "== 5. Le journal, vu de Redpanda"
rpk topic describe contrats -p | awk 'NR==1 || $1 ~ /^[0-9]+$/ {print $1, $NF}' | column -t
rpk topic describe contrats -c | grep -E "^(cleanup.policy|retention.ms) " | awk '{print $1, $2}'
