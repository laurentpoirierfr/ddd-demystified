#!/usr/bin/env bash
# Chapitre IV.3.2 : le verrou optimiste, le conflit et la reprise (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go et un moteur de conteneurs (podman ou docker) :
# PostgreSQL 18 dans un conteneur jetable, sur le port 55435.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
nom=ddd-modele-pg-verrou
docker run -d --rm --name "$nom" -e POSTGRES_PASSWORD=demo -p 55435:5432 \
  docker.io/library/postgres:18 >/dev/null 2>&1
trap 'docker stop "$nom" >/dev/null 2>&1' EXIT
until docker exec "$nom" pg_isready -U postgres -h 127.0.0.1 >/dev/null 2>&1; do sleep 0.5; done
export DATABASE_URL="postgres://postgres:demo@127.0.0.1:55435/postgres?sslmode=disable"
echo "== go run . verrou"
go run . verrou
