#!/usr/bin/env bash
# Le système du chapitre V.4, pour les démonstrations : PostgreSQL (une base
# par contexte), NATS JetStream, l'API de Contrats (avec son relais
# d'outbox), le worker et l'API de Sinistres. À sourcer depuis un demo.sh :
#   . "$(dirname "$0")/../systeme.sh"; demarrer
# Tout ce qui est lancé ici est arrêté à la sortie du script.
set -uo pipefail
RACINE=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)
PG=ddd-v4-postgres
NATS=ddd-v4-nats
PG_PORT=55441
NATS_PORT=54241
CONTRATS=http://127.0.0.1:18141
SINISTRES=http://127.0.0.1:18142
WORKER=http://127.0.0.1:18143
BIN=$(mktemp -d)
declare -A PIDS=()

# docker : Docker, ou Podman sans son avertissement d'émulation.
docker() { command docker "$@" 2> >(grep -v "Emulate Docker CLI" >&2); }

# journaux : en cas d'échec, la fin du journal de chaque binaire (sur stderr).
journaux() { for f in "$BIN"/*.log; do echo "--- $f" >&2; tail -n 8 "$f" >&2; done; }

arreter() {
  for p in "${PIDS[@]}"; do kill "$p" 2>/dev/null; done
  wait 2>/dev/null
  docker rm -f "$PG" "$NATS" >/dev/null 2>&1
  rm -rf "$BIN"
}
trap arreter EXIT

# sql BASE REQUÊTE : exécute une requête, sortie brute.
sql() { docker exec "$PG" psql -U postgres -d "$1" -Atc "$2"; }

# pret URL : attend que la sonde de disponibilité réponde 200.
pret() {
  for _ in $(seq 150); do
    [ "$(curl -s -o /dev/null -w '%{http_code}' "$1/health/ready")" = 200 ] && return 0
    sleep 0.2
  done
  echo "pas prêt : $1" >&2; return 1
}

# lancer NOM BINAIRE ADRESSE BASE : démarre un binaire, configuré par
# l'environnement seul (il tourne dans $BIN, où il ne trouve aucun fichier).
lancer() {
  (cd "$BIN" && exec env HTTP_ADDRESS="$3" SERVICE_NAME="$1" \
    POSTGRES_URL="postgres://postgres:demo@127.0.0.1:$PG_PORT/$4?sslmode=disable" POSTGRES_AUTO_MIGRATE=true \
    MESSAGING_NATS_URL="nats://127.0.0.1:$NATS_PORT" LOG_FORMAT=json TELEMETRY_ENABLED=false SHUTDOWN_TIMEOUT=2s \
    "$BIN/$2" >"$BIN/$1.log" 2>&1) &
  PIDS[$1]=$!
}

# arreter_service NOM : arrête un des binaires lancés.
arreter_service() { kill "${PIDS[$1]}" 2>/dev/null; wait "${PIDS[$1]}" 2>/dev/null; unset "PIDS[$1]"; }

demarrer() {
  docker rm -f "$PG" "$NATS" >/dev/null 2>&1
  docker run -d --name "$PG" -e POSTGRES_PASSWORD=demo -p "$PG_PORT:5432" docker.io/library/postgres:18 >/dev/null
  docker run -d --name "$NATS" -p "$NATS_PORT:4222" docker.io/library/nats:2.12-alpine -js >/dev/null
  (cd "$RACINE/exemples/contrats" && go build -o "$BIN/contrats-api" ./cmd/api) &&
  (cd "$RACINE/exemples/sinistres" && go build -o "$BIN/sinistres-api" ./cmd/api && go build -o "$BIN/sinistres-worker" ./cmd/worker) || exit 1
  for _ in $(seq 100); do docker exec "$PG" pg_isready -U postgres -q 2>/dev/null && break; sleep 0.2; done
  sleep 1
  sql postgres "CREATE DATABASE contrats" >/dev/null && sql postgres "CREATE DATABASE sinistres" >/dev/null
  lancer contrats-api contrats-api 127.0.0.1:18141 contrats
  lancer sinistres-worker sinistres-worker 127.0.0.1:18143 sinistres
  pret "$CONTRATS" && pret "$WORKER" || exit 1
  lancer sinistres-api sinistres-api 127.0.0.1:18142 sinistres
  pret "$SINISTRES" || exit 1
}

# appel MÉTHODE URL [CORPS] : affiche le code HTTP, et garde le corps dans $CORPS.
appel() {
  local f="$BIN/corps"
  CODE=$(curl -s -o "$f" -w '%{http_code}' -X "$1" -H 'Content-Type: application/json' ${3:+-d "$3"} "$2")
  CORPS=$(cat "$f")
}

# ms : l'heure en millisecondes.
ms() { date +%s%3N; }

SOUSCRIPTION='{"numero":"H-1042","assure":{"nom":"Claire Martin","courriel":"martin@example.com"},
  "bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01",
  "garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":14000000},
    {"nature":"degat-des-eaux","franchise":{"fixe_centimes":30000},"plafond_centimes":200000},
    {"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":14000000}]}'
