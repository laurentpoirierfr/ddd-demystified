#!/usr/bin/env bash
# Pousse une image du poste dans le registre du cluster, la signe par
# cosign avec la clé du livre, et affiche sa référence par digest, telle que
# le nœud et Kyverno la liront (page VIII.11.3).
#   ./publier.sh IMAGE:TAG [CONTEXTE]      ex. ./publier.sh menu:1.2.1
#   SIGNER=non ./publier.sh …              pousse sans signer
#
# La signature reste locale : rien n'est envoyé au journal de transparence
# public de Sigstore.
set -euo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
IMAGE=$1
CONTEXTE=${2:-ddd-demystified}
K=(kubectl --context="$CONTEXTE")
REGISTRE=registre.registre.svc.cluster.local:5000
CACHE=${XDG_CACHE_HOME:-$HOME/.cache}/ddd-demystified
PORT=18400
POSTE=127.0.0.1:$PORT

"${K[@]}" -n registre port-forward svc/registre "$PORT:5000" >/dev/null 2>&1 &
PF=$!
DIGEST=$(mktemp)
trap 'kill $PF 2>/dev/null; rm -f "$DIGEST"' EXIT
for _ in $(seq 50); do curl -s -o /dev/null "http://$POSTE/v2/" && break; sleep 0.2; done

podman push -q --tls-verify=false --digestfile "$DIGEST" "localhost/ddd/$IMAGE" "$POSTE/ddd/$IMAGE" >/dev/null
d=$(cat "$DIGEST")
if [ "${SIGNER:-oui}" != non ]; then
  set -a
  # shellcheck source=/dev/null
  source "$ICI/../overlays/minikube/secrets/cosign.env"
  set +a
  # La signature au format classique (une étiquette .sig à côté de
  # l'image), que Kyverno sait lire, sans journal de transparence.
  "$CACHE/bin/cosign" sign -y --key "$CACHE/cosign/cosign.key" \
    --new-bundle-format=false --use-signing-config=false --tlog-upload=false \
    --allow-http-registry --allow-insecure-registry "$POSTE/ddd/${IMAGE%%:*}@$d" >/dev/null
fi
echo "$REGISTRE/ddd/${IMAGE%%:*}@$d"
