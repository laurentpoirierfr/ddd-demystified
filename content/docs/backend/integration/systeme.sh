#!/usr/bin/env bash
# Le système des chapitres V.4 et V.5, pour les démonstrations : PostgreSQL
# (une base par contexte), Redpanda (le journal des événements), NATS
# JetStream (les commandes de la saga d'indemnisation), l'API de Contrats
# (avec son relais d'outbox), le worker et l'API de Sinistres ; et, pour le
# chapitre V.5, le simulateur d'Indemnisation (demarrer_indemnisation) ; et,
# pour le chapitre VI.1, le BFF de l'espace assuré (demarrer_bff). À
# sourcer depuis un demo.sh :
#   . "$(dirname "$0")/../../integration/systeme.sh"; demarrer
# Tout ce qui est lancé ici est arrêté à la sortie du script.
set -uo pipefail
RACINE=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)
PG=ddd-v4-postgres
RP=ddd-v4-redpanda
NATS=ddd-v4-nats
PG_PORT=55441
RP_PORT=54241
NATS_PORT=54242
NATS_MONITOR=58222
CONTRATS=http://127.0.0.1:18141
SINISTRES=http://127.0.0.1:18142
WORKER=http://127.0.0.1:18143
INDEMNISATION=http://127.0.0.1:18144
ESPACE=http://127.0.0.1:18145
MENU=http://127.0.0.1:18146
# Partie VII : Keycloak, et un sidecar oauth2-proxy devant Contrats et Sinistres.
KC=ddd-v7-keycloak
KEYCLOAK=http://127.0.0.1:18180
ISSUER=$KEYCLOAK/realms/assurance
SIDECAR_CONTRATS=http://127.0.0.1:18151
SIDECAR_SINISTRES=http://127.0.0.1:18152
OAUTH2_PROXY=quay.io/oauth2-proxy/oauth2-proxy:v7.15.6
# Un IBAN valide, mais dont « la banque » d'Indemnisation dit le compte clos.
COMPTE_CLOS="FR76 3000 4000 0312 3456 7890 143"
BIN=$(mktemp -d)
declare -A PIDS=()

# docker : Docker, ou Podman sans son avertissement d'émulation.
docker() { command docker "$@" 2> >(grep -v "Emulate Docker CLI" >&2); }

