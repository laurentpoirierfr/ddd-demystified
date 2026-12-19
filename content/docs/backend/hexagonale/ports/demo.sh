#!/usr/bin/env bash
# Chapitre V.1.2 : une même suite de contrat pour deux adaptateurs, en mémoire et PostgreSQL (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
for a in memory postgres; do
  echo "== go test -run TestContract ./internal/adapters/$a"
  debut=$(date +%s%N)
  go test -count=1 -v -run 'TestContract' ./internal/adapters/$a 2>&1 | grep -E "^ *(--- |PASS$|FAIL)" | sed -E "s/ \([0-9.]+s\)//"
  echo "durée : $(( ($(date +%s%N) - debut) / 1000000 / 100 * 100 )) ms environ (compilation et conteneur compris)"
  echo
done
echo "== le reste de la suite PostgreSQL"
go test -count=1 -v -run 'TestMigrateIdempotent|TestNoOutbox' ./internal/adapters/postgres 2>&1 | grep -E "^(--- |PASS$|FAIL)" | sed -E "s/ \([0-9.]+s\)//"
