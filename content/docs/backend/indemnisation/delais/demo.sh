#!/usr/bin/env bash
# Chapitre V.5.3 : les échéances de la saga, avec une horloge qu'on avance à la main (exemples/sinistres).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/sinistres"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
echo "== TestDemoDelais"
go test -count=1 -v -run "^TestDemoDelais\$" ./internal/adapters/postgres 2>&1 \
  | grep -E "^ +saga_demo_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +saga_demo_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
