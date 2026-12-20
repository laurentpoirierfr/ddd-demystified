#!/usr/bin/env bash
# Chapitre V.7.2 : la même suite (contrat des ports et scénarios du service)
# jouée sur l'adaptateur en mémoire et sur PostgreSQL, puis l'ancienne
# numérotation de l'adaptateur en mémoire, et ce qui la trouve
# (exemples/sinistres).
#   ./demo.sh > resultats.txt
# Nécessite Go, et Docker ou Podman (Testcontainers démarre PostgreSQL).
# L'ancienne version est glissée par go test -overlay, dans une copie
# temporaire : le dépôt n'est jamais modifié. Les durées varient d'un
# passage à l'autre.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/sinistres"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# suite PAQUET [OPTIONS] : joue le contrat et les scénarios du service, et
# résume chaque sous-test : son résultat et sa durée.
suite() {
  local paquet=$1; shift
  go test -count=1 -v "$@" -run '^(TestContract|TestService)$' "$paquet" 2>&1 \
    | grep -E '^    --- |^--- |contract.go:[0-9]+: B a|^(ok|FAIL)\s' \
    | sed -E 's/^ +contract.go:[0-9]+: /      /; s/\t/  /g; s/github.com\/laurentpoirierfr\/ddd-demystified\/exemples\/sinistres\///'
}

echo "== Adaptateur en mémoire"
suite ./internal/adapters/memory
echo
echo "== PostgreSQL (Testcontainers, une base neuve par test)"
suite ./internal/adapters/postgres

# L'adaptateur en mémoire tel qu'il était avant ce chapitre : le compteur
# des numéros vivait dans l'état de la transaction, et revenait en arrière
# avec elle.
perl -0pe '
  s/tx := &txState\{s\.state\.clone\(\), &s\.numero\}/n := s.numero\n\ttx := &txState{s.state.clone(), &n}/ or die "tx";
  s/\ts\.state = tx\.state\n/\ts.state, s.numero = tx.state, n\n/ or die "commit";
' internal/adapters/memory/memory.go > "$tmp/memory.go" || exit 1
printf '{"Replace":{"%s":"%s"}}' "$PWD/internal/adapters/memory/memory.go" "$tmp/memory.go" > "$tmp/overlay.json"
echo
echo "== L'ancienne numérotation en mémoire : le numéro revient avec l'annulation"
diff -u internal/adapters/memory/memory.go "$tmp/memory.go" | grep -E '^[-+]\s' | sed 's/^/   /'
suite ./internal/adapters/memory -overlay "$tmp/overlay.json"
go test -count=1 -overlay "$tmp/overlay.json" -run '^(TestContract|TestService)$' ./internal/adapters/memory 2>&1 \
  | grep -E '✗|réservé par une transaction' | sed -E 's/^ +//; s/^contract.go:[0-9]+: //'
