#!/usr/bin/env bash
# VIII.9.1 : mesurer avant de régler. La tempête : des déclarations de
# sinistre par l'espace assuré, à débit croissant, contre Sinistres 1.1.0.
# Où le système cède, et pourquoi.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../charge.sh"
installer >/dev/null || exit 1
# L'autoscaler est le sujet de la page suivante : ici, le nombre de pods
# est fixé à la main.
"${KA[@]}" delete hpa sinistres-api --ignore-not-found >/dev/null
# Les limites à l'entrée aussi (page VIII.9.3).
sans_limites
sinistres_avec_chaine 1.1.0 || exit 1
pods_api 2 || exit 1
ouvrir || exit 1
trap '"${KA[@]}" delete pod tempete --ignore-not-found --wait=false >/dev/null; fermer' EXIT
preparer_tempete || exit 1
echo "== Le système"
ligne "Sinistres" "$(version_de sinistres-api), $("${KA[@]}" get deploy sinistres-api -o jsonpath='{.spec.replicas}') pods d'API"
ligne "la tempête" "des déclarations, 30 s par palier"

for d in 50 100 200 400 800; do
  echo
  echo "== $d déclarations par seconde"
  tempete "$d" 30s | grep -v 'level=' | sed 's/^/  /'
done

echo
echo "== À 800 par seconde : ce que font les connexions de Sinistres"
tempete 800 30s >/dev/null &
K6PID=$!
sleep 15
attentes | sed 's/^/  /'
"${KA[@]}" top pods --no-headers -l 'app.kubernetes.io/name in (sinistres-api,postgres)' 2>/dev/null |
  while read -r pod cpu _; do ligne "${pod%-*-*}" "$cpu de processeur"; done
wait "$K6PID"

echo
echo "== Deux fois plus de pods d'API"
pods_api 4 || exit 1
ligne "Sinistres" "$("${KA[@]}" get deploy sinistres-api -o jsonpath='{.spec.replicas}') pods d'API"
tempete 800 30s | grep -v 'level=' | sed 's/^/  /'
pods_api 2
