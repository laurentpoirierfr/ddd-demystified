# Les gestes communs du chapitre VIII.7 (faire évoluer le domaine) ; à
# sourcer. Deux versions du système sont dans le cluster : 1.0.0 (celle du
# chapitre VIII.6) et 1.1.0 (la garantie dommages électriques, la vétusté).
# shellcheck shell=bash
source "$(dirname "${BASH_SOURCE[0]}")/../cluster.sh"
ANCIENNE=1.0.0
NOUVELLE=1.1.0
# La version 1.0.0 est celle de la version v0.45.0 du livre : construite
# depuis ce tag si minikube ne l'a plus.
TAG_ANCIENNE=v0.45.0

# images_presentes : les deux versions des images de Contrats et Sinistres
# dans minikube.
images_presentes() {
  local n v src
  for v in "$ANCIENNE" "$NOUVELLE"; do
    for n in contrats-api contrats-worker sinistres-api sinistres-worker; do
      minikube -p "$PROFIL" image ls 2>/dev/null | grep -qx "$REGISTRE/$n:$v" && continue
      src=$RACINE
      if [ "$v" = "$ANCIENNE" ]; then
        src=$(mktemp -d) && git -C "$RACINE" worktree add -q --detach "$src" "$TAG_ANCIENNE"
      fi
      (RACINE=$src VERSION=$v; construire "$n" && charger "$n") || return 1
      [ "$src" != "$RACINE" ] && git -C "$RACINE" worktree remove --force "$src"
    done
  done
}

# passer DÉPLOIEMENT VERSION : change l'image de tous les conteneurs du livre
# (l'initialisation « migrer » comprise), puis attend la fin du déploiement
# progressif. Renvoie 1 s'il n'aboutit pas en ATTENTE secondes (300).
passer() {
  local args
  args=$("${KA[@]}" get deploy "$1" -o json | jq -r --arg v "$2" '[.spec.template.spec.initContainers[]?,
    .spec.template.spec.containers[] | select(.image | startswith("localhost/ddd/")) |
    "\(.name)=\(.image | sub(":[^:]*$"; ""))\(":" + $v)"] | join(" ")')
  # shellcheck disable=SC2086
  "${KA[@]}" set image "deploy/$1" $args >/dev/null
  "${KA[@]}" rollout status "deploy/$1" --timeout="${ATTENTE:-300}s" >/dev/null 2>&1 && calme "$1"
}

# calme DÉPLOIEMENT : attend que les pods remplacés aient fini de s'arrêter.
# rollout status rend la main dès que les nouveaux pods sont prêts ; les
# anciens s'arrêtent encore, et une mesure lancée tout de suite compterait
# leurs échecs.
calme() {
  for _ in $(seq 120); do
    [ "$("${KA[@]}" get pods -l "app.kubernetes.io/name=$1" -o json |
      jq '[.items[] | select(.metadata.deletionTimestamp)] | length')" = 0 ] && return 0
    sleep 1
  done
  return 1
}

# contexte NOM VERSION : l'API et le worker d'un contexte (contrats,
# sinistres) dans cette version.
contexte() { passer "$1-api" "$2" && passer "$1-worker" "$2"; }

# version_de DÉPLOIEMENT : la version de son conteneur principal.
version_de() { "${KA[@]}" get deploy "$1" -o jsonpath='{.spec.template.spec.containers[-1].image}' | sed 's/.*://'; }

# schema_contrats : la version du schéma de Contrats (golang-migrate).
schema_contrats() { "${KA[@]}" exec postgres-0 -- psql -U postgres -At -d contrats -c "SELECT version FROM schema_migrations" 2>/dev/null; }

# schema_ancien : ramène le schéma de Contrats à la version 3, celle de la
# version 1.0.0 (sans la vétusté), pour rejouer une démonstration.
schema_ancien() {
  "${KA[@]}" exec postgres-0 -- psql -U postgres -At -d contrats -q -c \
    "ALTER TABLE garanties DROP COLUMN IF EXISTS vetuste_pourcent; UPDATE schema_migrations SET version = 3, dirty = false" >/dev/null 2>&1
}

