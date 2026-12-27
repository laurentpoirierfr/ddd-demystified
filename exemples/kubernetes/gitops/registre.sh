#!/usr/bin/env bash
# L'outillage de la page VIII.11.3 : le registre d'images du cluster, le
# nœud qui sait le joindre, Kyverno, et la paire de clés qui signe les
# images du livre.
#   ./registre.sh [CONTEXTE]   (ddd-demystified par défaut)
#
# La clé privée et son mot de passe restent sur le poste :
# ~/.cache/ddd-demystified/cosign/ et overlays/minikube/secrets/cosign.env
# (ignoré par git). Seule la clé publique entre dans le cluster.
set -euo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
CONTEXTE=${1:-ddd-demystified}
K=(kubectl --context="$CONTEXTE")
KYVERNO=v1.20.0
REGISTRE=registre.registre.svc.cluster.local:5000
CACHE=${XDG_CACHE_HOME:-$HOME/.cache}/ddd-demystified
SECRETS="$ICI/../overlays/minikube/secrets"

# Le registre.
"${K[@]}" apply -f "$ICI/registre.yaml" >/dev/null
"${K[@]}" -n registre rollout status deploy/registre --timeout=300s >/dev/null

# Le nœud tire les images par le nom du service, que seul le DNS du
# cluster connaît : containerd reçoit l'adresse du service, en HTTP.
ip=$("${K[@]}" -n registre get svc registre -o jsonpath='{.spec.clusterIP}')
minikube -p "$CONTEXTE" ssh -- "sudo mkdir -p '/etc/containerd/certs.d/$REGISTRE' &&
  printf '%s\n' 'server = \"http://$REGISTRE\"' '' '[host.\"http://$ip:5000\"]' '  capabilities = [\"pull\", \"resolve\"]' |
  sudo tee '/etc/containerd/certs.d/$REGISTRE/hosts.toml' >/dev/null"

# Kyverno, par son manifeste publié, à la version épinglée.
"${K[@]}" apply --server-side --force-conflicts \
  -f "https://github.com/kyverno/kyverno/releases/download/$KYVERNO/install.yaml" >/dev/null
for d in admission-controller background-controller cleanup-controller reports-controller; do
  "${K[@]}" -n kyverno rollout status "deploy/kyverno-$d" --timeout=300s >/dev/null
done

# cosign, l'outil du poste qui signe : le binaire publié, vérifié par sa
# somme de contrôle.
COSIGN=v3.1.7
if [ ! -x "$CACHE/bin/cosign" ]; then
  tmp=$(mktemp -d)
  url=https://github.com/sigstore/cosign/releases/download/$COSIGN
  curl -sSfL -o "$tmp/cosign-linux-amd64" "$url/cosign-linux-amd64"
  curl -sSfL -o "$tmp/sommes.txt" "$url/cosign_checksums.txt"
  (cd "$tmp" && grep ' cosign-linux-amd64$' sommes.txt | sha256sum -c --quiet)
  mkdir -p "$CACHE/bin"
  install -m 755 "$tmp/cosign-linux-amd64" "$CACHE/bin/cosign"
  rm -rf "$tmp"
fi

# La paire de clés de signature, créée une fois.
if [ ! -f "$CACHE/cosign/cosign.key" ]; then
  [ -f "$SECRETS/cosign.env" ] ||
    printf 'COSIGN_PASSWORD=%s\n' "$(head -c 48 /dev/urandom | base64 | tr -d '\n/+=' | head -c 32)" >"$SECRETS/cosign.env"
  mkdir -p "$CACHE/cosign"
  chmod 700 "$CACHE/cosign"
  set -a
  # shellcheck source=/dev/null
  source "$SECRETS/cosign.env"
  set +a
  (cd "$CACHE/cosign" && "$CACHE/bin/cosign" generate-key-pair >/dev/null 2>&1)
fi

# La politique de Kyverno, avec la clé publique.
awk -v cle="$(sed 's/^/            /' "$CACHE/cosign/cosign.pub")" '/^ *CLE_PUBLIQUE$/ {print cle; next} 1' \
  "$ICI/politique.yaml" | "${K[@]}" apply -f - >/dev/null
echo "registre $REGISTRE, Kyverno $KYVERNO, clé de signature et politique prêts"
