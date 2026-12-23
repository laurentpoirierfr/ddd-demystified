# Les gestes communs du chapitre VIII.9 (tenir la charge) ; à sourcer.
# shellcheck shell=bash
source "$(dirname "${BASH_SOURCE[0]}")/../evolution/evolution.sh"

# session COMPTE : ouvre une session dans l'espace assuré, comme un
# navigateur (connexion chez Keycloak, retour au BFF), et affiche la valeur
# du cookie de session. Traefik doit être ouvert (ouvrir). Les cookies sont
# suivis à la main : curl ne garde pas un cookie Secure reçu en http sur
# un nom en .localhost, ce que fait un navigateur.
session() {
  local h kc bff l f r
  h=$(mktemp)
  # cookies FICHIER : les « nom=valeur » des Set-Cookie d'une réponse.
  cookies() { sed -n 's/^[Ss]et-[Cc]ookie: \([^;]*\).*/\1/p' "$1" | grep -v '=$' | paste -sd ';' | sed 's/;/; /g'; }
  l=$(curl -s -D "$h" -o /dev/null -w '%{redirect_url}' "$ESPACE/auth/connexion")
  bff=$(cookies "$h")
  f=$(curl -s -D "$h" "$l" | grep -o '<form id="kc-form-login"[^>]*>' | grep -o 'action="[^"]*"' |
    sed 's/^action="//; s/"$//; s/&amp;/\&/g')
  kc=$(cookies "$h")
  r=$(curl -s -o /dev/null -w '%{redirect_url}' -H "Cookie: $kc" --data-urlencode "username=$1" \
    --data-urlencode "password=$1" "$f")
  curl -s -D "$h" -o /dev/null -H "Cookie: $bff" "$r"
  sed -n 's/^[Ss]et-[Cc]ookie: [^=]*espace_session=\([^;]*\).*/\1/p' "$h" | grep -v '^$' | tail -1
  rm -f "$h"
}

# contrats_de_martin N : N contrats de Mme Martin que Sinistres connaît.
contrats_de_martin() {
  comm -12 \
    <("${KA[@]}" exec postgres-0 -c postgres -- psql -U postgres -At -d contrats -c \
      "SELECT numero FROM contrats WHERE assure_courriel = 'martin@example.com'" | sort) \
    <("${KA[@]}" exec postgres-0 -c postgres -- psql -U postgres -At -d sinistres -c \
      "SELECT contrat FROM couvertures" | sort) | shuf -n "$1" --random-source=<(yes) | paste -sd,
}

# preparer_tempete [N] : N sessions de Mme Martin (200 par défaut), comme
# autant d'assurés, et ses contrats, dans un Secret que lit le pod de k6 ;
# le scénario, dans un ConfigMap.
K6=docker.io/grafana/k6:2.4.0
preparer_tempete() {
  local s=() c i
  for i in $(seq "${1:-200}"); do
    s+=("$(session martin)")
    [ -n "${s[-1]}" ] || { echo "pas de session ($i)" >&2; return 1; }
  done
  c=$(contrats_de_martin 50)
  "${KA[@]}" create secret generic tempete --from-literal=SESSIONS="$(IFS=,; echo "${s[*]}")" \
    --from-literal=CONTRATS="$c" --dry-run=client -o yaml | "${KA[@]}" apply -f - >/dev/null
  "${KA[@]}" create configmap tempete --from-file="$(dirname "${BASH_SOURCE[0]}")/declarations.js" \
    --dry-run=client -o yaml | "${KA[@]}" apply -f - >/dev/null
}

# tempete DÉBIT [DURÉE] : k6, dans un pod du cluster, contre Traefik ; le
# résumé de k6 sur la sortie. Un pod dans le cluster, et non sur le poste
# par port-forward : le port-forward serait lui-même le goulot.
tempete() {
  "${KA[@]}" delete pod tempete --ignore-not-found --wait=true >/dev/null
  "${KA[@]}" apply -f - >/dev/null <<YAML
apiVersion: v1
kind: Pod
metadata:
  name: tempete
  labels: {app.kubernetes.io/name: tempete}
spec:
  restartPolicy: Never
  securityContext:
    runAsNonRoot: true
    runAsUser: 12345
    seccompProfile: {type: RuntimeDefault}
  containers:
    - name: k6
      image: $K6
      args: [run, --quiet, --no-color, /scenario/declarations.js]
      env:
        - {name: DEBIT, value: "$1"}
        - {name: DUREE, value: "${2:-30s}"}
        - {name: CIBLE, value: "http://traefik.traefik.svc:18200"}
        - {name: ORIGINE, value: "$ESPACE"}
      envFrom:
        - secretRef: {name: tempete}
      volumeMounts:
        - {name: scenario, mountPath: /scenario}
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities: {drop: [ALL]}
  volumes:
    - name: scenario
      configMap: {name: tempete}
YAML
  "${KA[@]}" wait --for=jsonpath='{.status.phase}'=Succeeded pod/tempete --timeout=600s >/dev/null ||
    { "${KA[@]}" logs pod/tempete | tail -5 >&2; return 1; }
  "${KA[@]}" logs pod/tempete
}

