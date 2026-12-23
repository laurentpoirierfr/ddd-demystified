#!/usr/bin/env bash
# Les secrets de la variante minikube (chapitres VIII.2 et VIII.3), créés sur
# le poste dans overlays/minikube/secrets/*.env, que git ignore. Kustomize
# en fait des Secret Kubernetes. Un secret déjà créé est gardé : relancer ce
# script ne change rien.
#
# Chaque compte PostgreSQL a son mot de passe, tiré au hasard. Les secrets
# des clients OpenID Connect sont ceux du realm du livre
# (exemples/securite/keycloak) : publics, pour un banc d'essai seulement.
set -euo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
D="$ICI/overlays/minikube/secrets"
aleatoire() { head -c 48 /dev/urandom | base64 | tr -d '\n/+=' | head -c 32; }
ecrire() {
  local nom=$1
  shift
  [ -f "$D/$nom.env" ] && return 0
  printf '%s\n' "$@" >"$D/$nom.env"
  echo "créé : $nom.env"
}
# completer NOM CLÉ VALEUR : ajoute une clé à un fichier déjà créé (les
# secrets d'un chapitre suivant), sans toucher aux autres.
completer() {
  grep -q "^$2=" "$D/$1.env" 2>/dev/null && return 0
  echo "$2=$3" >>"$D/$1.env"
  echo "complété : $1.env ($2)"
}
# lire FICHIER CLÉ : une valeur déjà écrite.
lire() { sed -n "s/^$2=//p" "$D/$1.env"; }

# Les comptes des deux instances PostgreSQL : un mot de passe chacun.
ecrire postgres "POSTGRES_PASSWORD=$(aleatoire)"
ecrire postgres-comptes \
  "MDP_CONTRATS=$(aleatoire)" "MDP_CONTRATS_SERVICE=$(aleatoire)" \
  "MDP_SINISTRES=$(aleatoire)" "MDP_SINISTRES_SERVICE=$(aleatoire)" \
  "MDP_MENU=$(aleatoire)" "MDP_MENU_SERVICE=$(aleatoire)" \
  "MDP_INDEMNISATION=$(aleatoire)" "MDP_KEYCLOAK=$(aleatoire)"
# Le compte des sauvegardes de base (chapitre VIII.8) : il ne fait que
# répliquer.
completer postgres-comptes MDP_SAUVEGARDE "$(aleatoire)"
ecrire postgres-sauvegarde "PGPASSWORD=$(lire postgres-comptes MDP_SAUVEGARDE)"
ecrire coffre "POSTGRES_PASSWORD=$(aleatoire)"
ecrire coffre-comptes \
  "MDP_COFFRE=$(aleatoire)" "MDP_COFFRE_CONTRATS=$(aleatoire)" "MDP_COFFRE_SINISTRES=$(aleatoire)" \
  "MDP_COFFRE_OUBLI=$(aleatoire)" "MDP_COFFRE_SAUVEGARDE=$(aleatoire)"
# url HÔTE COMPTE MDP BASE
url() { echo "postgres://$2:$3@$1:5432/$4?sslmode=disable"; }
pg() { url postgres "$1" "$(lire postgres-comptes "$2")" "$3"; }
cf() { url coffre "$1" "$(lire coffre-comptes "$2")" coffre; }

ecrire contrats-proprietaire "POSTGRES_URL=$(pg contrats MDP_CONTRATS contrats)"
ecrire sinistres-proprietaire "POSTGRES_URL=$(pg sinistres MDP_SINISTRES sinistres)"
ecrire menu-proprietaire "POSTGRES_URL=$(pg menu MDP_MENU menu)"
ecrire coffre-sauvegarde "COFFRE_URL=$(cf coffre_sauvegarde MDP_COFFRE_SAUVEGARDE)"

