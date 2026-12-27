#!/usr/bin/env bash
# Scelle les Secrets du système pour le dépôt de déploiement (chapitre
# VIII.11.2). Chaque Secret, créé depuis les fichiers du poste comme dans la
# variante minikube, est chiffré par kubeseal avec la clé publique du
# contrôleur, puis écrit dans overlays/gitops/secrets/ de la copie du dépôt.
# Seul le contrôleur, qui garde la clé privée, sait les déchiffrer.
#   ./sceller.sh [CONTEXTE]
set -euo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
CONTEXTE=${1:-ddd-demystified}
CACHE=${XDG_CACHE_HOME:-$HOME/.cache}/ddd-demystified
KUBESEAL=$CACHE/bin/kubeseal
MINIKUBE="$ICI/../overlays/minikube"
DEST="$CACHE/deploiement/overlays/gitops/secrets"
[ -x "$KUBESEAL" ] || { echo "kubeseal absent : lancer installer.sh" >&2; exit 1; }

# La clé publique suffit pour sceller : on la lit une fois, et kubeseal
# travaille ensuite sans le cluster.
CERT=$(mktemp)
trap 'rm -f "$CERT"' EXIT
"$KUBESEAL" --context "$CONTEXTE" --controller-namespace kube-system --fetch-cert >"$CERT"

mkdir -p "$DEST"
rm -f "$DEST"/*.yaml
# La liste des Secrets est celle du secretGenerator de la variante minikube :
# une seule source, pas de liste à tenir à jour en double.
noms=()
while read -r nom sorte source; do
  case $sorte in
    envs) depuis=(--from-env-file="$MINIKUBE/$source") ;;
    files) depuis=(--from-file="${source%%=*}=$MINIKUBE/${source#*=}") ;;
  esac
  kubectl --context="$CONTEXTE" create secret generic "$nom" -n assurance "${depuis[@]}" --dry-run=client -o yaml |
    "$KUBESEAL" --cert "$CERT" --format yaml >"$DEST/$nom.yaml"
  noms+=("$nom")
done < <(sed -n 's/^  - {name: \([a-z-]*\), \(envs\|files\): \[\(.*\)\]}$/\1 \2 \3/p' "$MINIKUBE/kustomization.yaml")

# Les secrets des clients du realm, que le dépôt ne garde qu'en renvois
# (gitops/depot.sh), pris dans le realm du livre.
"$ICI/clients.sh" | kubectl --context="$CONTEXTE" create secret generic keycloak-clients -n assurance \
  --from-env-file=/dev/stdin --dry-run=client -o yaml | "$KUBESEAL" --cert "$CERT" --format yaml >"$DEST/keycloak-clients.yaml"
noms+=(keycloak-clients)

{
  echo "# Les Secrets du système, scellés par gitops/sceller.sh."
  echo "apiVersion: kustomize.config.k8s.io/v1beta1"
  echo "kind: Kustomization"
  echo "resources:"
  printf '  - %s.yaml\n' "${noms[@]}"
} >"$DEST/kustomization.yaml"
echo "${#noms[@]} Secrets scellés dans $DEST"