# depart : le système dans la version 1.0.0, schéma compris.
depart() {
  images_presentes || return 1
  schema_ancien
  contexte contrats "$ANCIENNE" && contexte sinistres "$ANCIENNE"
}

# Sinistres, comme un gestionnaire ou un expert : par port-forward, l'identité
# posée à la main (ces rôles n'ont pas d'écran dans le livre).
PFS=
sinistres_ouvrir() {
  "${KA[@]}" port-forward deploy/sinistres-api 18301:8080 >/dev/null 2>&1 &
  PFS=$!
  for _ in $(seq 100); do curl -s -o /dev/null http://127.0.0.1:18301/health/live && return 0; sleep 0.1; done
  return 1
}
sinistres_fermer() { [ -n "$PFS" ] && kill "$PFS" 2>/dev/null; PFS=; }
# en COURRIEL GROUPE MÉTHODE CHEMIN [CORPS] : CODE et CORPS de la réponse.
en() {
  local u=${1%@*} g=$2
  CORPS=$(curl -s -w '\n%{http_code}' -X "$3" -H "X-Forwarded-User: $u" -H "X-Forwarded-Preferred-Username: $u" \
    -H "X-Forwarded-Email: $1" -H "X-Forwarded-Groups: $g" -H 'Content-Type: application/json' \
    -H "Idempotency-Key: demo-$(date +%s%N)" \
    ${5:+-d "$5"} "http://127.0.0.1:18301$4")
  CODE=${CORPS##*$'\n'}
  CORPS=${CORPS%$'\n'*}
}

# couverture NUMÉRO : Sinistres connaît-il le contrat ? (« oui » ou « non »,
# après dix secondes d'attente).
couverture() {
  local n
  for _ in $(seq 50); do
    n=$("${KA[@]}" exec postgres-0 -- psql -U postgres -At -d sinistres -c "SELECT count(*) FROM couvertures WHERE contrat = '$1'" 2>/dev/null)
    [ "$n" = 1 ] && { echo oui; return; }
    sleep 0.2
  done
  echo non
}

# numero : un numéro de contrat neuf, pour que la démonstration se rejoue.
numero() { echo "H-$(date +%s%N | cut -c6-13)"; }

# souscription NUMÉRO GARANTIES : le corps d'une souscription.
souscription() {
  printf '{"numero":"%s","assure":{"nom":"Claire Martin","courriel":"martin@example.com"},"bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01","garanties":[%s]}' "$1" "$2"
}
INCENDIE='{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":14000000}'
CATNAT='{"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":14000000}'
ELECTRIQUES='{"nature":"dommages-electriques","franchise":{"fixe_centimes":15000},"plafond_centimes":500000,"vetuste_pourcent":30}'

# erreur : le détail d'une réponse d'erreur (RFC 9457), en une ligne.
erreur() { jq -r '[.detail // .title, (.errors[]? | .message + (if .location then " (" + .location + ")" else "" end))] | map(select(.)) | join(" : ")' <<<"$CORPS" | cut -c1-110; }

# rpk_admin COMMANDE : rpk dans le pod du broker, avec le compte
# d'administration (lecture du journal et des DLQ).
rpk_admin() {
  local p
  p=$(sed -n 's/^MDP_ADMIN=//p' "$MANIFESTES/overlays/minikube/secrets/redpanda-comptes.env")
  "${KA[@]}" exec -i redpanda-0 -c redpanda -- env P="$p" timeout 30 \
    sh -c "$1 -X brokers=localhost:9092 -X user=admin -X pass=\$P -X sasl.mechanism=SCRAM-SHA-256" 2>/dev/null
}

# types TOPIC : les types d'événements du topic, du début à la fin, comptés.
types() {
  rpk_admin "rpk topic consume $1 -o :end -f json" |
    jq -r '.headers[]? | select(.key == "ce_type") | .value' | sort | uniq -c | awk '{print $2 "|" $1}'
}

# rejouer DLQ TOPIC [CLÉ] : republie dans TOPIC les messages de la DLQ, avec leur
# clé, leurs données et leurs en-têtes CloudEvents (signature comprise),
# sans les en-têtes ajoutés par la DLQ. Les consommateurs qui les avaient
# déjà traités les écartent par leur boîte de réception (ce_id).
rejouer() {
  local m cle hs n=0
  while read -r m; do
    cle=$(jq -r .key <<<"$m")
    [ -n "${3:-}" ] && [ "$cle" != "$3" ] && continue
    hs=$(jq -r '[.headers[] | select(.key | test("^(ce_.*|content-type|traceparent|_watermill_message_uuid)$")) |
      "-H " + ((.key + ":" + .value) | @sh)] | join(" ")' <<<"$m")
    # rpk lit une valeur par ligne : la fin de ligne est nécessaire.
    jq -r .value <<<"$m" | rpk_admin "rpk topic produce $2 -k '$cle' $hs" | grep -q '^Produced to' && n=$((n + 1))
  done < <(rpk_admin "rpk topic consume $1 -o :end -f json" | jq -c .)
  echo "$n"
}

# charge_debut URL JETON / charge_fin : quatre boucles d'appels GET sur URL,
# par Traefik, le temps d'un changement ; charge_fin les arrête et compte
# les réponses par code (« CODE|nombre »).
# Les boucles s'arrêtent d'elles-mêmes, après leur appel en cours : les tuer
# compterait des appels interrompus par la mesure elle-même.
CHARGE=
PIDS=()
charge_debut() {
  CHARGE=$(mktemp)
  PIDS=()
  for _ in 1 2 3 4; do
    (while [ ! -e "$CHARGE.fin" ]; do
      curl -s -o /dev/null -m 5 -w '%{http_code}\n' -H "Authorization: Bearer $2" "$1"
    done >>"$CHARGE") &
    PIDS+=($!)
  done
  sleep 2
}
charge_fin() {
  sleep 2
  touch "$CHARGE.fin"
  wait "${PIDS[@]}" 2>/dev/null
  sort "$CHARGE" | uniq -c | awk '{print $2 "|" $1}'
  rm -f "$CHARGE" "$CHARGE.fin"
}

# sous_charge URL COMMANDE… : lance la charge sur URL, exécute la commande,
# puis compte les réponses.
sous_charge() {
  local url=$1 jeton
  shift
  jeton=$(jeton lefebvre)
  charge_debut "$url" "$jeton"
  "$@"
  charge_fin
}
redemarrer() {
  "${KA[@]}" rollout restart "deploy/$1" >/dev/null &&
    "${KA[@]}" rollout status "deploy/$1" --timeout=240s >/dev/null && calme "$1"
}

# sql_contrats SQL : une requête sur la base de Contrats, par le compte
# d'administration de l'instance.
sql_contrats() { "${KA[@]}" exec postgres-0 -- psql -U postgres -At -q -d contrats -c "$1" 2>&1; }

# renommer_le_temps_de SECONDES : renomme la colonne plafond, attend, puis
# la remet : ce que vit la version qui tourne quand une migration
# destructive passe avant elle.
renommer_le_temps_de() {
  sql_contrats "ALTER TABLE garanties RENAME COLUMN plafond TO plafond_par_sinistre" >/dev/null
  sleep "$1"
  sql_contrats "ALTER TABLE garanties RENAME COLUMN plafond_par_sinistre TO plafond" >/dev/null
}

# ancien_pod : un pod de l'API Contrats en version 1.0.0 à côté de ceux de
# la 1.1.0, comme au milieu d'un déploiement progressif. Il reprend le
# gabarit du déploiement (comptes, réseau), sans le sidecar ni les
# migrations : le schéma est déjà en version 4. Il ne porte pas l'étiquette
# du Service : seuls les appels de la démonstration lui parviennent.
ancien_pod() {
  "${KA[@]}" delete pod contrats-api-ancienne --ignore-not-found --wait=true >/dev/null
  "${KA[@]}" get deploy contrats-api -o json | jq --arg img "$REGISTRE/contrats-api:$ANCIENNE" '{
    apiVersion: "v1", kind: "Pod",
    metadata: {name: "contrats-api-ancienne", labels: (.spec.template.metadata.labels + {"evolution": "ancienne"})},
    spec: (.spec.template.spec | del(.initContainers) | .volumes = [] |
      .containers = [.containers[] | select(.name == "api") | .image = $img | del(.lifecycle)])}' |
    "${KA[@]}" apply -f - >/dev/null
  "${KA[@]}" wait --for=condition=Ready pod/contrats-api-ancienne --timeout=120s >/dev/null
}

