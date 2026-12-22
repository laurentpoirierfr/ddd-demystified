#!/usr/bin/env bash
# Chapitre VIII.1.1 : ce qu'il y a dans une image. L'API Contrats dans une
# image naïve (l'image de Go, les sources, le binaire compilé dedans), puis
# dans l'image du livre (deux étapes, distroless) ; ce que chacune contient,
# et les vulnérabilités connues que Trivy y trouve.
#   ./demo.sh > resultats.txt
# Nécessite Podman, jq, et un accès au réseau (images de base, base de Trivy).
. "$(dirname "$0")/../../images.sh"
ICI=$(cd "$(dirname "$0")" && pwd)
TRAVAIL=$(mktemp -d)
trap 'rm -rf "$TRAVAIL"' EXIT
NAIVE=$REGISTRE/contrats-api:naif
LIVRE=$REGISTRE/contrats-api:$VERSION

podman build -q -f "$ICI/Dockerfile.naif" -t "$NAIVE" "$RACINE/exemples/contrats" >/dev/null 2>&1 || exit 1
construire contrats-api || exit 1

# ligne LIBELLÉ NAÏVE LIVRE (largeurs comptées en caractères)
col() { printf '%s%*s' "$1" $(($2 - ${#1})) ''; }
ligne() { echo "  $(col "$1" 27) $(col "$2" 20) $3"; }
# present IMAGE NOM COMMANDE… : NOM si la commande s'exécute dans l'image, « aucun » sinon.
present() { podman run --rm --entrypoint "$3" "$1" "${@:4}" >/dev/null 2>&1 && echo "$2" || echo "aucun"; }

for image in "$NAIVE" "$LIVRE"; do
  analyser "$image" "$TRAVAIL" >"$TRAVAIL/$(basename "$image").json" || exit 1
done
paquets() { jq '[.Results[] | select(.Class == "os-pkgs") | .Packages | length] | add' "$TRAVAIL/$(basename "$1").json"; }

echo "== Ce que contient chaque image"
ligne "" "naïve" "du livre"
ligne "taille" "$(taille "$NAIVE")" "$(taille "$LIVRE")"
ligne "utilisateur" "$(podman run --rm --entrypoint id "$NAIVE" -un)" "$(podman image inspect --format '{{.Config.User}}' "$LIVRE")"
ligne "paquets Debian installés" "$(paquets "$NAIVE")" "$(paquets "$LIVRE")"
ligne "un shell" "$(present "$NAIVE" /bin/sh /bin/sh -c true)" "$(present "$LIVRE" /bin/sh /bin/sh -c true)"
ligne "un gestionnaire de paquets" "$(present "$NAIVE" apt-get apt-get --version)" "$(present "$LIVRE" apt-get apt-get --version)"
ligne "le compilateur Go" "$(podman run --rm --entrypoint go "$NAIVE" version | awk '{print $3}')" "$(present "$LIVRE" go go version)"
ligne "les sources" "$(podman run --rm --entrypoint sh "$NAIVE" -c 'find /src -name "*.go" | wc -l') fichiers .go" "aucune"
configs_livre=aucun
fichier "$LIVRE" /app/configs "$TRAVAIL/configs" 2>/dev/null && configs_livre=$(ls "$TRAVAIL/configs" | wc -l)
ligne "fichiers de configuration" "$(podman run --rm --entrypoint sh "$NAIVE" -c 'ls /src/configs | wc -l')" "$configs_livre"
echo
echo "== Les vulnérabilités connues (Trivy, base du jour)"
for image in "$NAIVE" "$LIVRE"; do
  r="$TRAVAIL/$(basename "$image").json"
  echo "  $image"
  jq -r '.Results[] | select(.Class == "os-pkgs") | "    paquets \(.Type) : \((.Vulnerabilities // []) | length) vulnérabilité(s)"' "$r"
  jq -r '[.Results[] | select(.Class == "os-pkgs") | .Vulnerabilities[]?.Severity] | group_by(.) | map("\(.[0]) \(length)") | if length > 0 then "      dont " + join(", ") else empty end' "$r"
  jq -r '[.Results[] | select(.Type == "gobinary")] | "    binaires Go : \(length), \([.[].Vulnerabilities // [] | length] | add // 0) vulnérabilité(s)"' "$r"
done
