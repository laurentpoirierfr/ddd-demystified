#!/usr/bin/env bash
# VIII.6.2 : des images dont on connaît l'origine. L'image de l'API Sinistres
# va dans un registre local ; sa nomenclature (SBOM) est produite par syft,
# l'image est signée et la nomenclature attestée par cosign. Puis deux
# fraudes : une autre image sous la même étiquette, une autre clé.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../../cluster.sh"
REG=127.0.0.1:5005
W=$(mktemp -d)
podman rm -f ddd-registre >/dev/null 2>&1
podman run -d --name ddd-registre -p "$REG:5000" docker.io/library/registry:3.1.5 >/dev/null || exit 1
trap 'podman rm -f ddd-registre >/dev/null 2>&1; rm -rf "$W"' EXIT
sleep 2
cosign() {
  podman run --rm --network host --user 0 -v "$W:/w:Z" -w /w -e COSIGN_PASSWORD="${MDP:-}" \
    ghcr.io/sigstore/cosign/cosign:v3.1.7 "$@"
}
# Sans journal de transparence (Rekor) : le livre reste hors ligne. La
# chaîne d'une entreprise garde le journal, et signe sans clé (OIDC).
HORS_LIGNE=(--use-signing-config=false --tlog-upload=false --allow-insecure-registry --yes)
VERIF=(--insecure-ignore-tlog --allow-insecure-registry)
pousser() {
  podman tag "$REGISTRE/$1:$VERSION" "$REG/ddd/$2:$VERSION"
  podman push -q --tls-verify=false "$REG/ddd/$2:$VERSION"
}
empreinte_de() {
  curl -sI -H 'Accept: application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json' \
    "http://$REG/v2/ddd/$1/manifests/$VERSION" | tr -d '\r' | sed -n 's/^[Dd]ocker-[Cc]ontent-[Dd]igest: //p'
}
# verdict : « valide » si cosign a vérifié la signature avec la clé donnée,
# sinon « refusé : » et la cause, telle que cosign la donne.
verdict() {
  local r
  r=$(cat)
  if grep -q 'signatures were verified against the specified public key' <<<"$r"; then echo "valide"; return; fi
  echo "refusé : $(grep -m1 -E '^Error: ' <<<"$r" | sed -E 's/^Error: //; s/: .*//')"
}

echo "== Une étiquette, une empreinte"
pousser sinistres-api sinistres-api
DIG=$(empreinte_de sinistres-api)
IMAGE="$REG/ddd/sinistres-api@$DIG"
ligne "étiquette" "ddd/sinistres-api:$VERSION"
ligne "empreinte" "${DIG:0:19}…"

echo
echo "== La nomenclature (SBOM)"
podman run --rm --network host --user 0 -v "$W:/w:Z" -e SYFT_REGISTRY_INSECURE_USE_HTTP=true \
  -e SYFT_CHECK_FOR_APP_UPDATE=false docker.io/anchore/syft:v1.58.0 "registry:$IMAGE" \
  -o spdx-json=/w/sbom.spdx.json -q 2>/dev/null
ligne "paquets" "$(jq '.packages | length' "$W/sbom.spdx.json")"
ligne "dont modules Go" "$(jq '[.packages[] | select(.externalRefs[]?.referenceLocator | startswith("pkg:golang"))] | length' "$W/sbom.spdx.json")"
ligne "dont paquets Debian (distroless)" "$(jq '[.packages[] | select(.externalRefs[]?.referenceLocator | startswith("pkg:deb"))] | length' "$W/sbom.spdx.json")"
jq -r '.packages[] | "\(.name) \(.versionInfo)"' "$W/sbom.spdx.json" |
  grep -E '^(stdlib|github.com/jackc/pgx/v5|go.opentelemetry.io/otel|github.com/IBM/sarama|tzdata) ' | sort | sed 's/^/    /'

echo
echo "== Signer l'image, attester la nomenclature"
MDP="" cosign generate-key-pair >/dev/null 2>&1
ligne "paire de clés" "$(cd "$W" && ls cosign.* | tr '\n' ' ' | sed 's/ $//')"
cosign sign --key cosign.key "${HORS_LIGNE[@]}" "$IMAGE" >/dev/null 2>&1
cosign attest --key cosign.key "${HORS_LIGNE[@]}" --type spdxjson --predicate sbom.spdx.json "$IMAGE" >/dev/null 2>&1
ligne "vérifier la signature" "$(cosign verify --key cosign.pub "${VERIF[@]}" "$IMAGE" 2>&1 | verdict)"
ligne "vérifier l'attestation" "$(cosign verify-attestation --key cosign.pub "${VERIF[@]}" --type spdxjson "$IMAGE" 2>/dev/null |
  jq -r '.payload' | base64 -d | jq -r '"\(.predicate.packages | length) paquets, signés"')"

echo
echo "== Ce que la vérification refuse"
# Une autre image (le worker), poussée sous l'étiquette de l'API.
pousser sinistres-worker sinistres-api
ligne "même étiquette, autre image" "$(cosign verify --key cosign.pub "${VERIF[@]}" "$REG/ddd/sinistres-api:$VERSION" 2>&1 | verdict)"
ligne "la bonne image, par empreinte" "$(cosign verify --key cosign.pub "${VERIF[@]}" "$IMAGE" 2>&1 | verdict)"
mkdir -p "$W/autre" && (cd "$W/autre" && MDP="" podman run --rm --user 0 -v "$W/autre:/w:Z" -w /w -e COSIGN_PASSWORD= \
  ghcr.io/sigstore/cosign/cosign:v3.1.7 generate-key-pair >/dev/null 2>&1)
ligne "la bonne image, une autre clé" "$(cosign verify --key autre/cosign.pub "${VERIF[@]}" "$IMAGE" 2>&1 | verdict)"
