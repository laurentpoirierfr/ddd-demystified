#!/usr/bin/env bash
# Chapitre V.2.1 : une commande vue de PostgreSQL, et une liste sans N+1 (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
journal() { go test -count=1 -v -run "$1" ./internal/adapters/postgres 2>&1 \
  | grep -E "^ +persistance_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +persistance_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"; }
echo "== les instructions d'une modification de plafond"
journal TestTraceDUneCommande
echo
echo "== lister vingt contrats, ou les lire un par un"
journal TestListerSansNPlusUn
