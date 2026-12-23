#!/usr/bin/env bash
# VIII.7.2 : versionner les événements. Le mauvais ordre : Contrats passe en
# 1.1.0 (événements v2) avant Sinistres. L'événement est refusé, rangé dans
# la DLQ ; Sinistres passe en 1.1.0, la DLQ est rejouée.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../evolution.sh"
installer >/dev/null || exit 1
depart || exit 1
ouvrir || exit 1
trap 'fermer' EXIT
T=$(jeton lefebvre)
versions() { ligne "versions" "Contrats $(version_de contrats-api), Sinistres $(version_de sinistres-api)"; }

echo "== Contrats d'abord"
contexte contrats "$NOUVELLE" || exit 1
versions
N=$(numero)
appel "$T" POST "$API/v1/contrats" "$(souscription "$N" "$INCENDIE,$CATNAT,$ELECTRIQUES")"
ligne "souscrire $N" "$CODE, vétusté de 30 % sur les dommages électriques"
ligne "événement publié" "$(types_de contrats "$N")"
ligne "Sinistres connaît le contrat" "$(couverture "$N")"
# La DLQ est un topic comme un autre : le message y arrive après quelques
# instants.
for _ in $(seq 120); do [ -n "$(dlq dlq.couvertures "$N")" ] && break; sleep 1; done
dlq dlq.couvertures "$N" | while IFS='|' read -r t r; do
  ligne "dans dlq.couvertures" "$t"
  ligne "raison" "$r"
done

echo
echo "== Puis Sinistres"
contexte sinistres "$NOUVELLE" || exit 1
versions
ligne "Sinistres connaît le contrat" "$(couverture "$N")"
ligne "messages rejoués depuis la DLQ" "$(rejouer dlq.couvertures contrats "$N")"
ligne "Sinistres connaît le contrat" "$(couverture "$N")"
ligne "vétusté, gardée par Sinistres" "$(vetuste_sinistres "$N" dommages-electriques) %"
ligne "le même événement, dans le journal" "$(types_de contrats "$N" | paste -sd ' ')"
ligne "courriers envoyés par Contrats" "$("${KA[@]}" exec postgres-0 -- psql -U postgres -At -d contrats -c "SELECT count(*) FROM courriers WHERE numero = '$N'")"
