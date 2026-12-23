# Outils des démonstrations du chapitre VIII.10 (à sourcer) : le maillage
# Istio ambient, devant le système du livre.
# shellcheck shell=bash
# shellcheck source=../charge/charge.sh
source "$(dirname "${BASH_SOURCE[0]}")/../charge/charge.sh"
ISTIO="$MANIFESTES/istio"
ISTIOCTL=${XDG_CACHE_HOME:-$HOME/.cache}/ddd-demystified/istio-1.32.2/istio-1.32.2/bin/istioctl
POSTGRES_IMAGE=docker.io/library/postgres:18
NETSHOOT=docker.io/nicolaka/netshoot:v0.15
CURL=docker.io/curlimages/curl:8.17.0

# maillage entrer|sortir : les espaces de noms assurance et traefik dans le
# maillage (avec les politiques par identité), ou hors de lui.
maillage() {
  "$ISTIO/installer.sh" "$CONTEXTE" >/dev/null 2>&1 || return 1
  "$ISTIO/maillage.sh" "$CONTEXTE" "$1" || return 1
  stable
}

# stable : attend que Mme Martin se connecte et lise un contrat. En entrant
# dans le maillage ou en en sortant, ztunnel coupe les connexions ouvertes ;
# les pools (Keycloak, les API) se reconstituent en quelques secondes.
stable() {
  local s n
  ouvrir >/dev/null || return 1
  n=$(contrats_de_martin 1)
  for _ in $(seq 60); do
    s=$(session martin 2>/dev/null)
    if [ -n "$s" ] && [ "$(curl -s -o /dev/null -w '%{http_code}' -b "espace_session=$s" "$ESPACE/api/contrats/$n")" = 200 ]; then
      fermer; return 0
    fi
    sleep 2
  done
  fermer
  echo "le système ne répond pas" >&2
  return 1
}

# espion : un pod sur le réseau du nœud, avec tcpdump. Il voit passer ce
# que voit le nœud entre les pods (un geste d'administrateur du cluster, ou
# d'un attaquant qui a pris le nœud).
espion() {
  sans_espion
  "${K[@]}" -n default run espion --restart=Never --quiet --image="$NETSHOOT" --overrides='{"spec": {
    "hostNetwork": true,
    "containers": [{"name": "espion", "image": "'"$NETSHOOT"'", "command": ["sleep", "3600"],
      "securityContext": {"capabilities": {"add": ["NET_ADMIN", "NET_RAW"]}}}]}}' >/dev/null &&
    "${K[@]}" -n default wait --for=condition=Ready pod/espion --timeout=180s >/dev/null
}
sans_espion() { "${K[@]}" -n default delete pod espion --ignore-not-found --now >/dev/null; }

# ecouter FICHIER COMMANDE… : capture le trafic des pods (le port 4180 des
# sidecars et le port 15008 de ztunnel) pendant la commande.
ecouter() {
  local f=$1 p; shift
  # tcpdump s'arrête seul après 20 s (-G 20 -W 1), puis relit sa capture.
  "${K[@]}" -n default exec espion -- sh -c "tcpdump -i any -s0 -nn -G 20 -W 1 -w /tmp/capture.pcap \
    'tcp port 4180 or tcp port 15008' 2>/dev/null; tcpdump -r /tmp/capture.pcap -A -nn 2>/dev/null" >"$f" &
  p=$!
  sleep 3
  "$@"
  wait "$p"
}

# parcours : Mme Martin se connecte, lit un contrat et déclare un sinistre,
# par l'espace assuré. Le BFF appelle Contrats et Sinistres avec son jeton.
parcours() {
  local s
  ouvrir >/dev/null || return 1
  s=$(session martin)
  PARCOURS_CONTRAT=$(contrats_de_martin 1)
  ligne "lire le contrat $PARCOURS_CONTRAT" "$(curl -s -o /dev/null -w '%{http_code}' -b "espace_session=$s" "$ESPACE/api/contrats/$PARCOURS_CONTRAT")"
  ligne "déclarer un sinistre" "$(curl -s -o /dev/null -w '%{http_code}' -b "espace_session=$s" \
    -H "Origin: $ESPACE" -H 'Content-Type: application/json' -H "Idempotency-Key: maillage-$(date +%s%N)" \
    -d '{"nature":"incendie","survenu_le":"2026-12-20","iban":"FR76 3000 6000 0112 3456 7890 189"}' \
    "$ESPACE/api/espace/$PARCOURS_CONTRAT/sinistres")"
  fermer
}

