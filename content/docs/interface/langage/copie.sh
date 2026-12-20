#!/usr/bin/env bash
# Outils des démonstrations du chapitre VI.3, à sourcer : une copie jetable
# de Sinistres et de l'espace assuré, où l'on change le code sans toucher au
# dépôt, et de quoi y lancer les générateurs et le compilateur TypeScript.
set -uo pipefail
RACINE=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)
COPIE=$(mktemp -d)
trap 'rm -rf "$COPIE"' EXIT
mkdir -p "$COPIE/exemples"
for m in sinistres espace-assure; do
  rsync -a --exclude "/$m/bin" --exclude .git "$RACINE/exemples/$m" "$COPIE/exemples/"
done
SIN=$COPIE/exemples/sinistres
BFF=$COPIE/exemples/espace-assure
# Les modules seuls, sans le go.work du dépôt.
export GOWORK=off
docker() { command docker "$@" 2> >(grep -v "Emulate Docker CLI" >&2); }
[ -d "$BFF/frontend/node_modules" ] || make -s -C "$RACINE/exemples/espace-assure" web >/dev/null 2>&1

# remplacer FICHIER ANCIEN NOUVEAU : un changement de code, dans la copie.
remplacer() {
  grep -qF -- "$2" "$1" || { echo "échec : « $2 » introuvable dans $1" >&2; exit 1; }
  python3 -c 'import sys; p,a,b=sys.argv[1:]; s=open(p).read(); open(p,"w").write(s.replace(a,b))' "$1" "$2" "$3"
}
# tsc : vérifie les types de l'application de la copie (Node en conteneur).
tsc() {
  docker run --rm --userns=keep-id -e HOME=/tmp --volume "$BFF/frontend:/app" --workdir /app \
    docker.io/library/node:24-alpine npx tsc -b 2>&1 | grep -v '^npm notice' | sed -E "s/ (on|in) type '.*/ …/"
}
# gotest DOSSIER ARGS… : go test, réduit aux lignes utiles.
gotest() {
  (cd "$1" && shift && go test -count=1 "$@" 2>&1) | grep -E '^\s+\S+_test\.go:[0-9]+:|^ok|^--- ' |
    sed -E 's/^\s+//; s/\t\(?[0-9.]+s\)?$//; s/ +\([0-9.]+s\)$//'
}
