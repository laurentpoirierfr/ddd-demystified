#!/usr/bin/env bash
# VIII.3.1 : des données qui durent. Les volumes des dépendances, un contrat
# souscrit, puis tous les pods des dépendances arrêtés et recréés.
set -uo pipefail
source "$(dirname "$0")/../../cluster.sh"
installer >/dev/null && remettre_a_zero || exit 1
ouvrir || exit 1
trap fermer EXIT
SOUSCRIPTION='{"numero":"H-1042","assure":{"nom":"Claire Martin","courriel":"martin@example.com"},
  "bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01",
  "garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":14000000},
    {"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":14000000}]}'
# couverture NUMÉRO : Sinistres connaît-il le contrat (arrivé par Redpanda) ?
couverture() {
  for _ in $(seq 100); do
    en=$("${KA[@]}" exec postgres-0 -- psql -U postgres -At -d sinistres -c "SELECT count(*) FROM couvertures WHERE contrat = '$1'" 2>/dev/null)
    [ "$en" = 1 ] && { echo "oui"; return; }
    sleep 0.2
  done
  echo "non"
}
etat() {
  appel "$(jeton lefebvre)" GET "$API/v1/contrats"
  ligne "contrats (Contrats, PostgreSQL)" "$(jq -r '[.contrats[].numero] | join(", ")' <<<"$CORPS")"
  ligne "couverture de H-1042 (Sinistres)" "$(couverture H-1042)"
  ligne "événements dans Redpanda" "$("${KA[@]}" exec redpanda-0 -- rpk topic describe contrats -p 2>/dev/null | awk 'NR > 1 {n += $NF} END {print n}')"
  ligne "clés du coffre" "$("${KA[@]}" exec coffre-0 -- psql -U postgres -At -d coffre -c 'SELECT count(*) FROM cles')"
  ligne "jeton de Mme Martin (Keycloak)" "$([ -n "$(jeton martin)" ] && [ "$(jeton martin)" != null ] && echo délivré || echo refusé)"
}

echo "== Les volumes des dépendances"
"${KA[@]}" get pvc -o json | jq -r '.items[] | "  \(.metadata.name)\t\(.spec.resources.requests.storage)\t\(.status.phase)"' |
  awk -F'\t' '{printf "  %-24s %-5s %s\n", $1, $2, $3}' | sed 's/^    /  /'

echo
echo "== M. Lefebvre souscrit H-1042"
appel "$(jeton lefebvre)" POST "$API/v1/contrats" "$SOUSCRIPTION"
echo "  souscription : $CODE"
etat

echo
echo "== Tous les pods des dépendances arrêtés"
"${KA[@]}" delete pod postgres-0 coffre-0 redpanda-0 nats-0 --wait=true >/dev/null 2>&1
"${KA[@]}" delete pod -l 'app.kubernetes.io/name in (keycloak,valkey)' --wait=true >/dev/null
for d in statefulset/postgres statefulset/coffre statefulset/redpanda statefulset/nats deployment/keycloak deployment/valkey; do
  "${KA[@]}" rollout status "$d" --timeout=300s >/dev/null
done
for d in contrats-api sinistres-api; do pret_en "$d"; done
for _ in $(seq 300); do [ "$(curl -s -o /dev/null -w '%{http_code}' "$ISSUER/.well-known/openid-configuration")" = 200 ] && break; sleep 1; done
ligne "recréés" "$("${KA[@]}" get pods --no-headers | grep -cE '^(postgres|coffre|redpanda|nats|keycloak|valkey)')"
etat