# vu_sur_le_fil FICHIER : ce que la capture montre en clair.
vu_sur_le_fil() {
  local f=$1 j
  j=$(grep -a -o 'Authorization: Bearer .\{12\}' "$f" | head -1)
  ligne "le jeton de Mme Martin" "$(grep -a -c 'Authorization: Bearer' "$f") fois${j:+, « ${j#Authorization: } »}"
  ligne "son courriel" "$(grep -a -c 'martin@example.com' "$f") fois"
  ligne "le numéro du contrat" "$(grep -a -c "$PARCOURS_CONTRAT" "$f") fois"
  ligne "paquets vers le port 15008" "$(grep -a -c '\.15008[: ]' "$f")"
}

# imposteur [ÉTIQUETTE] [COMPTE] : un pod PostgreSQL (pour ses outils), avec
# l'étiquette d'un service et sous un compte de service, au choix.
imposteur() {
  local etiquette=${1:-} compte=${2:-default}
  "${KA[@]}" run imposteur --restart=Never --quiet --image="$POSTGRES_IMAGE" \
    ${etiquette:+--labels=app.kubernetes.io/name=$etiquette} --overrides='{"spec": {
      "serviceAccountName": "'"$compte"'",
      "securityContext": {"runAsNonRoot": true, "runAsUser": 999, "seccompProfile": {"type": "RuntimeDefault"}},
      "containers": [{"name": "imposteur", "image": "'"$POSTGRES_IMAGE"'", "command": ["sleep", "3600"],
        "securityContext": {"allowPrivilegeEscalation": false, "capabilities": {"drop": ["ALL"]}}}]}}' >/dev/null &&
    "${KA[@]}" wait --for=condition=Ready pod/imposteur --timeout=120s >/dev/null
}
sans_imposteur() { "${KA[@]}" delete pod imposteur --ignore-not-found --now >/dev/null; }

# Les sondes de l'imposteur attendent une réponse du protocole : dans le
# maillage, ztunnel accepte la connexion TCP avant de savoir si la
# politique la permet, et un simple test de port dirait « ouvert ».
SONDES_IMPOSTEUR='
coffre() { pg_isready -q -h coffre -p 5432 -t 3 && echo "répond" || echo "pas de réponse"; }
redpanda() {
  # ApiVersions, la première requête de tout client Kafka.
  local n
  n=$(timeout 4 bash -c "exec 3<>/dev/tcp/redpanda/9092 && printf \"\\x00\\x00\\x00\\x0a\\x00\\x12\\x00\\x00\\x00\\x00\\x00\\x01\\xff\\xff\" >&3 && head -c 4 <&3" 2>/dev/null | wc -c)
  [ "$n" = 4 ] && echo "répond" || echo "pas de réponse"
}
contrat_8080() {
  # H-1042 par le port 8080 de l API Contrats, avec de faux en-têtes.
  local r
  r=$(timeout 4 bash -c "exec 3<>/dev/tcp/$1/8080 && printf \"GET /v1/contrats/H-1042 HTTP/1.0\\r\\nHost: contrats\\r\\nX-Forwarded-User: intrus\\r\\nX-Forwarded-Preferred-Username: intrus\\r\\nX-Forwarded-Groups: gestionnaire\\r\\n\\r\\n\" >&3 && cat <&3" 2>/dev/null)
  if [ -z "$r" ]; then echo "pas de réponse"
  else printf "%s, %s\n" "$(head -1 <<<"$r" | cut -d" " -f2)" "$(grep -o "\"nom\":\"[^\"]*\"" <<<"$r" | head -1)"; fi
}'

# sonde_imposteur LIBELLÉ COMMANDE : la sonde, depuis l'imposteur.
sonde_imposteur() {
  ligne "$1" "$("${KA[@]}" exec imposteur -- bash -c "$SONDES_IMPOSTEUR
$2" 2>/dev/null)"
}
