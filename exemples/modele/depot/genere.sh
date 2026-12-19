#!/usr/bin/env bash
# Régénère depot/db avec sqlc, dans un conteneur (sqlc n'a pas à être
# installé). À lancer après toute modification des migrations ou des
# requêtes ; le code généré est versionné.
set -euo pipefail
cd "$(dirname "$0")/.."
# Avec podman sans privilèges, --userns=keep-id fait correspondre son
# identité dans le conteneur, et --user la fait utiliser : l'image tourne
# sinon en root, et un fichier nouveau appartiendrait à un uid du sous-espace
# (100000). Avec docker, --user suffit.
case "$(docker --version 2>&1)" in
  *[Pp]odman*) utilisateur=(--userns=keep-id --user "$(id -u):$(id -g)") ;;
  *) utilisateur=(--user "$(id -u):$(id -g)") ;;
esac
docker run --rm --volume "$PWD:/src:Z" --workdir /src "${utilisateur[@]}" \
  docker.io/sqlc/sqlc:1.31.1 "${1:-generate}"
