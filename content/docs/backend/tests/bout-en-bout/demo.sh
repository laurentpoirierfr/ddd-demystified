#!/usr/bin/env bash
# Chapitre V.7.3 : tous les tests du service Sinistres, rangés par niveau,
# puis un worker mal assemblé que seul le test de bout en bout voit
# (exemples/sinistres).
#   ./demo.sh > resultats.txt
# Nécessite Go, jq, et Docker ou Podman (Testcontainers démarre PostgreSQL,
# Redpanda et NATS). L'erreur est glissée par go test -overlay, dans une
# copie temporaire : le dépôt n'est jamais modifié. Les durées varient d'un
# passage à l'autre.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/sinistres"
if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
  export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
fi
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
module=github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres

# niveaux FICHIER : résume une sortie go test -json par niveau : paquets,
# tests (les feuilles : un test sans sous-test), échecs, durée cumulée des
# paquets.
niveaux() {
  jq -s -r --arg m "$module/" '
    def niveau: sub($m; "") as $p
      | if ($p | startswith("internal/domain")) then "1 domaine"
        elif ($p | test("^internal/adapters/(postgres|messaging)$")) then "3 adaptateurs, avec conteneurs"
        elif ($p | startswith("test/e2e")) then "4 de bout en bout, binaires et conteneurs"
        else "2 service et adaptateurs, sans conteneur" end;
    (map(select(.Test != null and (.Action == "pass" or .Action == "fail"))) ) as $t
    | ($t | map(.Package + " " + .Test)) as $noms
    | [ $t[] | . as $e | select(($noms | map(startswith($e.Package + " " + $e.Test + "/")) | any) | not) ] as $feuilles
    | [ .[] | select(.Test == null and (.Action == "pass" or .Action == "fail") and .Elapsed != null) ] as $paquets
    | ($paquets | map(.Package | niveau) | unique)[] as $n
    | ($paquets | map(select(.Package | niveau == $n))) as $ps
    | ($feuilles | map(select(.Package | niveau == $n))) as $fs
    | "\($n | .[2:] | . + " " * (42 - length))\($ps | length) paquet(s)  \($fs | length) tests  \($fs | map(select(.Action == "fail")) | length) échec(s)  \($ps | map(.Elapsed) | add * 100 | round / 100) s"
  ' "$1"
}

echo "== Tous les tests, démonstrations des chapitres exclues"
debut=$(date +%s)
go test -count=1 -json -skip '^TestDemo' ./... > "$tmp/tous.json" 2>/dev/null
echo "durée totale, compilation comprise : $(( $(date +%s) - debut )) s (les paquets tournent en parallèle)"
niveaux "$tmp/tous.json"

# Le worker tel qu'il pourrait sortir d'une fusion maladroite : le relais du
# journal est construit, mais n'est plus démarré.
perl -0pe '
  s/journal, err := messaging\.JournalForwarder\(/_, err = messaging.JournalForwarder(/ or die "forwarder";
  s/consumer, journal, tableau, delais,/consumer, tableau, delais,/ or die "run";
' cmd/worker/main.go > "$tmp/main.go" || exit 1
printf '{"Replace":{"%s":"%s"}}' "$PWD/cmd/worker/main.go" "$tmp/main.go" > "$tmp/overlay.json"
echo
echo "== Le relais du journal n'est plus démarré"
diff -u cmd/worker/main.go "$tmp/main.go" | grep -E '^[-+]\s' | sed 's/^/   /'
# GOFLAGS, et non -overlay : le test de bout en bout compile lui-même les
# binaires, et la variable passe au go build qu'il lance.
GOFLAGS="-overlay=$tmp/overlay.json" go test -count=1 -json -skip '^TestDemo' ./... > "$tmp/mutant.json" 2>/dev/null
niveaux "$tmp/mutant.json"
jq -r 'select(.Action == "output" and .Package == "'"$module"'/test/e2e") | .Output' "$tmp/mutant.json" \
  | grep -E 'e2e_test.go:[0-9]+: tableau' | sed -E 's/^ +//; s/\$schema:[^ ]+ //; s/(evenements:[0-9]+).*/\1 …]/'
