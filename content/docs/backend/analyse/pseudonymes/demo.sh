#!/usr/bin/env bash
# Chapitre V.14.2 : l'empreinte qui se renverse, le pseudonyme du coffre, la valeur exacte qui identifie, les cases masquées
# (exemples/entrepot).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
# Le portefeuille est tiré avec une graine fixe, les clés du coffre de leur
# nom : mêmes chiffres et mêmes pseudonymes à chaque passage ; seules les
# durées varient.
set -uo pipefail
ici="$(cd "$(dirname "$0")" && pwd)"
EXEMPLES="$ici/../../../../../exemples"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
filtre() { grep -E "^ +demo_test|^ *--- |^(PASS|FAIL)$" | sed -E "s/^ +demo_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"; }

echo "== TestDemoPseudonymes"
(cd "$EXEMPLES/entrepot" && go test -count=1 -v -timeout 20m -run '^TestDemoPseudonymes$' ./internal/entrepot 2>&1) | filtre
