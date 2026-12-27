#!/usr/bin/env bash
# Publie les manifestes du livre dans le dépôt de déploiement de la forge
# (chapitre VIII.11) : la base, les composants et la variante gitops, les
# liens recopiés. Le dépôt est créé s'il n'existe pas ; sa copie de travail
# est dans ~/.cache/ddd-demystified/deploiement.
#   ./depot.sh [CONTEXTE] [MESSAGE]
#   NEUF=1 ./depot.sh …   repart d'un dépôt vide (le dépôt et sa copie supprimés)
set -euo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
CONTEXTE=${1:-ddd-demystified}
MESSAGE=${2:-Les manifestes du livre}
K=(kubectl --context="$CONTEXTE")
# shellcheck source=/dev/null
source "$ICI/../overlays/minikube/secrets/forge.env"
COPIE=${XDG_CACHE_HOME:-$HOME/.cache}/ddd-demystified/deploiement
PORT=18300
FORGE=http://127.0.0.1:$PORT

"${K[@]}" -n forge port-forward svc/gitea "$PORT:3000" >/dev/null 2>&1 &
PF=$!
trap 'kill $PF 2>/dev/null' EXIT
for _ in $(seq 50); do curl -s -o /dev/null "$FORGE/api/healthz" && break; sleep 0.2; done

AUTH=(-u "$FORGE_UTILISATEUR:$FORGE_MDP")
if [ "${NEUF:-}" = 1 ]; then
  curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$FORGE/api/v1/repos/$FORGE_UTILISATEUR/deploiement"
  rm -rf "$COPIE"
fi
if [ "$(curl -s -o /dev/null -w '%{http_code}' "${AUTH[@]}" "$FORGE/api/v1/repos/$FORGE_UTILISATEUR/deploiement")" != 200 ]; then
  curl -s -o /dev/null "${AUTH[@]}" -H 'Content-Type: application/json' \
    -d '{"name":"deploiement","private":false,"default_branch":"main"}' "$FORGE/api/v1/user/repos"
fi
# L'identifiant passe par un en-tête, pas par l'adresse du dépôt.
ENTETE="Authorization: Basic $(printf '%s:%s' "$FORGE_UTILISATEUR" "$FORGE_MDP" | base64 -w0)"
G=(git -C "$COPIE" -c "http.extraHeader=$ENTETE" -c user.name=Livre -c user.email=livre@forge.invalid)
if [ ! -d "$COPIE/.git" ]; then
  mkdir -p "$COPIE"
  git -C "$COPIE" init -q -b main
  git -C "$COPIE" remote add origin "$FORGE/$FORGE_UTILISATEUR/deploiement.git"
fi
"${G[@]}" pull -q origin main 2>/dev/null || true
for d in base composants overlays/gitops; do
  mkdir -p "$COPIE/$d"
  # -L : les liens de la variante gitops deviennent des fichiers. Les
  # secrets chiffrés (overlays/gitops/secrets) viennent du dépôt lui-même.
  rsync -aL --delete --exclude secrets/ "$ICI/../$d/" "$COPIE/$d/"
done
# Le realm du livre porte les secrets de ses clients en clair (valeurs de
# développement, chapitre VIII.2) : le dépôt n'en reçoit que des renvois,
# ${KC_CLIENT_<CLIENT>}, que Keycloak résout depuis son environnement à
# l'import (Secret keycloak-clients).
REALM="$COPIE/overlays/gitops/assurance-realm.json"
jq '.clients |= map(if .secret then .secret = "${KC_CLIENT_" + (.clientId | ascii_upcase | gsub("-"; "_")) + "}" else . end)' \
  "$REALM" >"$REALM.tmp"
mv "$REALM.tmp" "$REALM"
# Les secrets scellés (gitops/sceller.sh) ; vide tant que rien n'est scellé.
if [ ! -f "$COPIE/overlays/gitops/secrets/kustomization.yaml" ]; then
  mkdir -p "$COPIE/overlays/gitops/secrets"
  printf '%s\n' "# Les Secrets du système, scellés par gitops/sceller.sh." \
    "apiVersion: kustomize.config.k8s.io/v1beta1" "kind: Kustomization" "resources: []" \
    >"$COPIE/overlays/gitops/secrets/kustomization.yaml"
fi
"${G[@]}" add -A
"${G[@]}" diff --cached --quiet || "${G[@]}" commit -q -m "$MESSAGE"
"${G[@]}" push -q origin main
"${G[@]}" rev-parse --short HEAD
