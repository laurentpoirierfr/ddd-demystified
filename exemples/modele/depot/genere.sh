#!/usr/bin/env bash
# Régénère depot/db avec sqlc, dans un conteneur (sqlc n'a pas à être
# installé). À lancer après toute modification des migrations ou des
# requêtes ; le code généré est versionné.
set -euo pipefail
cd "$(dirname "$0")/.."
utilisateur=(--user "$(id -u):$(id -g)")
docker --version 2>/dev/null | grep -qi podman && utilisateur=(--userns=keep-id)
docker run --rm --volume "$PWD:/src:Z" --workdir /src "${utilisateur[@]}" \
  docker.io/sqlc/sqlc:1.31.1 "${1:-generate}"
