#!/usr/bin/env bash
# Chapitre V.12.3 : les relevés rapprochés, la représentation, la mise en demeure et la suspension (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
# Le prestataire de paiement est simulé. Les durées varient d'un passage à l'autre ; les dossiers, non (graine fixe).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
echo "== TestDemoImpayes"
go test -count=1 -v -timeout 20m -run "^TestDemoImpayes\$" ./internal/adapters/postgres 2>&1 \
  | grep -E "^ +encaissement_demo_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +encaissement_demo_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
