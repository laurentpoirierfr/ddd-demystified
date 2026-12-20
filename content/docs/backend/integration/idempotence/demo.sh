#!/usr/bin/env bash
# Chapitre V.4.3 : doublons, événements inconnus, et l'ordre des relivraisons (exemples/sinistres).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL et Redpanda).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/sinistres"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
for t in TestDemoDoublons TestDemoInconnus TestDemoOrdre; do
  echo "== $t"
  go test -count=1 -v -run "^$t\$" ./internal/adapters/messaging 2>&1 \
    | grep -E "^ +demo_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +demo_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
  echo
done