# schema_sinistres : la version du schéma de Sinistres.
schema_sinistres() { "${KA[@]}" exec postgres-0 -c postgres -- psql -U postgres -At -d sinistres -c "SELECT version FROM schema_migrations"; }

# sinistres_avec_chaine VERSION : Sinistres en 1.1.0 (la tête de la chaîne
# verrouillée par chaque geste) ou en 1.2.0 (le scellement par lots). Pour
# revenir à 1.1.0, la migration 6 est défaite à la main, une fois les
# entrées en attente scellées : la 1.1.0 refuse un schéma qu'elle ne
# connaît pas (chapitre VIII.7).
sinistres_avec_chaine() {
  if [ "$1" = 1.1.0 ] && [ "$(schema_sinistres)" = 6 ]; then
    for _ in $(seq 60); do
      [ "$("${KA[@]}" exec postgres-0 -c postgres -- psql -U postgres -At -d sinistres -c \
        "SELECT count(*) FROM audit_attente")" = 0 ] && break
      sleep 1
    done
    "${KA[@]}" exec postgres-0 -c postgres -- psql -U postgres -At -q -d sinistres -c \
      "DROP TABLE audit_attente; UPDATE schema_migrations SET version = 5, dirty = false" >/dev/null
  fi
  contexte sinistres "$1"
}

# pods_api N : le nombre de pods de l'API Sinistres, fixé à la main.
pods_api() {
  "${KA[@]}" scale deploy/sinistres-api --replicas="$1" >/dev/null &&
    "${KA[@]}" rollout status deploy/sinistres-api --timeout=300s >/dev/null && calme sinistres-api
}

# attentes : ce qu'attendent les connexions de Sinistres, à cet instant.
attentes() {
  "${KA[@]}" exec postgres-0 -c postgres -- psql -U postgres -At -F ' ' -d sinistres -c "
    SELECT count(*), coalesce(wait_event_type || ':' || wait_event, 'au travail'),
           coalesce(substring(query FROM 'name: (\w+)'), left(query, 30))
    FROM pg_stat_activity WHERE datname = 'sinistres' AND state = 'active' AND pid <> pg_backend_pid()
    GROUP BY 2, 3 ORDER BY 1 DESC LIMIT 3"
}

# en_attente : les entrées du journal d'audit pas encore scellées.
en_attente() { "${KA[@]}" exec postgres-0 -c postgres -- psql -U postgres -At -d sinistres -c "SELECT count(*) FROM audit_attente"; }

# connexions : les connexions ouvertes à PostgreSQL, et le plafond.
connexions() {
  "${KA[@]}" exec postgres-0 -c postgres -- psql -U postgres -At -c \
    "SELECT count(*) || ' sur ' || current_setting('max_connections') FROM pg_stat_activity WHERE backend_type = 'client backend'"
}

# suivre SECONDES : toutes les 15 s, les pods que les autoscalers de
# Sinistres et du BFF demandent, et l'usage du processeur qu'ils voient.
suivre() {
  local t=0 h='{.status.desiredReplicas} pods ({.status.currentMetrics[0].resource.current.averageUtilization} %)'
  while [ "$t" -le "$1" ]; do
    ligne "à $t s" "Sinistres $("${KA[@]}" get hpa sinistres-api -o jsonpath="$h"), BFF $("${KA[@]}" get hpa espace-assure -o jsonpath="$h" 2>/dev/null || echo "2 pods, fixe"), connexions $(connexions)"
    sleep 15
    t=$((t + 15))
  done
}

# sans_autoscaler : les deux autoscalers retirés, 2 pods de chaque.
sans_autoscaler() {
  "${KA[@]}" delete hpa sinistres-api espace-assure --ignore-not-found >/dev/null
  pods_api 2 && "${KA[@]}" scale deploy/espace-assure --replicas=2 >/dev/null &&
    "${KA[@]}" rollout status deploy/espace-assure --timeout=300s >/dev/null && calme espace-assure
}

