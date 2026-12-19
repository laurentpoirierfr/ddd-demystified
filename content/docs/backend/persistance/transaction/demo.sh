#!/usr/bin/env bash
# Chapitre V.2.3 : huit conseillers en même temps, sur un même contrat ou chacun le sien (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
# Les nombres de conflits varient d'un passage à l'autre ; les trois invariants, jamais.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
journal() { go test -count=1 -v -run "$1" ./internal/adapters/postgres 2>&1 \
  | grep -E "^ +persistance_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +persistance_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"; }
echo "== 8 conseillers × 25 commandes « plafond + 10 € »"
journal TestUnAgregatParTransaction
