#!/usr/bin/env bash
# VIII.7.3 : migrer sans interruption. Contrats passe de 1.0.0 à 1.1.0 sous
# charge (quatre boucles d'appels par Traefik), sa migration comprise ; puis
# ce qui interrompt : l'arrêt d'un pod sans pause, le retour arrière après
# la migration, une migration qui renomme, un pod de l'ancienne version qui
# réécrit une garantie.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../evolution.sh"
installer >/dev/null || exit 1
depart || exit 1
# Les consommateurs d'abord (VIII.7.2).
contexte sinistres "$NOUVELLE" || exit 1
ouvrir || exit 1
trap '"${KA[@]}" delete pod contrats-api-ancienne --ignore-not-found --wait=false >/dev/null; fermer' EXIT
T=$(jeton lefebvre)
N=$(numero)
appel "$T" POST "$API/v1/contrats" "$(souscription "$N" "$INCENDIE,$CATNAT")"
CIBLE="$API/v1/contrats/$N"
pause() { "${KA[@]}" get deploy contrats-api -o jsonpath='{.spec.template.spec.containers[0].lifecycle.preStop.sleep.seconds}'; }

echo "== Déployer la 1.1.0 sous charge"
ligne "avant" "Contrats $(version_de contrats-api), schéma $(schema_contrats)"
S=$SECONDS
sous_charge "$CIBLE" passer contrats-api "$NOUVELLE" | tableau
ligne "après" "Contrats $(version_de contrats-api), schéma $(schema_contrats), en $((SECONDS - S)) s"

echo
echo "== L'arrêt d'un pod, avec une pause puis sans"
# Chaque mesure ne compte que des pods dans le même état : un pod arrêté
# sans pause laisse dans Traefik des connexions mortes, qui font attendre
# les appels suivants. Remettre la pause arrête des pods sans pause : ce
# changement est mesuré aussi.
echo "  avec une pause de $(pause) s : redémarrer les pods"
sous_charge "$CIBLE" redemarrer contrats-api | tableau
"${KA[@]}" patch deploy contrats-api --type=json \
  -p='[{"op":"remove","path":"/spec/template/spec/containers/0/lifecycle"}]' >/dev/null
"${KA[@]}" rollout status deploy/contrats-api --timeout=240s >/dev/null && calme contrats-api
echo "  sans pause : redémarrer les pods"
sous_charge "$CIBLE" redemarrer contrats-api | tableau
remettre() {
  "${KA[@]}" patch deploy contrats-api --type=json \
    -p='[{"op":"add","path":"/spec/template/spec/containers/0/lifecycle","value":{"preStop":{"sleep":{"seconds":5}}}}]' >/dev/null
  "${KA[@]}" rollout status deploy/contrats-api --timeout=240s >/dev/null && calme contrats-api
}
echo "  remettre la pause : les pods sans pause s'arrêtent"
sous_charge "$CIBLE" remettre | tableau

echo
echo "== Revenir à la 1.0.0"
retour() { ATTENTE=60 passer contrats-api "$ANCIENNE"; }
sous_charge "$CIBLE" retour | tableau
P=$("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api -o json |
  jq -r '.items[] | select(.spec.containers[] | select(.name == "api") | .image | endswith(":'"$ANCIENNE"'")) | .metadata.name' | head -1)
ligne "pod de la 1.0.0" "$("${KA[@]}" get pod "$P" -o jsonpath='{.status.initContainerStatuses[0].state.waiting.reason}{.status.initContainerStatuses[0].state.terminated.reason}')"
"${KA[@]}" logs "$P" -c migrer 2>/dev/null | grep -o 'migrations: .*' | sed 's/^/    /'
ligne "pods de la 1.1.0, prêts" "$("${KA[@]}" get deploy contrats-api -o json | jq -r '.status.readyReplicas')"
"${KA[@]}" rollout undo deploy/contrats-api >/dev/null
"${KA[@]}" rollout status deploy/contrats-api --timeout=240s >/dev/null && calme contrats-api
ligne "après rollout undo" "Contrats $(version_de contrats-api), schéma $(schema_contrats)"

echo
echo "== Une migration qui renomme une colonne, sous charge"
sous_charge "$CIBLE" renommer_le_temps_de 5 | tableau
for p in $("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api -o name); do
  "${KA[@]}" logs "$p" -c api --since=1m | jq -rR 'fromjson? | select(.level == "ERROR" and .err) | .err' 
done | sort | uniq -c | sort -rn | head -1 | sed -E 's/^ *[0-9]+ /    /'

echo
echo "== Un pod de la 1.0.0, au milieu du déploiement"
ancien_pod || exit 1
NOUV=$("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api,'!evolution' -o name | head -1 | cut -d/ -f2)
M=$(numero)
appel_pod "$NOUV" POST /v1/contrats "$(souscription "$M" "$INCENDIE,$CATNAT,$ELECTRIQUES")"
ligne "souscrire $M, en 1.1.0" "$CODE, vétusté $(jq -r '.garanties[] | select(.nature == "dommages-electriques") | .vetuste_pourcent' <<<"$CORPS") %"
ligne "Sinistres connaît le contrat" "$(couverture "$M")"
appel_pod contrats-api-ancienne PUT "/v1/contrats/$M/garanties/incendie/plafond" '{"plafond_centimes":15000000}'
ligne "plafond incendie, en 1.0.0" "$CODE"
ligne "vétusté, dans Contrats" "$(vetuste_contrats "$M" dommages-electriques) %"
ligne "vétusté, dans Sinistres" "$(vetuste_sinistres "$M" dommages-electriques) %"
appel_pod contrats-api-ancienne POST /v1/contrats "$(souscription "$(numero)" "$INCENDIE,$CATNAT,$ELECTRIQUES")"
ligne "souscrire avec vétusté, en 1.0.0" "$CODE"
refus | sed 's/^/    /'