# bff_comme_avant : le BFF sans autoscaler, 2 pods, 128 Mio (avant VIII.9).
bff_comme_avant() {
  "${KA[@]}" delete hpa espace-assure --ignore-not-found >/dev/null
  "${KA[@]}" scale deploy/espace-assure --replicas=2 >/dev/null
  "${KA[@]}" set resources deploy/espace-assure -c bff --limits=memory=128Mi >/dev/null
  "${KA[@]}" rollout status deploy/espace-assure --timeout=300s >/dev/null && calme espace-assure
}

# redemarrages_bff : les redémarrages des conteneurs du BFF, et pourquoi.
redemarrages_bff() {
  "${KA[@]}" get pods -l app.kubernetes.io/name=espace-assure -o json | jq -r '
    [.items[].status.containerStatuses[] | select(.name == "bff")] |
    "\(map(.restartCount) | add) (\([.[].lastState.terminated.reason // empty] | unique | join(", ") | if . == "" then "aucun" else . end))"'
}

# sans_limites : la route des API de l'espace assuré sans les limites à
# l'entrée (elles sont l'objet de la page VIII.9.3).
sans_limites() {
  "${KA[@]}" delete ingress espace-api --ignore-not-found >/dev/null
  sleep 10   # le temps que Traefik retire la route
}

# sans_pooleur : l'API Sinistres en direct sur PostgreSQL, sans PgBouncer
# (avant VIII.9).
sans_pooleur() {
  "${KA[@]}" set env deploy/sinistres-api -c api POSTGRES_URL- >/dev/null
  "${KA[@]}" rollout status deploy/sinistres-api --timeout=300s >/dev/null && calme sinistres-api
}

# repos : 2 pods prêts de l'API Sinistres et du BFF, aucun qui s'arrête, et
# des autoscalers qui n'en demandent pas plus.
repos() {
  local d h
  for _ in $(seq 300); do
    d=$("${KA[@]}" get deploy sinistres-api espace-assure -o jsonpath='{range .items[*]}{.status.readyReplicas}/{.spec.replicas} {end}')
    h=$("${KA[@]}" get hpa -o jsonpath='{range .items[*]}{.status.desiredReplicas} {end}' 2>/dev/null)
    [ "$d" = "2/2 2/2 " ] && [[ "$h" =~ ^(2 )*$ ]] && calme sinistres-api && calme espace-assure && return 0
    sleep 2
  done
  echo "pas de repos : $d / $h" >&2
  return 1
}

# etape QUOI : le système de l'étape, au repos. QUOI : sinistres (seul
# Sinistres a un autoscaler, le BFF et la base comme avant), bff (les deux
# autoscalers, la base comme avant), tout (avec PgBouncer).
etape() {
  sans_autoscaler || return 1
  installer >/dev/null || return 1
  sans_limites
  case $1 in
    sinistres) bff_comme_avant && sans_pooleur ;;
    bff) sans_pooleur ;;
  esac || return 1
  repos
}

# limites_actives MIDDLEWARES : les middlewares de la route des API de
# l'espace assuré (séparés par des virgules, sans le préfixe), ou rien.
limites_actives() {
  local m=() x
  for x in ${1//,/ }; do m+=("assurance-$x@kubernetescrd"); done
  "${KA[@]}" annotate ingress espace-api --overwrite \
    "traefik.ingress.kubernetes.io/router.middlewares=$(IFS=,; echo "${m[*]}")" >/dev/null
  sleep 10   # le temps que Traefik prenne la nouvelle route
}

# evincer POD : demande l'éviction du pod, comme kubectl drain ; affiche
# « accordée » ou la raison du refus.
evincer() {
  local r
  if r=$("${KA[@]}" create --raw "/api/v1/namespaces/assurance/pods/$1/eviction" -f - 2>&1 <<JSON
{"apiVersion": "policy/v1", "kind": "Eviction", "metadata": {"name": "$1", "namespace": "assurance"}}
JSON
  ); then echo accordée; else sed -n 's/.*\(Cannot evict[^.]*\).*/refusée : \1/p' <<<"$r"; fi
}

# refus_postgres : les connexions que PostgreSQL a refusées depuis le
# début de l'étape, faute de place, selon les journaux de l'API Sinistres.
refus_postgres() {
  local n=0 p
  for p in $("${KA[@]}" get pods -l app.kubernetes.io/name=sinistres-api -o name); do
    n=$((n + $("${KA[@]}" logs "$p" -c api --since=150s 2>/dev/null | grep -c 'too many clients\|reserved for')))
  done
  echo "$n"
}
