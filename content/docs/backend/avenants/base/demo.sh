#!/usr/bin/env bash
# Chapitre V.8.2 : l'historique bitemporel dans PostgreSQL (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
journal() { go test -count=1 -v -run "$1" ./internal/adapters/postgres 2>&1 \
  | grep -E "^ +(historique|persistance)_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"; }
echo "== les lignes de versions_garanties, et un avenant rétroactif vu de la base"
journal 'TestLHistoriqueEnBase$'
echo
echo "== la lecture bitemporelle en SQL"
journal 'TestLaLectureBitemporelleEnSQL$'
echo
echo "== la contrainte d'exclusion"
journal 'TestLaBaseRefuseDeuxVersionsPourUnMemeJour$'
echo
echo "== lister vingt contrats, ou les lire un par un (le test du chapitre V.2)"
journal 'TestListerSansNPlusUn$'
