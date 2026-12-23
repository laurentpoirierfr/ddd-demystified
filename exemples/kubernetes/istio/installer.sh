#!/usr/bin/env bash
# Istio en mode ambient (chapitre VIII.10), depuis les charts Helm de
# l'archive publiée sur GitHub, dont l'empreinte est vérifiée : le socle
# (les CRD), istiod (le plan de contrôle, qui signe les certificats des
# identités), le plugin CNI (qui redirige le trafic des pods vers
# ztunnel) et ztunnel (un par nœud, qui chiffre en mTLS). Aucun conteneur
# n'est ajouté aux pods du système.
#   ./installer.sh [CONTEXTE]   (ddd-demystified par défaut)
set -euo pipefail
CONTEXTE=${1:-ddd-demystified}
VERSION=1.32.2
ARCHIVE=istio-$VERSION-linux-amd64.tar.gz
SOURCE=https://github.com/istio/istio/releases/download/$VERSION
CACHE=${XDG_CACHE_HOME:-$HOME/.cache}/ddd-demystified/istio-$VERSION

if [ ! -d "$CACHE/istio-$VERSION" ]; then
  mkdir -p "$CACHE"
  curl -fsSL -o "$CACHE/$ARCHIVE" "$SOURCE/$ARCHIVE"
  curl -fsSL -o "$CACHE/$ARCHIVE.sha256" "$SOURCE/$ARCHIVE.sha256"
  (cd "$CACHE" && sha256sum -c --quiet <(awk -v a="$ARCHIVE" '{print $1"  "a}' "$ARCHIVE.sha256"))
  tar xzf "$CACHE/$ARCHIVE" -C "$CACHE"
fi
CHARTS=$CACHE/istio-$VERSION/manifests/charts

# Les CRD de Gateway API (canal standard) : un waypoint est une Gateway.
kubectl --context="$CONTEXTE" apply --server-side -f \
  https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.7.1/standard-install.yaml >/dev/null
H=(helm --kube-context "$CONTEXTE" -n istio-system)

"${H[@]}" upgrade --install istio-base "$CHARTS/base" --create-namespace --wait >/dev/null
# Les waypoints (des pods Envoy, créés par istiod) respectent Pod Security
# « restricted », comme tous les pods de l'espace de noms assurance.
"${H[@]}" upgrade --install istiod "$CHARTS/istio-control/istio-discovery" \
  --set profile=ambient --set gateways.seccompProfile.type=RuntimeDefault --wait >/dev/null
# Sans capture du DNS : ztunnel répondrait lui-même aux noms en .localhost
# (la boucle locale, comme le veut la RFC 6761), et un pod ne joindrait plus
# Keycloak par keycloak.localhost, que CoreDNS mène à Traefik (VIII.2.3).
"${H[@]}" upgrade --install istio-cni "$CHARTS/istio-cni" \
  --set profile=ambient --set ambient.dnsCapture=false --wait >/dev/null
"${H[@]}" upgrade --install ztunnel "$CHARTS/ztunnel" --wait >/dev/null
echo "Istio $VERSION (ambient) : $(kubectl --context="$CONTEXTE" -n istio-system get pods --no-headers | grep -c Running) pods prêts"
