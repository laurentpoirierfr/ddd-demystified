#!/usr/bin/env bash
# Chapitre V.2.2 : les migrations, le code généré par sqlc, et une requête fautive arrêtée à la génération (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (sqlc tourne en conteneur, Testcontainers démarre PostgreSQL).
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/contrats"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
utilisateur=(--user "$(id -u):$(id -g)")
case "$(docker --version 2>&1)" in *[Pp]odman*) utilisateur+=(--userns=keep-id) ;; esac
sqlc() { docker run --rm --volume "$1:/src" --workdir /src "${utilisateur[@]}" docker.io/sqlc/sqlc:1.31.1 generate 2>&1 | grep -v "Emulate Docker CLI"; }

echo "== les migrations, embarquées dans le binaire"
ls internal/adapters/postgres/migrations
echo
echo "== les requêtes nommées, et ce que sqlc en génère"
grep -h "^-- name:" internal/adapters/postgres/queries/*.sql
echo
grep -h "^func (q \*Queries)" internal/adapters/postgres/db/*.go | sed -E "s/^func \(q \*Queries\) //; s/ \{$//; s/ctx context.Context, ?//"
echo
echo "== régénérer : le code versionné est-il à jour ?"
sqlc "$PWD"
if git diff --quiet -- internal/adapters/postgres/db && [ -z "$(git status --porcelain -- internal/adapters/postgres/db)" ]; then
  echo "à jour : aucune différence"
else
  git status --short -- internal/adapters/postgres/db
fi
echo
copie=$(mktemp -d)
trap 'rm -rf "$copie"' EXIT
fautive() { # $1 : la requête ajoutée à une copie des requêtes
  rm -rf "${copie:?}"/*
  cp sqlc.yaml "$copie"/ && mkdir -p "$copie/internal/adapters/postgres" \
    && cp -r internal/adapters/postgres/migrations internal/adapters/postgres/queries "$copie/internal/adapters/postgres/"
  printf '\n-- name: Fautive :one\n%s\n' "$1" >> "$copie/internal/adapters/postgres/queries/contrats.sql"
  echo "$1"
  sqlc "$copie"
  if [ -d "$copie/internal/adapters/postgres/db" ]; then echo "→ générée sans erreur"; else echo "→ génération refusée"; fi
}
echo "== une colonne absente du schéma, citée directement"
fautive "SELECT plafond_max FROM garanties WHERE numero = @numero;"
echo
echo "== la même colonne, dans l'argument d'une fonction"
fautive "SELECT sum(plafond_max) FROM garanties WHERE numero = @numero;"
echo
echo "== les migrations, deux fois de suite sur une base neuve"
go test -count=1 -v -run 'TestMigrateIdempotent' ./internal/adapters/postgres 2>&1 | grep -E "^--- |^(PASS|FAIL)$" | sed -E "s/ \([0-9.]+s\)//"
