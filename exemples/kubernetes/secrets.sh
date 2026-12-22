#!/usr/bin/env bash
# Les secrets de la variante minikube (chapitre VIII.2.2), créés sur le poste
# dans overlays/minikube/secrets/*.env, que git ignore. Kustomize en fait
# des Secret Kubernetes. Un secret déjà créé est gardé : relancer ce script
# ne change rien.
#
# Les secrets des clients OpenID Connect sont ceux du realm du livre
# (exemples/securite/keycloak) : publics, pour un banc d'essai seulement.
set -euo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
D="$ICI/overlays/minikube/secrets"
aleatoire() { head -c 32 /dev/urandom | base64 | tr -d '\n/+=' | head -c 32; }
ecrire() {
  local nom=$1
  shift
  [ -f "$D/$nom.env" ] && return 0
  printf '%s\n' "$@" >"$D/$nom.env"
  echo "créé : $nom.env"
}

if [ ! -f "$D/postgres.env" ]; then
  echo "POSTGRES_PASSWORD=$(aleatoire)" >"$D/postgres.env"
  echo "créé : postgres.env"
fi
PG=$(sed -n 's/^POSTGRES_PASSWORD=//p' "$D/postgres.env")
url() { echo "postgres://postgres:$PG@postgres:5432/$1?sslmode=disable"; }

# La paire de clés qui signe les événements de Contrats (chapitre VII.6) :
# la clé privée pour Contrats, la clé publique pour Sinistres.
if [ ! -f "$D/contrats.env" ]; then
  paire=$(cd "$ICI/../contrats" && go run ./cmd/cles)
  ecrire contrats "POSTGRES_URL=$(url contrats)" "COFFRE_URL=$(url coffre)" "$(grep '^SIGNATURE_CLE=' <<<"$paire")"
  ecrire sinistres "POSTGRES_URL=$(url sinistres)" "COFFRE_URL=$(url coffre)" "$(grep '^SIGNATURE_CONTRATS=' <<<"$paire")"
fi
ecrire indemnisation "INDEMNISATION_POSTGRES_URL=$(url indemnisation)"
ecrire menu "POSTGRES_URL=$(url menu)"
ecrire keycloak "KC_BOOTSTRAP_ADMIN_USERNAME=admin" "KC_BOOTSTRAP_ADMIN_PASSWORD=$(aleatoire)"
ecrire espace-assure "AUTH_CLIENT_SECRET=espace-assure-secret-dev"
ecrire contrats-sidecar "OAUTH2_PROXY_CLIENT_SECRET=contrats-secret-dev" "OAUTH2_PROXY_COOKIE_SECRET=$(aleatoire)"
ecrire sinistres-sidecar "OAUTH2_PROXY_CLIENT_SECRET=sinistres-secret-dev" "OAUTH2_PROXY_COOKIE_SECRET=$(aleatoire)"
ecrire passerelle "OAUTH2_PROXY_CLIENT_SECRET=contrats-secret-dev" "OAUTH2_PROXY_COOKIE_SECRET=$(aleatoire)"
