#!/usr/bin/env bash
# VIII.9.3 : refuser plutôt que tomber. Les limites à l'entrée, dans
# Traefik : par session, puis un plafond d'appels en cours pour tous. Et le
# budget de perturbation, pendant une opération planifiée.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../charge.sh"
SURCHARGE=${SURCHARGE:-2400}
installer >/dev/null || exit 1
sinistres_avec_chaine 1.2.0 || exit 1
# La capacité ne bouge pas pendant la démonstration : 2 pods d'API et 2
# pods de BFF, sans autoscaler.
sans_autoscaler || exit 1
ouvrir || exit 1
trap '"${KA[@]}" delete pod tempete --ignore-not-found --wait=false >/dev/null; fermer' EXIT
sans_code() { grep -v 'level=' | sed 's/^/  /'; }

echo "== Un client qui insiste : une seule session, 100 déclarations par seconde"
preparer_tempete 1 || exit 1
limites_actives limite-par-session,plafond-en-cours
tempete 100 20s | sans_code

echo
echo "== La tempête : 200 assurés, $SURCHARGE déclarations par seconde, sans plafond"
preparer_tempete 200 || exit 1
limites_actives limite-par-session
tempete "$SURCHARGE" 30s | sans_code

echo
echo "== La même, avec le plafond d'appels en cours"
limites_actives limite-par-session,plafond-en-cours
ligne "plafond" "$("${KA[@]}" get middleware plafond-en-cours -o jsonpath='{.spec.inFlightReq.amount}') appels en cours"
tempete "$SURCHARGE" 30s | sans_code

echo
echo "== Vider le nœud : l'éviction des pods de l'API Sinistres, un à un"
mapfile -t PODS < <("${KA[@]}" get pods -l app.kubernetes.io/name=sinistres-api -o name | sed 's|pod/||')
ligne "budget" "au plus $("${KA[@]}" get pdb sinistres-api -o jsonpath='{.spec.maxUnavailable}') pod absent à la fois"
ligne "premier pod" "$(evincer "${PODS[0]}")"
ligne "second pod, aussitôt" "$(evincer "${PODS[1]}")"
"${KA[@]}" rollout status deploy/sinistres-api --timeout=300s >/dev/null
ligne "second pod, remplaçant prêt" "$(evincer "${PODS[1]}")"
"${KA[@]}" rollout status deploy/sinistres-api --timeout=300s >/dev/null
calme sinistres-api
ligne "pods prêts" "$("${KA[@]}" get deploy sinistres-api -o jsonpath='{.status.readyReplicas}')"
