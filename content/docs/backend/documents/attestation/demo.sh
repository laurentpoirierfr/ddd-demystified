#!/usr/bin/env bash
# Chapitre V.13.1 : l'attestation de Mme Martin, remise le 15/03, refaite en septembre ; le PDF remis est écrit dans attestation.pdf (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
# Les clés du sceau sont tirées de leur nom : mêmes signatures à chaque passage.
set -uo pipefail
ici="$(cd "$(dirname "$0")" && pwd)"
cd "$ici/../../../../../exemples/contrats"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
export ATTESTATION_PDF="$ici/attestation.pdf"
echo "== TestDemoAttestation"
go test -count=1 -v -timeout 20m -run "^TestDemoAttestation\$" ./internal/adapters/postgres 2>&1 \
  | grep -E "^ +documents_demo_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +documents_demo_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
