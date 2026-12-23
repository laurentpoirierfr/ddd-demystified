#!/usr/bin/env bash
# VIII.10.3 : le jeton vérifié par le maillage. Un waypoint devant l'API
# Sinistres, joint par un second Service, à côté du sidecar oauth2-proxy :
# les mêmes appels, par les deux chemins. Puis ce que coûte chacun.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../maillage.sh"
installer >/dev/null || exit 1
trap '"${KA[@]}" delete pod client --ignore-not-found --now >/dev/null; "$ISTIO/maillage.sh" "$CONTEXTE" sortir' EXIT

maillage entrer || exit 1
# (kubectl avertit qu'une règle DENY sur des attributs HTTP refuse aussi le
# TCP brut : derrière le waypoint, tout est HTTP.)
"${K[@]}" apply -f "$ISTIO/waypoint.yaml" >/dev/null 2>&1
"${KA[@]}" wait --for=condition=Programmed gateway/waypoint --timeout=180s >/dev/null || exit 1
"${KA[@]}" rollout status deploy/waypoint --timeout=180s >/dev/null || exit 1
stable || exit 1

# Le client joue le BFF : il en a le compte de service, donc l'identité.
"${KA[@]}" run client --restart=Never --quiet --image="$CURL" --overrides='{"spec": {
  "serviceAccountName": "espace-assure",
  "securityContext": {"runAsNonRoot": true, "runAsUser": 100, "seccompProfile": {"type": "RuntimeDefault"}},
  "containers": [{"name": "client", "image": "'"$CURL"'", "command": ["sleep", "3600"],
    "securityContext": {"allowPrivilegeEscalation": false, "capabilities": {"drop": ["ALL"]}}}]}}' >/dev/null
"${KA[@]}" wait --for=condition=Ready pod/client --timeout=120s >/dev/null || exit 1

ouvrir >/dev/null || exit 1
MARTIN=$(jeton martin)
LEFEBVRE=$(jeton lefebvre)
fermer
FALSIFIE="${MARTIN%.*}.AAAA"
psql_sinistres() { "${KA[@]}" exec postgres-0 -c postgres -- psql -U postgres -d sinistres -Atc "$1"; }
SIEN=$(psql_sinistres "SELECT numero FROM sinistres WHERE contrat = 'H-1042' ORDER BY numero LIMIT 1")
AUTRE=$(psql_sinistres "SELECT numero FROM sinistres WHERE contrat = 'H-3001' ORDER BY numero LIMIT 1")
ligne "un sinistre de Mme Martin" "$SIEN"
ligne "un sinistre d'un autre assuré" "$AUTRE"

# appel CHEMIN [OPTIONS curl…] CHEMIN_URL : le code et le début de la
# réponse. CHEMIN : sidecar (le Service sinistres-api, oauth2-proxy) ou
# waypoint (le Service sinistres-maillage).
appel_par() {
  local hote r
  case $1 in sidecar) hote=sinistres-api ;; waypoint) hote=sinistres-maillage ;; esac
  shift
  r=$("${KA[@]}" exec client -- curl -s -w '\n%{http_code}' "${@:1:$#-1}" "http://$hote${!#}")
  printf '%s %s' "${r##*$'\n'}" "$(head -1 <<<"${r%$'\n'*}" | jq -r '.detail // .etat // empty' 2>/dev/null || head -c 60 <<<"${r%$'\n'*}")"
}
deux() {
  local libelle=$1; shift
  ligne "$libelle" "sidecar $(appel_par sidecar "$@") | waypoint $(appel_par waypoint "$@")"
}

echo
echo "== Les mêmes appels, par le sidecar et par le waypoint"
deux "sans jeton" "/v1/sinistres/$SIEN"
deux "de faux en-têtes, sans jeton" -H 'X-Forwarded-User: intrus' -H 'X-Forwarded-Groups: gestionnaire' "/v1/sinistres/$AUTRE"
deux "un jeton falsifié" -H "Authorization: Bearer $FALSIFIE" "/v1/sinistres/$SIEN"
deux "Mme Martin, son sinistre" -H "Authorization: Bearer $MARTIN" "/v1/sinistres/$SIEN"
deux "Mme Lefebvre, gestionnaire" -H "Authorization: Bearer $LEFEBVRE" "/v1/sinistres/$AUTRE"
deux "Mme Martin, faux groupe en plus" -H "Authorization: Bearer $MARTIN" -H 'X-Forwarded-Groups: gestionnaire' "/v1/sinistres/$AUTRE"
deux "Mme Martin expertise son sinistre" -X POST -H "Authorization: Bearer $MARTIN" -H 'Content-Type: application/json' \
  -d '{"dommages_centimes":100000000}' "/v1/sinistres/$SIEN/expertise"
# claims JETON : la charge utile du jeton (base64url, sans remplissage).
claims() {
  local p
  p=$(cut -d. -f2 <<<"$1" | tr '_-' '/+')
  while (( ${#p} % 4 )); do p+="="; done
  base64 -d <<<"$p" | jq -c '{sub, email, groups}'
}
ligne "les claims du jeton de Mme Martin" "$(claims "$MARTIN")"

echo
echo "== Ce que coûte chacun, au repos (metrics-server)"
sleep 60
memoire() { awk '{gsub("Mi","",$4); s+=$4; n++} END {printf "%d Mio, %d conteneur(s)\n", s, n}'; }
ligne "oauth2-proxy, dans chaque pod" "$("${KA[@]}" top pods --containers --no-headers | awk '$2 == "oauth2-proxy"' | memoire)"
ligne "ztunnel, un par nœud" "$("${K[@]}" -n istio-system top pods --containers --no-headers | awk '$2 == "istio-proxy" && $1 ~ /^ztunnel/' | memoire)"
ligne "le waypoint" "$("${KA[@]}" top pods --containers --no-headers | awk '$1 ~ /^waypoint/' | memoire)"
ligne "istiod, le plan de contrôle" "$("${K[@]}" -n istio-system top pods --containers --no-headers | awk '$1 ~ /^istiod/' | memoire)"
ligne "le plugin CNI, un par nœud" "$("${K[@]}" -n istio-system top pods --containers --no-headers | awk '$1 ~ /^istio-cni/' | memoire)"
