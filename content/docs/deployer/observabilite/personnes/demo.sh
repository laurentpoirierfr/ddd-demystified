#!/usr/bin/env bash
# VIII.5.2 : ce que la trace ne doit pas dire. Un span piégé, envoyé au
# collecteur, montre ce qu'il retire ; puis les traces réelles des dix
# dernières minutes sont fouillées à la recherche de Mme Martin.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../../cluster.sh"
installer >/dev/null || exit 1
jaeger_ouvrir || exit 1
"${KA[@]}" port-forward svc/collecteur 14318:4318 >/dev/null 2>&1 &
PFC=$!
trap 'jaeger_fermer; kill $PFC 2>/dev/null' EXIT
sleep 3

echo "== Un span piégé, envoyé au collecteur"
# Ce qu'une instrumentation ou un développeur pressé pourrait écrire : l'IP
# et le navigateur de l'assurée, une chaîne de requête, un courriel et un
# IBAN dans des attributs.
TID=$(od -An -tx1 -N16 /dev/urandom | tr -d ' \n')
DEBUT=$(date +%s%N)
jq -n --arg tid "$TID" --arg d "$DEBUT" --arg f "$((DEBUT + 2000000))" '{resourceSpans: [{
  resource: {attributes: [{key: "service.name", value: {stringValue: "essai-personnes"}}]},
  scopeSpans: [{spans: [{traceId: $tid, spanId: "1122334455667788", name: "POST /v1/sinistres", kind: 2,
    startTimeUnixNano: $d, endTimeUnixNano: $f, attributes: [
      {key: "http.route", value: {stringValue: "/v1/sinistres"}},
      {key: "client.address", value: {stringValue: "203.0.113.7"}},
      {key: "user_agent.original", value: {stringValue: "Mozilla/5.0 (X11; Linux x86_64)"}},
      {key: "url.query", value: {stringValue: "courriel=martin@example.com"}},
      {key: "sinistre.numero", value: {stringValue: "S-000042"}},
      {key: "assure.courriel", value: {stringValue: "martin@example.com"}},
      {key: "note", value: {stringValue: "virement sur FR7630006000011234567890189"}}]}]}]}]}' |
  curl -s -o /dev/null -w '  envoyé au collecteur : HTTP %{http_code}\n' -H 'Content-Type: application/json' \
    --data-binary @- http://127.0.0.1:14318/v1/traces
sleep 8
echo "  ce que Jaeger en garde :"
trace "$TID" | jq -r '.result.resourceSpans[].scopeSpans[].spans[].attributes[] | "    \(.key) = \(.value | to_entries[0].value)"' | sort

echo
echo "== Les traces réelles des dix dernières minutes"
TOUT=$(mktemp)
for s in espace-assure sinistres-api sinistres-worker indemnisation contrats-api contrats-worker; do
  for t in $(traces "$s" "" 10); do trace "$t"; done
done | jq -s '[.[].result.resourceSpans[]?.scopeSpans[].spans[]] | unique_by(.spanId)' >"$TOUT"
ligne "traces" "$(jq '[.[].traceId] | unique | length' "$TOUT")"
ligne "spans" "$(jq 'length' "$TOUT")"
ligne "attributs différents" "$(jq '[.[].attributes[]?.key] | unique | length' "$TOUT")"
for cherche in martin@example.com FR7630006000011234567890189 "Claire Martin" Mozilla "code="; do
  ligne "« $cherche »" "$(jq --arg c "$cherche" '[.[].attributes[]?.value | to_entries[0].value | tostring | select(contains($c))] | length' "$TOUT") fois"
done
echo "  le SQL tracé, par exemple :"
jq -r '[.[].attributes[]? | select(.key == "db.query.text") | .value.stringValue | select(test("SELECT numero, document, version FROM sinistres"))][0]' "$TOUT" | sed '/^ *$/d; s/^/    /'
echo "  les URL des API tracées :"
jq -r '[.[].attributes[]? | select(.key == "url.path") | .value.stringValue | select(test("^/(v1|api)/"))] | unique | .[]' "$TOUT" |
  sed -E 's/S-[0-9]{6}/S-…/' | sort -u | sed 's/^/    /'
rm -f "$TOUT"