# journaux : en cas d'échec, la fin du journal de chaque binaire (sur stderr).
journaux() { for f in "$BIN"/*.log; do echo "--- $f" >&2; tail -n 8 "$f" >&2; done; }

arreter() {
  for p in "${PIDS[@]}"; do kill "$p" 2>/dev/null; done
  wait 2>/dev/null
  docker rm -f "$PG" "$RP" "$NATS" "$KC" $(docker ps -aq --filter name=ddd-v7-sidecar- 2>/dev/null) >/dev/null 2>&1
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

# AUTORISATION : les API de Contrats et de Sinistres contrôlent-elles qui fait
# quoi (chapitre VII.3) ? Faux par défaut : les démonstrations des parties V
# et VI, et celles du chapitre VII.2, n'ont pas d'identité, ou montrent ce qui
# arrive sans contrôle. Celles du chapitre VII.3 posent AUTORISATION=true
# avant demarrer.
AUTORISATION=${AUTORISATION:-false}
# COFFRE=true : les données personnelles sont scellées avec une clé par
# contrat, gardée dans la base coffre (chapitre VII.5). Sans lui, elles
# restent en clair, comme dans les démonstrations des chapitres précédents.
COFFRE=${COFFRE:-false}
# NATS_COMPTES=true : NATS n'accepte que les comptes de Sinistres et
# d'Indemnisation, chacun limité à ses sujets (chapitre VII.6,
# nats-comptes.conf). Sans lui, NATS est ouvert, comme dans les chapitres
# précédents.
NATS_COMPTES=${NATS_COMPTES:-false}
# SIGNATURE=true : Contrats signe ses événements, et Sinistres n'applique
# que ceux dont la signature est bonne (chapitre VII.6). La paire de clés
# est créée au démarrage, par la commande cles de Contrats.
SIGNATURE=${SIGNATURE:-false}
SIGNATURE_CLE_DEMO=
SIGNATURE_PUBLIQUE_DEMO=
NATS_MDP_SINISTRES=demo-sinistres
NATS_MDP_INDEMNISATION=demo-indemnisation
# nats_url COMPTE : l'adresse de NATS pour ce service.
nats_url() {
  if [ "$NATS_COMPTES" = true ]; then
    local mdp="NATS_MDP_${1^^}"
    echo "nats://$1:${!mdp}@127.0.0.1:$NATS_PORT"
  else
    echo "nats://127.0.0.1:$NATS_PORT"
  fi
}
COFFRE_URL_DEMO="postgres://postgres:demo@127.0.0.1:$PG_PORT/coffre?sslmode=disable"

# lancer NOM BINAIRE ADRESSE BASE : démarre un binaire, configuré par
# l'environnement seul (il tourne dans $BIN, où il ne trouve aucun fichier).
lancer() {
  (cd "$BIN" && exec env HTTP_ADDRESS="$3" SERVICE_NAME="$1" AUTORISATION_ENABLED="$AUTORISATION" \
    POSTGRES_URL="postgres://postgres:demo@127.0.0.1:$PG_PORT/$4?sslmode=disable" POSTGRES_AUTO_MIGRATE=true \
    MESSAGING_REDPANDA_BROKERS="127.0.0.1:$RP_PORT" MESSAGING_NATS_URL="$(nats_url sinistres)" \
    SAGA_ECHEANCIER_INTERVAL=1s LOG_FORMAT=json TELEMETRY_ENABLED=false SHUTDOWN_TIMEOUT=2s \
    COFFRE_URL="$([ "$COFFRE" = true ] && echo "$COFFRE_URL_DEMO")" \
    SIGNATURE_CLE="$SIGNATURE_CLE_DEMO" SIGNATURE_CONTRATS="$SIGNATURE_PUBLIQUE_DEMO" \
    "$BIN/$2" >"$BIN/$1.log" 2>&1) &
  PIDS[$1]=$!
}

# arreter_service NOM : arrête un des binaires lancés.
arreter_service() { kill "${PIDS[$1]}" 2>/dev/null; wait "${PIDS[$1]}" 2>/dev/null; unset "PIDS[$1]"; }

demarrer() {
  # Un autre système déjà lancé (make ihm, une autre démonstration) garde ces
  # ports : la démonstration lui parlerait sans le savoir. Refuser.
  local p
  for p in 18141 18142 18143 18144 18145 18146 "$PG_PORT"; do
    if (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null; then
      echo "échec : le port $p est déjà pris (make ihm, ou une autre démonstration, tourne encore ?)" >&2
      return 1
    fi
  done
  docker rm -f "$PG" "$RP" "$NATS" >/dev/null 2>&1
  if [ "$NATS_COMPTES" = true ]; then
    docker run -d --name "$NATS" -p "$NATS_PORT:4222" -p "$NATS_MONITOR:8222" \
      -e NATS_MDP_SINISTRES="$NATS_MDP_SINISTRES" -e NATS_MDP_INDEMNISATION="$NATS_MDP_INDEMNISATION" \
      -v "$RACINE/content/docs/backend/integration/nats-comptes.conf:/etc/nats/comptes.conf:ro,z" \
      docker.io/library/nats:2.12-alpine -c /etc/nats/comptes.conf >/dev/null
  else
    docker run -d --name "$NATS" -p "$NATS_PORT:4222" -p "$NATS_MONITOR:8222" docker.io/library/nats:2.12-alpine -js -m 8222 >/dev/null
  fi
  docker run -d --name "$PG" -e POSTGRES_PASSWORD=demo -p "$PG_PORT:5432" docker.io/library/postgres:18 >/dev/null
  # Un seul port, le même dans le conteneur et sur l'hôte : l'adresse annoncée
  # aux clients vaut pour les services comme pour rpk.
  docker run -d --name "$RP" -p "$RP_PORT:$RP_PORT" docker.io/redpandadata/redpanda:v25.2.4 redpanda start \
    --mode=dev-container --smp=1 --kafka-addr="0.0.0.0:$RP_PORT" --advertise-kafka-addr="127.0.0.1:$RP_PORT" >/dev/null
  if [ "$SIGNATURE" = true ]; then
    (cd "$RACINE/exemples/contrats" && go build -o "$BIN/cles" ./cmd/cles) || exit 1
    local paire
    paire=$("$BIN/cles")
    SIGNATURE_CLE_DEMO=$(sed -n 's/^SIGNATURE_CLE=//p' <<<"$paire")
    SIGNATURE_PUBLIQUE_DEMO=$(sed -n 's/^SIGNATURE_CONTRATS=//p' <<<"$paire")
  fi
  (cd "$RACINE/exemples/contrats" && go build -o "$BIN/contrats-api" ./cmd/api) &&
  (cd "$RACINE/exemples/sinistres" && go build -o "$BIN/sinistres-api" ./cmd/api && go build -o "$BIN/sinistres-worker" ./cmd/worker) || exit 1
  for _ in $(seq 100); do docker exec "$PG" pg_isready -U postgres -q 2>/dev/null && break; sleep 0.2; done
  redpanda_pret
  sleep 1
  sql postgres "CREATE DATABASE contrats" >/dev/null && sql postgres "CREATE DATABASE sinistres" >/dev/null &&
    sql postgres "CREATE DATABASE indemnisation" >/dev/null && sql postgres "CREATE DATABASE coffre" >/dev/null &&
      sql postgres "CREATE DATABASE menu" >/dev/null
  lancer contrats-api contrats-api 127.0.0.1:18141 contrats
  lancer sinistres-worker sinistres-worker 127.0.0.1:18143 sinistres
  pret "$CONTRATS" && pret "$WORKER" || exit 1
  lancer sinistres-api sinistres-api 127.0.0.1:18142 sinistres
  pret "$SINISTRES" || exit 1
}

# demarrer_indemnisation : lance le simulateur d'Indemnisation (chapitre V.5).
demarrer_indemnisation() {
  [ -x "$BIN/indemnisation" ] || (cd "$RACINE/exemples/indemnisation" && go build -o "$BIN/indemnisation" .) || exit 1
  (cd "$BIN" && exec env INDEMNISATION_HTTP=127.0.0.1:18144 INDEMNISATION_NATS_URL="$(nats_url indemnisation)" \
    INDEMNISATION_POSTGRES_URL="postgres://postgres:demo@127.0.0.1:$PG_PORT/indemnisation?sslmode=disable" \
    INDEMNISATION_COMPTES_CLOS="${COMPTE_CLOS// /}" "$BIN/indemnisation" >>"$BIN/indemnisation.log" 2>&1) &
  PIDS[indemnisation]=$!
  pret "$INDEMNISATION" || exit 1
}

# demarrer_bff NOM ADRESSE [VAR=VALEUR…] : lance le BFF de l'espace assuré
# (chapitre VI.1) face à Contrats et Sinistres, avec la table de routage de
# configs/bff.yaml ; les variables en plus la changent.
demarrer_bff() {
  # L'application React est embarquée dans le binaire : la construire d'abord
  # (Node dans un conteneur).
  [ -f "$RACINE/exemples/espace-assure/frontend/dist/index.html" ] ||
    make -s -C "$RACINE/exemples/espace-assure" web >"$BIN/web.log" 2>&1 || { cat "$BIN/web.log" >&2; exit 1; }
  [ -x "$BIN/espace-assure" ] || (cd "$RACINE/exemples/espace-assure" && go build -o "$BIN/espace-assure" ./cmd/bff) || exit 1
  local nom=$1 adresse=$2
  shift 2
  (cd "$BIN" && exec env HTTP_ADDRESS="$adresse" SERVICE_NAME="$nom" LOG_FORMAT=json TELEMETRY_ENABLED=false SHUTDOWN_TIMEOUT=2s \
    ROUTES_CONTRATS_PREFIX=/api/contrats ROUTES_CONTRATS_TARGET="$CONTRATS/v1/contrats" ROUTES_CONTRATS_METHODS=GET \
    ROUTES_SINISTRES_PREFIX=/api/sinistres ROUTES_SINISTRES_TARGET="$SINISTRES/v1/sinistres" \
    "$@" "$BIN/espace-assure" >"$BIN/$nom.log" 2>&1) &
  PIDS[$nom]=$!
  pret "http://$adresse" || exit 1
}

# navigateur SCRIPT.js [ARG…] : lance un script Puppeteer (Chromium sans
# interface, dans le conteneur qui imprime aussi le livre en PDF) sur le
# réseau de la machine, pour piloter l'application servie par le BFF. Le
# dossier du script est monté en lecture seule ; il écrit dans /sortie, qui
# est "$BIN/sortie".
NAVIGATEUR=docker.io/zenika/alpine-chrome:124-with-puppeteer
navigateur() {
  local script=$1
  shift
  mkdir -p "$BIN/sortie" && chmod 777 "$BIN/sortie"
  docker run --rm --network host -e HOME=/tmp \
    -e ESPACE="$ESPACE" -e CONTRATS="$CONTRATS" -e SINISTRES="$SINISTRES" -e KEYCLOAK="$KEYCLOAK" \
    --volume "$(cd "$(dirname "$script")" && pwd):/usr/src/app/demo:ro" \
    --volume "$BIN/sortie:/sortie" \
    "$NAVIGATEUR" node "demo/$(basename "$script")" "$@"
}

# parcours ARGS… : les parcours Playwright de l'application
# (exemples/espace-assure/frontend/e2e), dans l'image officielle de
# Playwright, devant le système démarré. ARGS va à « playwright test ».
PLAYWRIGHT=mcr.microsoft.com/playwright:v1.66.1-noble
parcours() {
  local front=$RACINE/exemples/espace-assure/frontend
  [ -d "$front/node_modules" ] || make -s -C "$RACINE/exemples/espace-assure" web >/dev/null 2>&1
  docker run --rm --network host --user "$(id -u):$(id -g)" -e HOME=/tmp \
    -e ESPACE="$ESPACE" -e SINISTRES="$SINISTRES" \
    --volume "$front:/app" --workdir /app \
    "$PLAYWRIGHT" npx playwright test "$@"
}

# stream NOM : le nombre de messages d'un stream JetStream, lu sur le port de
# supervision de NATS.
stream() {
  curl -s "http://127.0.0.1:$NATS_MONITOR/jsz?streams=true" |
    jq -r --arg s "$1" '[.account_details[].stream_detail[] | select(.name == $s) | .state.messages] | first // 0'
}

# redpanda_pret : attend que Redpanda accepte les clients.
redpanda_pret() { rpk cluster health --exit-when-healthy --watch >/dev/null 2>&1; }

# rpk ARGS… : l'outil en ligne de commande de Redpanda, dans son conteneur.
rpk() { docker exec "$RP" rpk -X "brokers=127.0.0.1:$RP_PORT" "$@"; }

# appel MÉTHODE URL [CORPS] : affiche le code HTTP, et garde le corps dans $CORPS.
appel() {
  local f="$BIN/corps"
  CODE=$(curl -s -o "$f" -w '%{http_code}' -X "$1" -H 'Content-Type: application/json' ${3:+-d "$3"} "$2")
  CORPS=$(cat "$f")
}

# ms : un horodatage en millisecondes, sur l'horloge monotone (le temps
# depuis le démarrage de la machine, au centième de seconde) : un recalage de
# l'horloge murale pendant la mesure ne la fausse pas.
ms() { LC_ALL=C awk '{ printf "%d\n", $1 * 1000 }' /proc/uptime; }

SOUSCRIPTION='{"numero":"H-1042","assure":{"nom":"Claire Martin","courriel":"martin@example.com"},
  "bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01",
  "garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":14000000},
    {"nature":"degat-des-eaux","franchise":{"fixe_centimes":30000},"plafond_centimes":200000},
    {"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":14000000}]}'

# demarrer_keycloak : lance Keycloak (chapitre VII.2) avec le realm
# « assurance » (exemples/securite/keycloak), et attend qu'il publie sa
# configuration OpenID Connect.
demarrer_keycloak() {
  docker rm -f "$KC" >/dev/null 2>&1
  docker run -d --name "$KC" -p 18180:8080 \
    -e KC_BOOTSTRAP_ADMIN_USERNAME=admin -e KC_BOOTSTRAP_ADMIN_PASSWORD=admin \
    --volume "$RACINE/exemples/securite/keycloak:/opt/keycloak/data/import:ro,Z" \
    quay.io/keycloak/keycloak:26.8.4 start-dev --import-realm >/dev/null
  for _ in $(seq 300); do
    [ "$(curl -s -o /dev/null -w '%{http_code}' "$ISSUER/.well-known/openid-configuration")" = 200 ] && return 0
    sleep 0.5
  done
  echo "Keycloak pas prêt" >&2; docker logs "$KC" 2>&1 | tail -n 20 >&2; return 1
}

# sidecar NOM PORT AMONT [AUDIENCE] : lance oauth2-proxy devant un service.
# Il laisse passer une requête dont le jeton Bearer est valide (signature,
# émetteur, expiration, audience : NOM par défaut), transmet l'identité au
# service (X-Forwarded-User, X-Forwarded-Email), et répond 401 ou 403 sinon.
sidecar() {
  local nom=$1 port=$2 amont=$3 client=${4:-$1}
  docker rm -f "ddd-v7-sidecar-$nom" >/dev/null 2>&1
  docker run -d --name "ddd-v7-sidecar-$nom" --network host "$OAUTH2_PROXY" \
    --provider=oidc --oidc-issuer-url="$ISSUER" \
    --client-id="$client" --client-secret="$client-secret-dev" \
    --cookie-secret="$(head -c 32 /dev/urandom | base64 | tr -d '\n' | head -c 32)" --cookie-secure=false \
    --email-domain='*' --http-address="127.0.0.1:$port" --upstream="$amont" \
    --skip-jwt-bearer-tokens=true --bearer-token-login-fallback=false --api-route='^/' \
    --skip-provider-button=true >/dev/null
  for _ in $(seq 100); do
    [ "$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$port/ping")" = 200 ] && return 0
    sleep 0.2
  done
  echo "sidecar $nom pas prêt" >&2; docker logs "ddd-v7-sidecar-$nom" 2>&1 | tail -n 20 >&2; return 1
}

# demarrer_menu : le service du menu (chapitre VII.7), sans sidecar : il est
# le seul à lire le jeton lui-même.
demarrer_menu() {
  (cd "$RACINE/exemples/menu" && go build -o "$BIN/menu" ./cmd/menu) || exit 1
  (cd "$BIN" && exec env HTTP_ADDRESS=127.0.0.1:18146 AUTH_ISSUER="$ISSUER" \
    POSTGRES_URL="postgres://postgres:demo@127.0.0.1:$PG_PORT/menu?sslmode=disable" \
    "$BIN/menu" >"$BIN/menu.log" 2>&1) &
  PIDS[menu]=$!
  for _ in $(seq 100); do
    [ "$(curl -s -o /dev/null -w '%{http_code}' "$MENU/healthz")" = 204 ] && return 0
    sleep 0.2
  done
  echo "menu pas prêt" >&2; tail -n 20 "$BIN/menu.log" >&2; return 1
}

# demarrer_securise [VAR=VALEUR…] : Keycloak, un sidecar devant Contrats et
# devant Sinistres, le service du menu, et le BFF qui connecte l'assuré et
# passe par les sidecars ; VAR=VALEUR va au BFF (AUTH_RECENT=10s).
demarrer_securise() {
  demarrer_keycloak || exit 1
  sidecar contrats 18151 "$CONTRATS" && sidecar sinistres 18152 "$SINISTRES" || exit 1
  demarrer_menu
  demarrer_bff espace-assure 127.0.0.1:18145 \
    ROUTES_CONTRATS_TARGET="$SIDECAR_CONTRATS/v1/contrats" ROUTES_SINISTRES_TARGET="$SIDECAR_SINISTRES/v1/sinistres" \
    ROUTES_MENU_PREFIX=/api/menu ROUTES_MENU_TARGET="$MENU/v1/menu" ROUTES_MENU_METHODS=GET ROUTES_MENU_ANONYMOUS=true \
    AUTH_ENABLED=true AUTH_ISSUER="$ISSUER" AUTH_CLIENT_ID=espace-assure AUTH_CLIENT_SECRET=espace-assure-secret-dev \
    AUTH_REDIRECT_URL="$ESPACE/auth/retour" AUTH_COOKIE_SECURE=false "$@"
}

# en PERSONNE MÉTHODE URL [CORPS] : appelle avec le jeton de la personne
# (vide : sans jeton), comme appel : CODE et CORPS. Les jetons sont gardés
# le temps de la démonstration.
declare -A JETONS
en() {
  local qui=$1 auth=()
  shift
  if [ -n "$qui" ]; then
    [ -n "${JETONS[$qui]:-}" ] || JETONS[$qui]=$(jeton "$qui")
    auth=(-H "Authorization: Bearer ${JETONS[$qui]}")
  fi
  CORPS=$(curl -s -w '\n%{http_code}' "${auth[@]}" -X "$1" -H 'Content-Type: application/json' ${3:+-d "$3"} "$2")
  CODE=${CORPS##*$'\n'}
  CORPS=${CORPS%$'\n'*}
}

# preparer_autorisation : le système du chapitre VII.3. Les services
# contrôlent qui fait quoi ; Indemnisation tourne ; M. Lefebvre,
# gestionnaire, souscrit H-1042 pour Mme Martin et H-2077 pour M. Durand.
preparer_autorisation() {
  AUTORISATION=true
  demarrer || exit 1
  demarrer_indemnisation
  demarrer_securise "$@"
  en lefebvre POST "$SIDECAR_CONTRATS/v1/contrats" "$SOUSCRIPTION"
  [ "$CODE" = 201 ] || { echo "souscription H-1042 : $CODE $CORPS" >&2; exit 1; }
  en lefebvre POST "$SIDECAR_CONTRATS/v1/contrats" "$SOUSCRIPTION_DURAND"
  [ "$CODE" = 201 ] || { echo "souscription H-2077 : $CODE $CORPS" >&2; exit 1; }
  for _ in $(seq 100); do en lefebvre GET "$SIDECAR_SINISTRES/v1/couvertures/H-2077"; [ "$CODE" = 200 ] && break; sleep 0.1; done
  for _ in $(seq 100); do en lefebvre GET "$SIDECAR_SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
}

SOUSCRIPTION_DURAND='{"numero":"H-2077","assure":{"nom":"Paul Durand","courriel":"durand@example.com"},
  "bien":{"adresse":"3 place du Marché, Nantes","valeur_centimes":25000000},"effet":"2026-02-01",
  "garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":12000000},
    {"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":12000000}]}'

# etat_attendu URL ÉTAT : attend que le dossier soit dans cet état (lu par
# M. Lefebvre), au plus 20 s.
etat_attendu() {
  for _ in $(seq 200); do
    en lefebvre GET "$1"
    [ "$(echo "$CORPS" | jq -r .etat)" = "$2" ] && return 0
    sleep 0.1
  done
  echo "état $2 non atteint : $CORPS" >&2; return 1
}

# jeton PERSONNE [CLIENT] [CHAMP] : un jeton, par le flux « mot de passe »
# (mot de passe = identifiant ; réservé aux démonstrations). CLIENT :
# banc-essai par défaut ; CHAMP : access_token par défaut, ou id_token.
jeton() {
  local client=${2:-banc-essai}
  curl -s "$ISSUER/protocol/openid-connect/token" -d grant_type=password -d client_id="$client" \
    -d client_secret="$client-secret-dev" -d username="$1" -d password="$1" -d scope=openid | jq -r ".${3:-access_token}"
}

# revendications JETON : le contenu (payload) d'un JWT, en JSON. Le décoder
# n'est pas le vérifier : la signature n'est pas contrôlée ici.
revendications() {
  local p
  p=$(echo "$1" | cut -d. -f2 | tr '_-' '/+')
  while [ $(( ${#p} % 4 )) -ne 0 ]; do p="$p="; done
  echo "$p" | base64 -d
}

# vu_par_sidecar NOM : ce que le sidecar NOM a vu passer, compté par méthode,
# chemin (numéros de dossier masqués), statut et personne reconnue.
vu_par_sidecar() {
  docker logs "ddd-v7-sidecar-$1" 2>&1 | python3 -c "$(cat <<'PY'
import re, sys, collections
vus = collections.Counter()
ligne = re.compile(r' - (\S+) \[.*?\] \S+ (GET|POST|PUT) \S+ "([^"?]*)[^"]*" HTTP/\S+ ".*?" (\d{3}) ')
for l in sys.stdin:
    m = ligne.search(l)
    if m and m[3] != '/ping':  # la sonde de disponibilité
        qui = 'anonyme' if m[1] == '-' else m[1]
        vus[(m[2], re.sub(r'S-\d+', '{numero}', m[3]), m[4], qui)] += 1
for (methode, chemin, code, qui), n in sorted(vus.items()):
    print(f'  {n} × {methode:4} {chemin:30} {code}  {qui}')
PY
)"
}

# journal_audit CONTEXTE [ARG…] : la commande audit de Contrats ou de
# Sinistres (chapitre VII.4), sur la base du contexte. ARG va à la commande
# (-objet H-1042, -verifier, -ancre FICHIER).
journal_audit() {
  local ctx=$1
  shift
  [ -x "$BIN/audit-$ctx" ] || (cd "$RACINE/exemples/$ctx" && go build -o "$BIN/audit-$ctx" ./cmd/audit) || exit 1
  POSTGRES_URL="postgres://postgres:demo@127.0.0.1:$PG_PORT/$ctx?sslmode=disable" "$BIN/audit-$ctx" "$@"
}

# oubli CONTRAT : efface les données personnelles de l'assuré du contrat, par
# la commande oubli de Contrats (chapitre VII.5).
oubli() {
  [ -x "$BIN/oubli" ] || (cd "$RACINE/exemples/contrats" && go build -o "$BIN/oubli" ./cmd/oubli) || exit 1
  POSTGRES_URL="postgres://postgres:demo@127.0.0.1:$PG_PORT/contrats?sslmode=disable" COFFRE_URL="$COFFRE_URL_DEMO" \
    "$BIN/oubli" -contrat "$1"
}

# nats_box ARG… : la commande nats (nats-box), sur le NATS du système
# (chapitre VII.6). NATS_IDENTITE=utilisateur:mot-de-passe pour s'y
# présenter ; sans elle, anonyme.
NATS_BOX=docker.io/natsio/nats-box:0.18.1
nats_box() {
  local url="nats://${NATS_IDENTITE:+$NATS_IDENTITE@}127.0.0.1:$NATS_PORT"
  docker run --rm --network host "$NATS_BOX" nats -s "$url" "$@"
}