# La paire de clés qui signe les événements de Contrats (chapitre VII.6) :
# la clé privée pour Contrats, la clé publique pour Sinistres.
if [ ! -f "$D/contrats.env" ]; then
  paire=$(cd "$ICI/../contrats" && go run ./cmd/cles)
  ecrire contrats "POSTGRES_URL=$(pg contrats_service MDP_CONTRATS_SERVICE contrats)" \
    "COFFRE_URL=$(cf coffre_contrats MDP_COFFRE_CONTRATS)" "$(grep '^SIGNATURE_CLE=' <<<"$paire")"
  ecrire sinistres "POSTGRES_URL=$(pg sinistres_service MDP_SINISTRES_SERVICE sinistres)" \
    "COFFRE_URL=$(cf coffre_sinistres MDP_COFFRE_SINISTRES)" "$(grep '^SIGNATURE_CONTRATS=' <<<"$paire")"
fi
ecrire menu "POSTGRES_URL=$(pg menu_service MDP_MENU_SERVICE menu)"
ecrire indemnisation "INDEMNISATION_POSTGRES_URL=$(pg indemnisation MDP_INDEMNISATION indemnisation)"
ecrire keycloak "KC_BOOTSTRAP_ADMIN_USERNAME=admin" "KC_BOOTSTRAP_ADMIN_PASSWORD=$(aleatoire)" \
  "KC_DB_PASSWORD=$(lire postgres-comptes MDP_KEYCLOAK)"
ecrire valkey "VALKEY_PASSWORD=$(aleatoire)"
ecrire espace-assure "AUTH_CLIENT_SECRET=espace-assure-secret-dev" \
  "AUTH_STORE_URL=valkey://:$(lire valkey VALKEY_PASSWORD)@valkey:6379/0"
ecrire contrats-sidecar "OAUTH2_PROXY_CLIENT_SECRET=contrats-secret-dev" "OAUTH2_PROXY_COOKIE_SECRET=$(aleatoire)"
ecrire sinistres-sidecar "OAUTH2_PROXY_CLIENT_SECRET=sinistres-secret-dev" "OAUTH2_PROXY_COOKIE_SECRET=$(aleatoire)"
ecrire passerelle "OAUTH2_PROXY_CLIENT_SECRET=contrats-secret-dev" "OAUTH2_PROXY_COOKIE_SECRET=$(aleatoire)"

# Les bus (chapitre VIII.4) : un compte par service chez NATS et chez
# Redpanda.
ecrire nats-comptes "NATS_MDP_SINISTRES=$(aleatoire)" "NATS_MDP_INDEMNISATION=$(aleatoire)"
ecrire redpanda-comptes "MDP_ADMIN=$(aleatoire)" "MDP_CONTRATS=$(aleatoire)" "MDP_SINISTRES=$(aleatoire)"
completer contrats MESSAGING_REDPANDA_USER contrats
completer contrats MESSAGING_REDPANDA_PASSWORD "$(lire redpanda-comptes MDP_CONTRATS)"
completer sinistres MESSAGING_REDPANDA_USER sinistres
completer sinistres MESSAGING_REDPANDA_PASSWORD "$(lire redpanda-comptes MDP_SINISTRES)"
# PgBouncer (chapitre VIII.9) : l'API Sinistres s'y connecte avec son
# compte de service ; PgBouncer le présente à PostgreSQL avec le même mot
# de passe, qu'il lit dans sa liste de comptes.
completer sinistres POSTGRES_URL_POOLEUR "$(url pgbouncer sinistres_service "$(lire postgres-comptes MDP_SINISTRES_SERVICE)" sinistres | sed 's/:5432/:6432/')"
if [ ! -f "$D/pgbouncer-comptes.txt" ]; then
  printf '"sinistres_service" "%s"\n' "$(lire postgres-comptes MDP_SINISTRES_SERVICE)" >"$D/pgbouncer-comptes.txt"
  echo "créé : pgbouncer-comptes.txt"
fi
completer sinistres MESSAGING_NATS_URL "nats://sinistres:$(lire nats-comptes NATS_MDP_SINISTRES)@nats:4222"
completer indemnisation INDEMNISATION_NATS_URL "nats://indemnisation:$(lire nats-comptes NATS_MDP_INDEMNISATION)@nats:4222"
