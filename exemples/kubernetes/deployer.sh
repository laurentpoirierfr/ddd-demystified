#!/usr/bin/env bash
# Déploie le système dans le cluster du livre (chapitre VIII.2) :
#   1. Traefik, l'entrée du cluster, par son chart Helm ;
#   2. la règle DNS qui mène les noms en .localhost à Traefik ;
#   3. la variante minikube, construite par Kustomize ;
#   4. l'attente que chaque déploiement soit prêt.
# Avant tout, les Secrets sont chiffrés dans etcd (chiffrement.sh, VIII.4).
# Les images doivent être dans le cluster (content/docs/deployer/images.sh,
# fonction charger) et les secrets créés (secrets.sh).
#   ./deployer.sh [CONTEXTE]   (ddd-demystified par défaut)
set -euo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
CONTEXTE=${1:-ddd-demystified}
K=(kubectl --context="$CONTEXTE")

PROFIL="$CONTEXTE" "$ICI/chiffrement.sh" >/dev/null

helm --kube-context "$CONTEXTE" upgrade --install traefik oci://ghcr.io/traefik/helm/traefik \
  --version 43.3.1 -n traefik --create-namespace -f "$ICI/traefik/values.yaml" --wait --timeout 5m >/dev/null
"$ICI/coredns.sh" "$CONTEXTE" >/dev/null

# Au chapitre VIII.2, PostgreSQL, Redpanda et NATS étaient des Deployment
# sans disque ; ils sont devenus des StatefulSet (chapitre VIII.3).
"${K[@]}" -n assurance delete deployment postgres redpanda nats --ignore-not-found >/dev/null

# Un Job ne se modifie pas : celui des comptes de Redpanda est recréé à
# chaque déploiement (il est idempotent).
"${K[@]}" -n assurance delete job redpanda-comptes --ignore-not-found >/dev/null

# Le realm de Keycloak est pris hors du dossier de la variante : Kustomize
# le refuse par défaut, d'où --load-restrictor.
"${K[@]}" kustomize --load-restrictor LoadRestrictionsNone "$ICI/overlays/minikube" |
  "${K[@]}" apply --server-side --force-conflicts -f - >/dev/null

# Les dépendances d'abord, puis les services, qui en ont besoin pour être prêts.
for d in statefulset/postgres statefulset/coffre statefulset/redpanda statefulset/nats deployment/valkey \
  deployment/keycloak deployment/passerelle deployment/indemnisation deployment/menu deployment/contrats-api \
  deployment/contrats-worker deployment/sinistres-api deployment/sinistres-worker deployment/espace-assure \
  deployment/collecteur deployment/jaeger; do
  "${K[@]}" -n assurance rollout status "$d" --timeout=300s >/dev/null
done
"${K[@]}" -n assurance wait --for=condition=complete job/redpanda-comptes --timeout=300s >/dev/null

# Le compte des sauvegardes (chapitre VIII.8) est créé par comptes.sh, au
# premier démarrage de PostgreSQL ; une base créée avant ce chapitre le
# reçoit ici. Sans effet s'il existe déjà.
"${K[@]}" -n assurance exec -i statefulset/postgres -c postgres -- sh -eu >/dev/null <<'SH'
if [ -z "$(psql -U postgres -Atc "SELECT 1 FROM pg_roles WHERE rolname = 'sauvegarde'")" ]; then
  psql -U postgres -q -v ON_ERROR_STOP=1 -v mdp="$MDP_SAUVEGARDE" <<'SQL'
CREATE ROLE sauvegarde LOGIN REPLICATION PASSWORD :'mdp';
SQL
fi
grep -q '^host replication sauvegarde' "$PGDATA/pg_hba.conf" || {
  echo "host replication sauvegarde all scram-sha-256" >>"$PGDATA/pg_hba.conf"
  psql -U postgres -Atc 'SELECT pg_reload_conf()'
}
SH
echo "déployé : $("${K[@]}" -n assurance get deployments,statefulsets --no-headers | wc -l) déploiements prêts"
