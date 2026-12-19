#!/usr/bin/env bash
# Chapitre IV.3.1 : deux modifications simultanées, sans verrou (programme exemples/modele).
#   ./demo.sh > resultats.txt
# Nécessite Go et un moteur de conteneurs (podman ou docker) :
# PostgreSQL 18 dans un conteneur jetable, sur le port 55434.
set -euo pipefail
cd "$(dirname "$0")/../../../../../exemples/modele"
nom=ddd-modele-pg-simultanes
docker run -d --rm --name "$nom" -e POSTGRES_PASSWORD=demo -p 55434:5432 \
  docker.io/library/postgres:18 >/dev/null 2>&1
trap 'docker stop "$nom" >/dev/null 2>&1' EXIT
until docker exec "$nom" pg_isready -U postgres -h 127.0.0.1 >/dev/null 2>&1; do sleep 0.5; done
export DATABASE_URL="postgres://postgres:demo@127.0.0.1:55434/postgres?sslmode=disable"
echo "== go run . concurrence"
go run . concurrence
