#!/usr/bin/env bash
# Chapitre V.6.3 : une projection nouvelle construite sur le passé, et le tableau reconstruit en relisant le journal (exemples/sinistres).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL et Redpanda).
# Les durées varient d'un passage à l'autre ; les dossiers, non (graine fixe).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/sinistres"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
echo "== TestDemoReconstruire"
go test -count=1 -v -timeout 20m -run "^TestDemoReconstruire\$" ./internal/adapters/postgres 2>&1 \
  | grep -E "^ +cqrs_demo_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +cqrs_demo_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
