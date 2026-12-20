#!/usr/bin/env bash
# Chapitre VI.2.3 : déclarer une fois. La même déclaration envoyée deux fois,
# avec curl puis dans un vrai navigateur (Puppeteer), sans clé d'idempotence
# puis avec (système des chapitres V.4 à VI.1).
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
demarrer || exit 1
demarrer_bff espace-assure 127.0.0.1:18145
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
DECL='{"nature":"degat-des-eaux","survenu_le":"2026-04-01","iban":"FR76 3000 6000 0112 3456 7890 189"}'

# declarer [CLE] [CORPS] : POST au BFF ; affiche le code, le dossier, et
# l'en-tête Idempotent-Replayed s'il y est.
declarer() {
  local cle=${1:-} corps=${2:-$DECL}
  local args=(-s -D "$BIN/entetes" -o "$BIN/corps" -w '%{http_code}' -X POST "$ESPACE/api/espace/H-1042/sinistres" -H 'Content-Type: application/json' --data "$corps")
  [ -n "$cle" ] && args+=(-H "Idempotency-Key: $cle")
  local code
  code=$(curl "${args[@]}")
  printf '%s %s%s\n' "$code" "$(jq -r '.numero // .detail' "$BIN/corps")" \
    "$(grep -i '^idempotent-replayed' "$BIN/entetes" | tr -d '\r' | sed 's/^/  /')"
}
dossiers() { curl -s "$SINISTRES/v1/sinistres?contrat=H-1042" | jq -r '[.items[].numero] | "\(length) : \(join(" "))"'; }

echo "== Avec curl, la même déclaration deux fois, sans clé"
echo "  1er envoi : $(declarer)"
echo "  2e envoi  : $(declarer)"
echo "  dossiers de H-1042 : $(dossiers)"

echo
echo "== Avec curl, sous la clé 0b6c1d2e-5f7a-4b8c-9d0e-1f2a3b4c5d6e"
K1=0b6c1d2e-5f7a-4b8c-9d0e-1f2a3b4c5d6e
echo "  1er envoi : $(declarer $K1)"
echo "  2e envoi  : $(declarer $K1)"
echo "  la même clé, survenu le 2 avril : $(declarer $K1 "${DECL/2026-04-01/2026-04-02}")"
echo "  dossiers de H-1042 : $(dossiers)"

echo
echo "== Avec curl, cinq envois simultanés sous la clé 7e8f9a0b-1c2d-4e3f-8a4b-5c6d7e8f9a0b"
K2=7e8f9a0b-1c2d-4e3f-8a4b-5c6d7e8f9a0b
D2=${DECL/2026-04-01/2026-04-03}
pids=()
for i in 1 2 3 4 5; do
  curl -s -D "$BIN/h$i" -X POST "$ESPACE/api/espace/H-1042/sinistres" -H 'Content-Type: application/json' \
    -H "Idempotency-Key: $K2" --data "$D2" > "$BIN/r$i" &
  pids+=($!)
done
wait "${pids[@]}"
echo "  les cinq réponses : $(for i in 1 2 3 4 5; do jq -r .numero "$BIN/r$i"; done | paste -sd' ')"
echo "  dont rejouées : $(cat "$BIN"/h[1-5] | grep -ci '^idempotent-replayed: true')"
echo "  dossiers de H-1042 : $(dossiers)"
echo "  numéros tirés par Sinistres : $(sql sinistres "SELECT last_value FROM sinistres_numero")"

echo
navigateur "$(dirname "$0")/une-fois.js"
echo
echo "  dossiers de H-1042 : $(dossiers)"

# Les envois simultanés ci-dessus arrivent l'un après l'autre : Sinistres
# valide le premier en quelques millisecondes. Le test TestCleConcurrente
# provoque le cas vraiment simultané, sur PostgreSQL (Testcontainers).
echo
echo "== Sur PostgreSQL, un second envoi qui n'a pas encore vu la clé (go test -run TestCleConcurrente)"
(
  if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
    export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock" TESTCONTAINERS_RYUK_DISABLED=true
  fi
  cd "$RACINE/exemples/sinistres" && go test -count=1 -run TestCleConcurrente -v ./internal/adapters/postgres/ 2>&1 |
    grep -E 'idempotence_test.go|^--- ' | sed -E 's/^ *idempotence_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)$//; s/^--- /  /'
)
