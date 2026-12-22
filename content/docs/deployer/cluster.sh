# Le système dans le cluster du livre (partie VIII), pour les
# démonstrations ; à sourcer. Il s'appuie sur images.sh (les images) et sur
# exemples/kubernetes (les manifestes, deployer.sh, secrets.sh).
# shellcheck shell=bash
source "$(dirname "${BASH_SOURCE[0]}")/images.sh"
MANIFESTES="$RACINE/exemples/kubernetes"
CONTEXTE=$PROFIL
K=(kubectl --context="$CONTEXTE")
KA=(kubectl --context="$CONTEXTE" -n assurance)
# Les adresses publiques : Traefik, ouvert sur le poste par port-forward.
ESPACE=http://espace.localhost:18200
KEYCLOAK=http://keycloak.localhost:18200
ISSUER=$KEYCLOAK/realms/assurance
API=http://api.localhost:18200

# installer : les images dans le cluster (construites et chargées si elles
# manquent), les secrets, puis le déploiement.
installer() {
  local nom
  for nom in "${ORDRE[@]}"; do
    minikube -p "$PROFIL" image ls 2>/dev/null | grep -qx "$REGISTRE/$nom:$VERSION" ||
      { construire "$nom" >/dev/null && charger "$nom"; } || return 1
  done
  "$MANIFESTES/secrets.sh" >/dev/null && "$MANIFESTES/deployer.sh" "$CONTEXTE"
}

# ouvrir / fermer : Traefik sur le port 18200 du poste, le temps de la
# démonstration.
PF=
ouvrir() {
  "${K[@]}" -n traefik port-forward svc/traefik 18200:18200 >/dev/null 2>&1 &
  PF=$!
  for _ in $(seq 100); do
    curl -s -o /dev/null "$KEYCLOAK/" && return 0
    sleep 0.1
  done
  echo "Traefik injoignable sur le port 18200" >&2; return 1
}
fermer() { [ -n "$PF" ] && kill "$PF" 2>/dev/null; PF=; }

# jeton PERSONNE [CLIENT] : un jeton par le flux « mot de passe » (mot de
# passe = identifiant ; banc d'essai seulement).
jeton() {
  local client=${2:-banc-essai}
  curl -s "$ISSUER/protocol/openid-connect/token" -d grant_type=password -d client_id="$client" \
    -d client_secret="$client-secret-dev" -d username="$1" -d password="$1" -d scope=openid | jq -r .access_token
}

# appel JETON MÉTHODE URL [CORPS] : CODE et CORPS de la réponse.
appel() {
  local auth=()
  [ -n "$1" ] && auth=(-H "Authorization: Bearer $1")
  CORPS=$(curl -s -w '\n%{http_code}' "${auth[@]}" -X "$2" -H 'Content-Type: application/json' ${4:+-d "$4"} "$3")
  CODE=${CORPS##*$'\n'}
  CORPS=${CORPS%$'\n'*}
}

# pret_en NOM : attend que le déploiement soit prêt.
pret_en() { "${KA[@]}" rollout status "deployment/$1" --timeout=300s >/dev/null; }

# remettre_a_zero : un système neuf. L'espace de noms est supprimé avec ses
# volumes (les données des dépendances, chapitre VIII.3), puis redéployé.
remettre_a_zero() {
  "${K[@]}" delete namespace assurance --wait=true --timeout=300s >/dev/null 2>&1
  "$MANIFESTES/deployer.sh" "$CONTEXTE" >/dev/null
}

# en_tant_que INSTANCE COMPTE CLÉ_MDP BASE : psql dans le pod de l'instance
# (postgres ou coffre), connecté avec ce compte ; le SQL arrive sur l'entrée.
# Le mot de passe est lu dans les secrets de la variante minikube.
en_tant_que() {
  local fichier=postgres-comptes
  [ "$1" = coffre ] && fichier=coffre-comptes
  local mdp
  mdp=$(sed -n "s/^$3=//p" "$MANIFESTES/overlays/minikube/secrets/$fichier.env")
  "${KA[@]}" exec -i "$1-0" -- psql --quiet --no-psqlrc -v ON_ERROR_STOP=0 -At \
    "postgres://$2:$mdp@127.0.0.1:5432/$4?sslmode=disable" 2>&1
}

# navigateur SCRIPT : lance un script Puppeteer (Chromium), sur le réseau du
# poste, où *.localhost:18200 mène à Traefik. Les captures vont dans
# $SORTIE, à côté du script.
NAVIGATEUR=docker.io/zenika/alpine-chrome:124-with-puppeteer
navigateur() {
  local dossier
  dossier=$(cd "$(dirname "$1")" && pwd)
  SORTIE=$(mktemp -d) && chmod 777 "$SORTIE"
  podman run --rm --network host -e HOME=/tmp -e ESPACE="$ESPACE" \
    --volume "$dossier:/usr/src/app/demo:ro,Z" --volume "$SORTIE:/sortie:Z" \
    "$NAVIGATEUR" node "demo/$(basename "$1")"
}

# ligne LIBELLÉ VALEUR : « libellé : valeur », le libellé sur 34 caractères
# (et non 34 octets, comme printf, qui décale les libellés accentués).
ligne() { printf '  %s%*s : %s\n' "$1" $((34 - ${#1})) "" "$2"; }
