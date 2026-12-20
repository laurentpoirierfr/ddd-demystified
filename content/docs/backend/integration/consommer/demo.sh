#!/usr/bin/env bash
# Chapitre V.4.2 : ce que Sinistres garde des contrats, ce qu'il sait faire sans Contrats, et la vue reconstruite en relisant le journal.
#   ./demo.sh > resultats.txt
# Nécessite Go, Docker ou Podman, curl et jq. Ports 55441, 54241, 18141 à 18143.
# Les temps de réponse varient d'un passage à l'autre.
. "$(dirname "$0")/../systeme.sh"
demarrer

attendre_version() {
  for _ in $(seq 600); do
    appel GET "$SINISTRES/v1/couvertures/H-1042"
    [ "$CODE" = 200 ] && [ "$(jq .version <<<"$CORPS")" = "$1" ] && return 0
    sleep 0.05
  done
  journaux; return 1
}

echo "== 1. Ce que Contrats publie (l'événement souscrit, relu dans le journal)"
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION"
attendre_version 1 || exit 1
rpk topic consume contrats -n 1 -f '%v\n' | jq -c 'del(.le)'
echo
echo "== 2. Ce que Sinistres en garde (sa table couvertures)"
sql sinistres "SELECT document FROM couvertures WHERE contrat = 'H-1042'" | jq -c 'del(.changements)'
echo

echo "== 3. Contrats s'arrête ; Sinistres répond seul"
arreter_service contrats-api
appel GET "$CONTRATS/v1/contrats/H-1042"; echo "GET Contrats /v1/contrats/H-1042 → ${CODE/000/connexion refusée}"
for q in "degat-des-eaux&date=2026-03-10" "vol&date=2026-03-10" "incendie&date=2025-12-24"; do
  appel GET "$SINISTRES/v1/couvertures/H-1042/verification?nature=$q"
  printf '%-30s → %s %s\n' "${q/&date=/, le }" "$CODE" "$(jq -c '{couvert, motif, plafond: .garantie.plafond_centimes} | with_entries(select(.value != null))' <<<"$CORPS")"
done
total=0
for _ in $(seq 100); do
  t=$(curl -s -o /dev/null -w '%{time_total}' "$SINISTRES/v1/couvertures/H-1042/verification?nature=degat-des-eaux&date=2026-03-10")
  total=$(awk -v a="$total" -v b="$t" 'BEGIN{print a+b}')
done
echo "temps de réponse moyen sur 100 vérifications : $(awk -v t="$total" 'BEGIN{printf "%.1f", t*1000/100}') ms"
echo

echo "== 4. Le worker de Sinistres s'arrête ; Contrats revient et change un plafond"
arreter_service sinistres-worker
lancer contrats-api contrats-api 127.0.0.1:18141 contrats
pret "$CONTRATS" || exit 1
appel PUT "$CONTRATS/v1/contrats/H-1042/garanties/degat-des-eaux/plafond" '{"plafond_centimes":500000}'
echo "PUT plafond dégât des eaux 5 000 € (Contrats) → $CODE"
sleep 2
appel GET "$SINISTRES/v1/couvertures/H-1042"
echo "Sinistres, 2 s plus tard : version $(jq .version <<<"$CORPS"), plafond $(jq '.garanties[] | select(.nature == "degat-des-eaux") | .plafond_centimes' <<<"$CORPS")"
lancer sinistres-worker sinistres-worker 127.0.0.1:18143 sinistres
t0=$(ms); attendre_version 2 || exit 1
echo "le worker redémarre (son groupe a gardé ses offsets) : à jour après $(( $(ms) - t0 )) ms, plafond $(jq '.garanties[] | select(.nature == "degat-des-eaux") | .plafond_centimes' <<<"$CORPS")"
echo

echo "== 5. Reconstruire la vue : vider la table, relire le journal depuis le début"
avant=$(sql sinistres "SELECT md5(document::text) || ' v' || version FROM couvertures WHERE contrat = 'H-1042'")
arreter_service sinistres-worker
sql sinistres "TRUNCATE couvertures, processed_messages" >/dev/null
echo "couvertures après TRUNCATE : $(sql sinistres 'SELECT count(*) FROM couvertures')"
rpk group seek couvertures --to start
lancer sinistres-worker sinistres-worker 127.0.0.1:18143 sinistres
t0=$(ms); attendre_version 2 || exit 1
apres=$(sql sinistres "SELECT md5(document::text) || ' v' || version FROM couvertures WHERE contrat = 'H-1042'")
echo "reconstruite en $(( $(ms) - t0 )) ms ; identique à l'avant : $([ "$avant" = "$apres" ] && echo oui || echo non)"
