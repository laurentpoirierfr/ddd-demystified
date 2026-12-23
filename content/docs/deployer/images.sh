# Les images du système (chapitre VIII.1), à sourcer. Une image par service,
# construite par Podman à partir du Dockerfile de son module :
#
#   construire NOM [ARG_PODMAN…]   une image, localhost/ddd/NOM:$VERSION
#   construire_tout                les sept images
#   empreinte NOM                  l'identifiant de l'image (sha256 de sa configuration)
#
# L'horodatage des images est celui du dernier commit du module : deux
# constructions des mêmes sources donnent la même image (chapitre VIII.1.3).
# Avec Docker, l'équivalent est SOURCE_DATE_EPOCH et
# --output type=image,rewrite-timestamp=true (BuildKit).

RACINE=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
# La version du système : 1.0.0 jusqu'au chapitre VIII.6, 1.1.0 depuis
# VIII.7 (la garantie dommages électriques et la vétusté), 1.2.0 depuis
# VIII.9 (le journal d'audit de Sinistres scellé par lots), 1.2.1 depuis
# VIII.10 (les numéros de sinistre au-delà du millionième).
VERSION=${VERSION:-1.2.1}
REGISTRE=localhost/ddd

# IMAGES : nom → module et arguments de construction.
declare -A IMAGES=(
  [contrats-api]="contrats APP=api PORT=8080"
  [contrats-worker]="contrats APP=worker PORT=8081"
  [sinistres-api]="sinistres APP=api PORT=8080"
  [sinistres-worker]="sinistres APP=worker PORT=8081"
  [indemnisation]="indemnisation"
  [espace-assure]="espace-assure APP=bff"
  [menu]="menu"
)
ORDRE=(contrats-api contrats-worker sinistres-api sinistres-worker indemnisation espace-assure menu)

construire() {
  local nom=$1 module rest args=() a journal
  shift
  read -r module rest <<<"${IMAGES[$nom]}"
  for a in $rest; do args+=(--build-arg "$a"); done
  journal=$(mktemp)
  if ! podman build -q "${args[@]}" --build-arg VERSION="$VERSION" \
    --timestamp "$(git -C "$RACINE" log -1 --format=%ct -- "exemples/$module")" \
    -t "$REGISTRE/$nom:$VERSION" "$@" "$RACINE/exemples/$module" >/dev/null 2>"$journal"; then
    tail -n 20 "$journal" >&2; rm -f "$journal"; return 1
  fi
  rm -f "$journal"
}

construire_tout() {
  local n
  for n in "${ORDRE[@]}"; do construire "$n" "$@" || return 1; done
}

empreinte() { podman image inspect --format '{{.Id}}' "$REGISTRE/$1:$VERSION"; }

# taille NOM : la taille de l'image, en Mo (10^6 octets).
taille() { podman image inspect --format '{{.Size}}' "$1" | awk '{printf "%.1f Mo", $1 / 1e6}'; }

# fichier IMAGE CHEMIN DEST : copie un fichier hors d'une image sans shell
# (distroless), par un conteneur créé et jamais démarré.
fichier() {
  local c r
  c=$(podman create "$1")
  podman cp "$c:$2" "$3" >/dev/null 2>&1
  r=$?
  podman rm "$c" >/dev/null
  return $r
}

TRIVY=docker.io/aquasec/trivy:0.77.0
# analyser IMAGE DOSSIER : les vulnérabilités connues de l'image, en JSON
# (Trivy, dans un conteneur ; sa base est gardée dans DOSSIER/cache).
analyser() {
  local tar
  tar="$2/$(echo "$1" | tr '/:' '__').tar"
  podman save -q -o "$tar" "$1"
  podman run --rm -v "$2:/w:Z" "$TRIVY" image --quiet --cache-dir /w/cache \
    --input "/w/$(basename "$tar")" --list-all-pkgs --format json 2>/dev/null
  rm -f "$tar"
}

# charger NOM : met l'image dans le cluster minikube du livre (profil
# ddd-demystified), par une archive : minikube ne lit pas le stockage de
# Podman.
PROFIL=${PROFIL:-ddd-demystified}
charger() {
  local tar
  tar=$(mktemp --suffix=.tar)
  podman save -q -o "$tar" "$REGISTRE/$1:$VERSION" && minikube -p "$PROFIL" image load "$tar" >/dev/null 2>&1
  local r=$?
  rm -f "$tar"
  return $r
}
