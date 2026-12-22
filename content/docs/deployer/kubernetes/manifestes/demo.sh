#!/usr/bin/env bash
# VIII.2.1 : le système dans le cluster. Ce qui tourne, le sidecar dans le
# pod, un pod qui disparaît, une base qui s'arrête, et l'utilisateur que le
# kubelet ne sait pas vérifier.
set -uo pipefail
source "$(dirname "$0")/../../cluster.sh"
installer >/dev/null || exit 1

echo "== Les déploiements du système (espace de noms assurance)"
"${KA[@]}" get deployments -o custom-columns='NOM:.metadata.name,PRÊTS:.status.readyReplicas,VOULUS:.spec.replicas' --no-headers |
  awk '{printf "  %-18s %s/%s\n", $1, $2, $3}'

echo
echo "== Un pod de l'API Contrats"
pod=$("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api -o jsonpath='{.items[0].metadata.name}')
"${KA[@]}" get pod "$pod" -o json | jq -r '
  (.spec.initContainers[] | "  \(.name) : conteneur d'\''initialisation, restartPolicy \(.restartPolicy), port \(.ports[0].containerPort)"),
  (.spec.containers[] | "  \(.name) : conteneur principal, port \(.ports[0].containerPort)"),
  "  utilisateur \(.spec.securityContext.runAsUser), racine en lecture seule : \(.spec.containers[0].securityContext.readOnlyRootFilesystem)"'
echo "  le service contrats-api mène au port nommé $("${KA[@]}" get svc contrats-api -o jsonpath='{.spec.ports[0].targetPort}') : celui du sidecar"

echo
echo "== Un pod disparaît"
"${KA[@]}" delete pod "$pod" --wait=false >/dev/null
debut=$(date +%s.%N)
"${KA[@]}" wait --for=delete "pod/$pod" --timeout=60s >/dev/null
for _ in $(seq 600); do
  [ "$("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api -o json |
    jq '[.items[] | select(.status.conditions[]? | .type == "Ready" and .status == "True")] | length')" = 2 ] && break
  sleep 0.1
done
LC_NUMERIC=C printf '  %s supprimé ; remplacé, prêt en %.0f s\n' "$pod" "$(echo "$(date +%s.%N) - $debut" | bc)"
echo "  pods de l'API : $("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api --no-headers | awk '{print $2}' | sort | uniq -c | awk '{printf "%s × %s ", $1, $2}')"

echo
echo "== PostgreSQL s'arrête"
# Un Deployment ici ; un StatefulSet depuis le chapitre VIII.3.
pg=$("${KA[@]}" get deployments,statefulsets -o name | grep '/postgres$')
"${KA[@]}" scale "$pg" --replicas=0 >/dev/null
"${KA[@]}" wait --for=delete pod -l app.kubernetes.io/name=postgres --timeout=60s >/dev/null
for _ in $(seq 60); do
  [ "$("${KA[@]}" get endpointslices -l kubernetes.io/service-name=contrats-api -o json |
    jq '[.items[].endpoints[]? | select(.conditions.ready)] | length')" = 0 ] && break
  sleep 1
done
echo "  contrats-api, pods : $("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api --no-headers | awk '{print $2 " " $3}' | sort | uniq -c | awk '{printf "%s × %s %s ", $1, $2, $3}')"
echo "  adresses prêtes derrière le service : $("${KA[@]}" get endpointslices -l kubernetes.io/service-name=contrats-api -o json | jq '[.items[].endpoints[]? | select(.conditions.ready)] | length')"
echo "  redémarrages de l'API : $("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api -o json | jq '[.items[].status.containerStatuses[] | select(.name == "api") | .restartCount] | add')"
"${KA[@]}" scale "$pg" --replicas=1 >/dev/null
"${KA[@]}" rollout status "$pg" --timeout=300s >/dev/null
for _ in $(seq 120); do
  [ "$("${KA[@]}" get endpointslices -l kubernetes.io/service-name=contrats-api -o json |
    jq '[.items[].endpoints[]? | select(.conditions.ready)] | length')" = 2 ] && break
  sleep 1
done
echo "  PostgreSQL revenu : $("${KA[@]}" get endpointslices -l kubernetes.io/service-name=contrats-api -o json | jq '[.items[].endpoints[]? | select(.conditions.ready)] | length') adresses prêtes, sans redémarrage"

echo
echo "== Un utilisateur par son nom"
"${KA[@]}" apply -f - >/dev/null <<YAML
apiVersion: v1
kind: Pod
metadata:
  name: essai-utilisateur
spec:
  securityContext:
    runAsNonRoot: true
  containers:
    - name: menu
      image: localhost/ddd/menu:1.0.0
YAML
for _ in $(seq 60); do
  raison=$("${KA[@]}" get pod essai-utilisateur -o jsonpath='{.status.containerStatuses[0].state.waiting.reason}')
  [ "$raison" = CreateContainerConfigError ] && break
  sleep 1
done
echo "  état : $raison"
"${KA[@]}" get events --field-selector involvedObject.name=essai-utilisateur,reason=Failed -o jsonpath='{.items[0].message}' |
  sed 's/ (pod: .*//; s/^/  /'
echo
"${KA[@]}" delete pod essai-utilisateur --wait=false >/dev/null
