#!/usr/bin/env bash
# Chapitre VIII.1.3 : des images reproductibles. Deux constructions de
# l'image du menu, sans puis avec un horodatage fixé ; les images de base
# derrière leurs étiquettes ; et le piège du cache de modules, rejoué dans un
# dossier jetable.
#   ./demo.sh > resultats.txt
# Nécessite Podman, Go, sha256sum, et un accès au réseau (proxy des modules Go).
. "$(dirname "$0")/../../images.sh"
TRAVAIL=$(mktemp -d)
trap 'chmod -R u+w "$TRAVAIL"; rm -rf "$TRAVAIL"' EXIT
court() { echo "${1#sha256:}" | cut -c1-12; }
binaire() { fichier "$1" /app/menu "$TRAVAIL/b" && sha256sum "$TRAVAIL/b" | cut -c1-12; }
MENU=$RACINE/exemples/menu

echo "== Deux constructions du menu, à partir de rien"
for i in 1 2; do
  podman build -q --no-cache -t "$REGISTRE/menu:libre$i" "$MENU" >/dev/null 2>&1 || exit 1
done
for i in 1 2; do
  echo "  sans horodatage fixé, n° $i : image $(court "$(podman image inspect --format '{{.Id}}' "$REGISTRE/menu:libre$i")"), binaire $(binaire "$REGISTRE/menu:libre$i"), créée le $(podman image inspect --format '{{.Created.Format "2006-01-02 15:04"}}' "$REGISTRE/menu:libre$i")"
done
for i in 1 2; do
  construire menu --no-cache || exit 1
  podman tag "$REGISTRE/menu:$VERSION" "$REGISTRE/menu:fige$i"
done
for i in 1 2; do
  echo "  horodatage du dernier commit, n° $i : image $(court "$(podman image inspect --format '{{.Id}}' "$REGISTRE/menu:fige$i")"), binaire $(binaire "$REGISTRE/menu:fige$i"), créée le $(podman image inspect --format '{{.Created.Format "2006-01-02 15:04"}}' "$REGISTRE/menu:fige$i")"
done
podman rmi -f "$REGISTRE/menu:libre1" "$REGISTRE/menu:libre2" "$REGISTRE/menu:fige1" "$REGISTRE/menu:fige2" >/dev/null
echo
echo "== Les images de base, derrière leurs étiquettes"
for b in docker.io/library/golang:1.27 gcr.io/distroless/static-debian13:nonroot; do
  echo "  $b → $(podman image inspect --format '{{.Digest}}' "$b" | cut -c1-19)…"
done
echo "  golang:1.27 contient aujourd'hui Go $(podman image inspect --format '{{range .Config.Env}}{{println .}}{{end}}' docker.io/library/golang:1.27 | sed -n 's/^GOLANG_VERSION=//p')"
echo
echo "== Le piège du cache de modules, rejoué"
mkdir -p "$TRAVAIL/app"
cd "$TRAVAIL/app" || exit 1
export GOMODCACHE=$TRAVAIL/mod GOCACHE=$TRAVAIL/cache GOFLAGS=-modcacherw GOWORK=off
cat >main.go <<'GO'
package main

import (
	"fmt"

	"github.com/google/uuid"
)

func main() { fmt.Println(uuid.NewSHA1(uuid.NameSpaceURL, []byte("H-1042"))) }
GO
go mod init exemple >/dev/null 2>&1 && go get github.com/google/uuid@v1.6.0 >/dev/null 2>&1
go build -o app . && echo "  construction : ok"
DOSSIER=$GOMODCACHE/github.com/google/uuid@v1.6.0
find "$DOSSIER" -type f -delete
echo "  le nettoyage efface les fichiers du module, pas son dossier : $(find "$DOSSIER" -type f | wc -l) fichier(s), $(find "$DOSSIER" -type d | wc -l) dossier(s)"
go clean -cache
go build -o app . 2>&1 | head -1 | sed 's/^/  construction : /'
go mod verify 2>&1 | head -1 | sed "s|$TRAVAIL/mod/||; s/^/  go mod verify : /"
go clean -modcache
go build -o app . 2>&1 | grep -v '^go: downloading' | head -1 | sed 's/^/  après go clean -modcache (module téléchargé à nouveau) : /'
go clean -cache
if go build -o app . >/dev/null 2>&1; then echo "  après go clean -cache aussi : ok"; else echo "  après go clean -cache aussi : échec"; fi
