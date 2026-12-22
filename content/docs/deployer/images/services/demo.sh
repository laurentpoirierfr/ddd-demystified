#!/usr/bin/env bash
# Chapitre VIII.1.2 : une image par service. Les sept images du système,
# ce que le binaire dit de lui-même, la configuration qui vient de
# l'environnement, et les images chargées dans le cluster minikube du livre.
#   ./demo.sh > resultats.txt
# Nécessite Podman, Go, jq, et minikube avec le profil ddd-demystified démarré.
. "$(dirname "$0")/../../images.sh"
TRAVAIL=$(mktemp -d)
trap 'rm -rf "$TRAVAIL"' EXIT
col() { printf '%s%*s' "$1" $(($2 - ${#1})) ''; }

construire_tout || exit 1

echo "== Les images du système"
echo "  $(col image 38) $(col taille 9) $(col utilisateur 16) port"
for n in "${ORDRE[@]}"; do
  i=$REGISTRE/$n:$VERSION
  echo "  $(col "$i" 38) $(col "$(taille "$i")" 9) $(col "$(podman image inspect --format '{{.Config.User}}' "$i")" 16) $(podman image inspect --format '{{range $p, $_ := .Config.ExposedPorts}}{{$p}} {{end}}' "$i")"
done
echo
echo "== Ce que le binaire de contrats-api dit de lui-même (go version -m)"
fichier "$REGISTRE/contrats-api:$VERSION" /app/app "$TRAVAIL/app"
go version -m "$TRAVAIL/app" >"$TRAVAIL/m.txt"
awk -F'\t' '$2 == "path" || $2 == "mod" {print "  " $2 " " $3} $2 == "build" && $3 ~ /^(-trimpath|CGO_ENABLED|GOARCH|GOOS)/ {print "  build " $3}' "$TRAVAIL/m.txt"
echo "  go $(head -1 "$TRAVAIL/m.txt" | awk '{print $2}'), $(grep -c "$(printf '\tdep\t')" "$TRAVAIL/m.txt") dépendances, chacune avec sa version et son empreinte"
echo
echo "== La configuration vient de l'environnement"
echo "  sans rien :"
# cles : les clés choisies de -print-config, avec leur section (postgres.url).
cles() {
  awk -v voulu="$1" '/^[a-z]/ {section = $1; sub(":", "", section)}
    /^  [a-z_]+:/ {cle = $1; sub(":", "", cle); if (index(" " voulu " ", " " section "." cle " ")) {sub(/^ +/, ""); print "    " section "." $0}}
    /invalid configuration|required$/ {print "    " $0}'
}
podman run --rm --read-only --cap-drop=ALL --security-opt no-new-privileges "$REGISTRE/contrats-api:$VERSION" -print-config 2>&1 |
  cles "postgres.url postgres.auto_migrate telemetry.enabled"
echo "  avec POSTGRES_URL et TELEMETRY_ENABLED :"
podman run --rm --read-only --cap-drop=ALL --security-opt no-new-privileges \
  -e POSTGRES_URL='postgres://contrats:s3cret@postgres:5432/contrats' -e TELEMETRY_ENABLED=true \
  "$REGISTRE/contrats-api:$VERSION" -print-config 2>&1 | cles "postgres.url telemetry.enabled"
echo "  variables d'environnement inscrites dans les images :"
for n in "${ORDRE[@]}"; do
  podman image inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$REGISTRE/$n:$VERSION" | grep -v '^PATH=\|^$' | sed "s/^/    $(col "$n" 17) /"
done
echo
echo "== Dans le cluster minikube ($PROFIL)"
for n in "${ORDRE[@]}"; do charger "$n" || { echo "chargement de $n impossible" >&2; exit 1; }; done
minikube -p "$PROFIL" image ls 2>/dev/null | grep "^$REGISTRE/" | sort | sed 's/^/  /'
