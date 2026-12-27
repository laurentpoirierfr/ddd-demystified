#!/usr/bin/env bash
# L'outillage du chapitre VIII.11 : la forge (Gitea), Argo CD, et le
# contrôleur de Sealed Secrets, chacun dans son espace de noms ; kubeseal
# sur le poste. Le compte
# de la forge est créé sur le poste (overlays/minikube/secrets/forge.env,
# ignoré par git), comme les autres secrets du livre.
#   ./installer.sh [CONTEXTE]   (ddd-demystified par défaut)
set -euo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
CONTEXTE=${1:-ddd-demystified}
K=(kubectl --context="$CONTEXTE")
ARGOCD=v3.6.7
SEALED=v0.41.2
SECRETS="$ICI/../overlays/minikube/secrets"

# La forge, et son compte d'administration.
"${K[@]}" apply -f "$ICI/forge.yaml" >/dev/null
"${K[@]}" -n forge rollout status deploy/gitea --timeout=300s >/dev/null
if [ ! -f "$SECRETS/forge.env" ]; then
  printf 'FORGE_UTILISATEUR=livre\nFORGE_MDP=%s\n' "$(head -c 48 /dev/urandom | base64 | tr -d '\n/+=' | head -c 32)" >"$SECRETS/forge.env"
fi
# shellcheck source=/dev/null
source "$SECRETS/forge.env"
grep -q " $FORGE_UTILISATEUR " <<<"$("${K[@]}" -n forge exec deploy/gitea -- gitea admin user list 2>/dev/null)" ||
  "${K[@]}" -n forge exec deploy/gitea -- gitea admin user create --admin --username "$FORGE_UTILISATEUR" \
    --password "$FORGE_MDP" --email livre@forge.invalid --must-change-password=false >/dev/null

# Argo CD, par son manifeste publié, à la version épinglée.
"${K[@]}" create namespace argocd --dry-run=client -o yaml | "${K[@]}" apply -f - >/dev/null
"${K[@]}" -n argocd apply --server-side --force-conflicts \
  -f "https://raw.githubusercontent.com/argoproj/argo-cd/$ARGOCD/manifests/install.yaml" >/dev/null
for d in deploy/argocd-server deploy/argocd-repo-server statefulset/argocd-application-controller; do
  "${K[@]}" -n argocd rollout status "$d" --timeout=300s >/dev/null
done

# Le contrôleur de Sealed Secrets (kube-system).
"${K[@]}" apply -f "https://github.com/bitnami/sealed-secrets/releases/download/$SEALED/controller.yaml" >/dev/null
"${K[@]}" -n kube-system rollout status deploy/sealed-secrets-controller --timeout=300s >/dev/null

# kubeseal, l'outil du poste qui scelle : l'archive publiée, vérifiée par
# sa somme de contrôle, dans ~/.cache/ddd-demystified/bin.
BIN=${XDG_CACHE_HOME:-$HOME/.cache}/ddd-demystified/bin
if [ ! -x "$BIN/kubeseal" ]; then
  v=${SEALED#v}
  tmp=$(mktemp -d)
  url=https://github.com/bitnami/sealed-secrets/releases/download/$SEALED
  curl -sSfL -o "$tmp/kubeseal-$v-linux-amd64.tar.gz" "$url/kubeseal-$v-linux-amd64.tar.gz"
  curl -sSfL -o "$tmp/sommes.txt" "$url/sealed-secrets_${v}_checksums.txt"
  (cd "$tmp" && grep " kubeseal-$v-linux-amd64.tar.gz$" sommes.txt | sha256sum -c --quiet)
  mkdir -p "$BIN"
  tar -xzf "$tmp/kubeseal-$v-linux-amd64.tar.gz" -C "$BIN" kubeseal
  rm -rf "$tmp"
fi
echo "forge, Argo CD $ARGOCD, Sealed Secrets $SEALED et kubeseal prêts"
