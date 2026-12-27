#!/usr/bin/env bash
# Chapitre V.9.2 : une grille corrigée, un devis qui se refait, des grilles immuables en base (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
echo "== une correction ne refait pas le passé (le domaine)"
go test -count=1 -v -run 'TestUneCorrectionNeRefaitPasLePasse$' ./internal/domain/tarif 2>&1 \
  | grep -v -E "^(=== RUN|ok |FAIL	)" | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
journal() { go test -count=1 -v -run "$1" ./internal/adapters/postgres 2>&1 \
  | grep -E "^ +tarif_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"; }
echo
echo "== les grilles et le devis en base"
journal 'TestLesGrillesEtLesDevisEnBase$'
echo
echo "== une grille publiée ne bouge plus"
journal 'TestUneGrillePublieeNeBougePas$'
