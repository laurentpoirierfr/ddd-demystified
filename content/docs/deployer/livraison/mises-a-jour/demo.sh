#!/usr/bin/env bash
# VIII.6.3 : mettre à jour sans y penser. Renovate, lancé sur le poste en
# mode « recherche » (il ne modifie rien et n'ouvre aucune pull request),
# lit renovate.json et dit ce qu'il proposerait pour les services, leurs
# images et les manifestes. Sans jeton GitHub : les actions de la chaîne ne
# sont pas recherchées.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../../cluster.sh"
O=$(mktemp -d) && chmod 777 "$O"
trap 'rm -rf "$O"' EXIT
podman run --rm -v "$RACINE:/usr/src/app:ro,Z" -v "$O:/out:Z" -w /usr/src/app -e LOG_LEVEL=warn \
  -e RENOVATE_INCLUDE_PATHS='["exemples/contrats/**","exemples/sinistres/**","exemples/espace-assure/**","exemples/indemnisation/**","exemples/menu/**","exemples/kubernetes/**"]' \
  docker.io/renovate/renovate:45.49.0 --platform=local --dry-run=lookup \
  --report-type=file --report-path=/out/rapport.json >/dev/null 2>&1
R="$O/rapport.json"
[ -s "$R" ] || { echo "pas de rapport" >&2; exit 1; }

echo "== Ce que Renovate surveille"
jq -r '.repositories.local.packageFiles | to_entries[] |
  "\(.key)|\(.value | length) fichier\(if (.value | length) > 1 then "s" else "" end), \([.value[].deps[]] | length) dépendances, \([.value[].deps[] | select((.updates | length) > 0)] | length) à mettre à jour"' "$R" | tableau

echo
echo "== Les propositions, par nature"
jq -r '[.repositories.local.packageFiles[][] | .deps[] | .updates[]? | .updateType] | group_by(.) | .[] | "\(.[0])|\(length)"' "$R" | tableau

echo
echo "== Quelques propositions"
# Une proposition par dépendance, et par regroupement : ce que deviendraient
# les pull requests.
jq -r '[.repositories.local.packageFiles[][] | .deps[] | select((.updates | length) > 0) |
    {dep: .depName, de: (.currentValue // ""), u: .updates[0]}] | unique_by(.dep) | .[] |
  select(.dep | test("^(go.opentelemetry.io/otel|github.com/jackc/pgx/v5|github.com/nats-io/nats.go|docker.io/library/postgres|quay.io/keycloak/keycloak|docker.io/valkey/valkey|docker.io/redpandadata/redpanda)$")) |
  "\(.dep)|\(.de) → \(.u.newValue // "")\(if .u.updateType == "pinDigest" then "@" + .u.newDigest[0:19] + "…" else "" end) (\(.u.updateType)\(if .u.groupName then ", " + .u.groupName else "" end))"' "$R" | tableau
