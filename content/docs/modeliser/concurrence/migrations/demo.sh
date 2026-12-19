#!/usr/bin/env bash
# Chapitre IV.3.3 : les migrations du schéma, et le code sqlc à jour (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go et un moteur de conteneurs (podman ou docker) :
# PostgreSQL 18 dans un conteneur jetable, sur le port 55436.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
nom=ddd-modele-pg-migrations
docker run -d --rm --name "$nom" -e POSTGRES_PASSWORD=demo -p 55436:5432 \
  docker.io/library/postgres:18 >/dev/null 2>&1
trap 'docker stop "$nom" >/dev/null 2>&1' EXIT
until docker exec "$nom" pg_isready -U postgres -h 127.0.0.1 >/dev/null 2>&1; do sleep 0.5; done
export DATABASE_URL="postgres://postgres:demo@127.0.0.1:55436/postgres?sslmode=disable"
echo "== go run . migrations"
go run . migrations
echo "== depot/genere.sh diff"
depot/genere.sh diff 2>&1 | { grep -v "^Emulate Docker" || true; }
echo "(code de sortie : ${PIPESTATUS[0]} : le code généré est à jour)"
