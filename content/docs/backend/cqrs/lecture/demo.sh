#!/usr/bin/env bash
# Chapitre V.6.1 : six mois de sinistres, et le tableau de bord lu dans le modèle d'écriture puis dans le modèle de lecture (exemples/sinistres).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
# Les durées varient d'un passage à l'autre ; les dossiers, non (graine fixe).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/sinistres"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
echo "== TestDemoLecture"
go test -count=1 -v -timeout 20m -run "^TestDemoLecture\$" ./internal/adapters/postgres 2>&1 \
  | grep -E "^ +cqrs_demo_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +cqrs_demo_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
