#!/usr/bin/env bash
# VIII.5.1 : une trace, de l'écran au règlement. Mme Martin déclare un
# incendie depuis l'espace assuré ; un expert chiffre les dommages, et la
# saga va jusqu'à Indemnisation. Chaque geste est une trace, lue dans Jaeger.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../../cluster.sh"
installer >/dev/null || exit 1
ouvrir || exit 1
jaeger_ouvrir || exit 1
trap 'fermer; jaeger_fermer; kill ${PFS:-} 2>/dev/null' EXIT
arbre() { python3 "$ICI/../arbre.py" --sans-sql; }
FORGE=0af7651916cd43dd8448eb211c80319c

echo "== La déclaration, depuis l'écran"
# La connexion dans un vrai navigateur (VIII.3.3), puis l'appel que fait
# l'écran de déclaration, avec le cookie de session. L'appel porte un
# traceparent inventé : le BFF, entrée publique, ne doit pas le reprendre.
COOKIE=$({ navigateur "$ICI/../../dependances/sessions/connexion.js" 2>/dev/null; rm -rf "$SORTIE"; } | tail -1)
N=$(curl -s -b "$COOKIE" -H "Origin: $ESPACE" -H 'Content-Type: application/json' -H "Idempotency-Key: trace-$(date +%s)" \
  -H "traceparent: 00-$FORGE-b7ad6b7169203331-01" "$ESPACE/api/espace/H-1042/sinistres" \
  -d '{"nature":"incendie","survenu_le":"2026-12-21","iban":"FR7630006000011234567890189"}' | jq -r .numero)
sleep 12
T=$(traces espace-assure "POST /api/espace/{contrat}/sinistres" 2 | head -1)
TRACE=$(mktemp)
trace "$T" >"$TRACE"
ligne "sinistre déclaré" "$N"
ligne "traceparent envoyé par l'appelant" "${FORGE:0:16}…"
ligne "trace ouverte par le BFF" "${T:0:16}…"
ligne "lien vers le contexte reçu" "$(jq -r '[.. | objects | select(has("links")) | .links[]?.traceId] | map(select(. == "'$FORGE'")) | length' "$TRACE")"
arbre <"$TRACE"

echo
echo "== L'expertise, jusqu'au règlement"
# Le gestionnaire et l'expert n'ont pas d'écran dans le livre : leurs appels
# vont à l'API Sinistres par port-forward, l'identité posée à la main.
"${KA[@]}" port-forward deploy/sinistres-api 18301:8080 >/dev/null 2>&1 &
PFS=$!
sleep 3
en() { local u=$1 g=$2; shift 2; curl -s -H "X-Forwarded-User: $u" -H "X-Forwarded-Preferred-Username: $u" \
  -H "X-Forwarded-Email: $u@assurance.example" -H "X-Forwarded-Groups: $g" -H 'Content-Type: application/json' "$@"; }
en dupont gestionnaire "http://127.0.0.1:18301/v1/sinistres/$N/mission" -d '{"expert":"roussel"}' >/dev/null
en roussel expert "http://127.0.0.1:18301/v1/sinistres/$N/expertise" -d '{"dommages_centimes":345000}' >/dev/null
sleep 15
T=$(traces sinistres-api "POST /v1/sinistres/{numero}/expertise" 2 | head -1)
trace "$T" >"$TRACE"
ligne "état du dossier" "$(en dupont gestionnaire "http://127.0.0.1:18301/v1/sinistres/$N" | jq -r .etat)"
arbre <"$TRACE"
echo "  dont SQL : $(jq '[.result.resourceSpans[].scopeSpans[].spans[] | select(.attributes[]?.key == "db.system.name")] | length' "$TRACE") spans"

echo
echo "== Les journaux de la même trace"
for d in sinistres-api sinistres-worker indemnisation; do
  for p in $("${KA[@]}" get pods -l app.kubernetes.io/name="$d" -o name); do
    "${KA[@]}" logs "$p" --since=5m 2>/dev/null
  done | grep "\"trace_id\":\"$T\"" | jq -r --arg d "$d" '"  \($d | . + " " * (17 - length)) \(.msg)\(if .demande then " " + .demande else "" end)\(if .path then " " + .path else "" end)"'
done
rm -f "$TRACE"