# appel_pod POD MÉTHODE CHEMIN [CORPS] : un appel direct à l'API d'un pod
# (port-forward), en gestionnaire, l'identité posée à la main.
appel_pod() {
  local pf
  "${KA[@]}" port-forward "pod/$1" 18401:8080 >/dev/null 2>&1 &
  pf=$!
  for _ in $(seq 50); do curl -s -o /dev/null http://127.0.0.1:18401/health/live && break; sleep 0.1; done
  CORPS=$(curl -s -w '\n%{http_code}' -X "$2" -H 'X-Forwarded-User: lefebvre' -H 'X-Forwarded-Preferred-Username: lefebvre' \
    -H 'X-Forwarded-Email: lefebvre@assurance.example' -H 'X-Forwarded-Groups: gestionnaire' \
    -H 'Content-Type: application/json' ${4:+-d "$4"} "http://127.0.0.1:18401$3")
  kill "$pf" 2>/dev/null; wait "$pf" 2>/dev/null
  CODE=${CORPS##*$'\n'}
  CORPS=${CORPS%$'\n'*}
}

# dlq DLQ CLÉ : les messages morts d'un contrat, « type|raison ».
dlq() {
  rpk_admin "rpk topic consume $1 -o :end -f json" | jq -r --arg k "$2" 'select(.key == $k) |
    (.headers | map({(.key): .value}) | add) | "\(.ce_type)|\(.reason_poisoned | sub("^dead letter: permanent failure: "; ""))"'
}

# types_de TOPIC CLÉ : les types des événements d'un contrat, dans l'ordre.
types_de() {
  rpk_admin "rpk topic consume $1 -o :end -f json" | jq -r --arg k "$2" 'select(.key == $k) | .headers[] | select(.key == "ce_type") | .value'
}

# vetuste_sinistres NUMÉRO NATURE / vetuste_contrats NUMÉRO NATURE : la
# vétusté d'une garantie, telle que chaque contexte la garde.
vetuste_sinistres() {
  "${KA[@]}" exec postgres-0 -- psql -U postgres -At -d sinistres -c "SELECT coalesce(g->>'vetuste_pourcent', '0')
    FROM couvertures, jsonb_array_elements(document->'garanties') g WHERE contrat = '$1' AND g->>'nature' = '$2'" 2>/dev/null
}
vetuste_contrats() { sql_contrats "SELECT vetuste_pourcent FROM garanties WHERE numero = '$1' AND nature = '$2'"; }

# declaration NUMÉRO NATURE : le corps d'une déclaration de l'assurée.
declaration() {
  printf '{"contrat":"%s","nature":"%s","survenu_le":"2026-03-14","iban":"FR76 3000 6000 0112 3456 7890 189"}' "$1" "$2"
}

# refus : les erreurs de validation d'une réponse 422, « champ : message ».
refus() { jq -r '.errors[]? | "\(.location) : \(.message)"' <<<"$CORPS" | sed 's/expected value to be one of/valeur hors de la liste/'; }
