#!/usr/bin/env bash
# VIII.9.2 : monter en charge. Sinistres 1.2.0 scelle le journal d'audit
# par lots ; l'autoscaler ajoute des pods quand le processeur monte. Le
# maillon faible se déplace, un changement après l'autre : le BFF, puis les
# connexions à PostgreSQL, que PgBouncer met en commun.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../charge.sh"
installer >/dev/null || exit 1
sinistres_avec_chaine 1.2.0 || exit 1
ouvrir || exit 1
SORTIE=$(mktemp)
trap '"${KA[@]}" delete pod tempete --ignore-not-found --wait=false >/dev/null; fermer; rm -f "$SORTIE"' EXIT
preparer_tempete || exit 1
resume() { grep -v 'level=' "$SORTIE" | sed 's/^/  /'; }
# deux_minutes : la tempête à 1600 par seconde, suivie toutes les 15 s.
deux_minutes() {
  ligne "BFF, redémarrages avant" "$(redemarrages_bff)"
  tempete 1600 120s >"$SORTIE" 2>&1 &
  K6PID=$!
  suivre 120
  wait "$K6PID"
  resume
  ligne "BFF, redémarrages après" "$(redemarrages_bff)"
  ligne "refus de PostgreSQL" "$(refus_postgres) « too many clients »"
}

echo "== Le journal d'audit scellé par lots, 2 pods d'API, 2 pods de BFF"
etape sinistres || exit 1
"${KA[@]}" delete hpa sinistres-api --ignore-not-found >/dev/null
ligne "Sinistres" "$(version_de sinistres-api), schéma $(schema_sinistres)"
tempete 800 30s >"$SORTIE" 2>&1 &
K6PID=$!
sleep 15
attentes | sed 's/^/  /'
ligne "entrées en attente de scellement" "$(en_attente)"
wait "$K6PID"
resume
ligne "en attente, après la tempête" "$(en_attente)"
echo
echo "  à 1600 par seconde"
tempete 1600 30s >"$SORTIE" 2>&1
resume

echo
echo "== L'autoscaler pour Sinistres ; le BFF et la base comme avant"
etape sinistres || exit 1
deux_minutes

echo
echo "== Un autoscaler pour le BFF aussi, 256 Mio ; la base comme avant"
etape bff || exit 1
deux_minutes

echo
echo "== Et PgBouncer devant PostgreSQL"
etape tout || exit 1
deux_minutes

echo
echo "== Après la tempête"
sleep 240
ligne "4 minutes plus tard" "Sinistres $("${KA[@]}" get hpa sinistres-api -o jsonpath='{.status.desiredReplicas}') pods, BFF $("${KA[@]}" get hpa espace-assure -o jsonpath='{.status.desiredReplicas}') pods"
