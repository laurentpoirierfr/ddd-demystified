---
title: "VIII.1.3 Des images reproductibles"
weight: 3
---

# VIII.1.3 Des images reproductibles

Une image reproductible se reconstruit à l'identique à partir des mêmes
sources. C'est ce qui permet de vérifier qu'une image en production vient
bien du commit annoncé : on la reconstruit, on compare les empreintes.
Trois choses l'en empêchent : une date, une étiquette qui bouge, et un
cache qui ment. La démonstration ([`demo.sh`](demo.sh), sortie complète
dans [`resultats.txt`](resultats.txt)) les prend une à une.

## Une date dans l'image

La démonstration construit deux fois l'image du menu, à partir de rien
(`--no-cache`), puis deux fois encore avec la fonction `construire` du
chapitre, qui fixe l'horodatage :

```text
== Deux constructions du menu, à partir de rien
  sans horodatage fixé, n° 1 : image 64587867fd42, binaire a542bd89cd4f, créée le 2026-12-22 11:06
  sans horodatage fixé, n° 2 : image a2adb9bb242f, binaire a542bd89cd4f, créée le 2026-12-22 11:07
  horodatage du dernier commit, n° 1 : image ccb7d60d6acd, binaire a542bd89cd4f, créée le 2026-12-22 10:38
  horodatage du dernier commit, n° 2 : image ccb7d60d6acd, binaire a542bd89cd4f, créée le 2026-12-22 10:38
```

Le **binaire** est le même aux quatre constructions. Go compile de façon
reproductible tant que la version de Go, les sources et les options sont
les mêmes ; `-trimpath` retire les chemins du poste de construction. L'**image**,
elle, change à chaque fois : sa configuration porte la date de
construction, et les fichiers de ses couches aussi. Deux images sans un
octet de code différent ont deux empreintes.

La correction : dater l'image du **dernier commit du module**, pas de
l'instant de la construction. Podman le fait avec `--timestamp`, que
`construire` reçoit de git :

```bash
podman build --timestamp "$(git log -1 --format=%ct -- "exemples/$module")" …
```

Avec Docker (BuildKit), l'équivalent est la variable `SOURCE_DATE_EPOCH`
avec `--output type=image,rewrite-timestamp=true`. Les deux images
reconstruites ont alors la même empreinte, et elle ne change qu'avec un
commit du module.

## Une étiquette qui bouge

Les Dockerfile du livre partent de deux étiquettes : `golang:1.27` pour
compiler, `distroless/static-debian13:nonroot` pour l'image finale. Une
étiquette est un nom, pas un contenu :

```text
== Les images de base, derrière leurs étiquettes
  docker.io/library/golang:1.27 → sha256:187ee4553ae5…
  gcr.io/distroless/static-debian13:nonroot → sha256:89e00a7e78df…
  golang:1.27 contient aujourd'hui Go 1.27.5
```

`golang:1.27` désigne aujourd'hui Go 1.27.5 ; à la prochaine version
corrective, la même étiquette désignera Go 1.27.6, et le même Dockerfile
produira un autre binaire. C'est voulu en partie : la version corrective
apporte des correctifs de sécurité : à l'écriture de ce chapitre,
`govulncheck` signalait six vulnérabilités de la bibliothèque standard de
Go 1.27.4, corrigées en 1.27.5. Mais la
reconstruction d'une image ancienne ne donne plus la même image.

La réponse habituelle est d'**épingler l'image de base par son empreinte**
(`FROM golang:1.27@sha256:187ee…`) et de confier à un robot (Renovate,
Dependabot) la proposition d'une nouvelle empreinte, qui passe en revue
comme un changement de code. Ce chapitre garde les étiquettes ; le
chapitre [VIII.6](../../livraison/origine/) (la livraison continue)
épingle les images de base, et confie leur mise à jour à Renovate.

## Un cache qui ment

Le premier essai de ce chapitre a échoué. L'image de Contrats ne se
construisait plus :

```conf
internal/platform/httpmw/tracing.go:7:2: no required module provides package
  go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp
```

Le module était pourtant dans `go.mod`, et la construction marchait hors
conteneur. La cause était dans les Dockerfile, hérités des squelettes :
ils montaient un **cache de modules** partagé entre les constructions
(`RUN --mount=type=cache,target=/go/pkg/mod`). Podman le range sous
`/var/tmp`. Le système efface de `/var/tmp`, après trente jours
(`systemd-tmpfiles`), les fichiers qui n'ont pas changé. Or les fichiers
d'un module Go gardent la date de leur archive, souvent ancienne. Les
fichiers ont donc disparu, et les dossiers sont restés.

La démonstration rejoue l'incident dans un dossier jetable, avec un petit
programme qui importe `github.com/google/uuid` :

```text
== Le piège du cache de modules, rejoué
  construction : ok
  le nettoyage efface les fichiers du module, pas son dossier : 0 fichier(s), 3 dossier(s)
  construction : main.go:6:2: no required module provides package github.com/google/uuid; to add it:
  go mod verify : github.com/google/uuid v1.6.0: dir has been modified (github.com/google/uuid@v1.6.0)
  après go clean -modcache (module téléchargé à nouveau) : main.go:6:2: no required module provides package github.com/google/uuid; to add it:
  après go clean -cache aussi : ok
```

Go fait confiance à un module déjà extrait : il ne le vérifie pas à chaque
construction. `go mod verify` le fait, et trouve le dossier modifié. Plus
surprenant : retélécharger le module ne suffit pas. Le **cache de
compilation** garde un index de chaque module, calculé sur le dossier
tronqué, et Go le croit encore. Il faut vider les deux caches.

Les Dockerfile du livre ne montent donc plus aucun cache Go. Les modules
sont téléchargés dans une couche de l'image de construction, qui ne change
qu'avec `go.mod` ou `go.sum` :

```dockerfile
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath …
```

La construction est un peu plus lente quand le code change : tout se
recompile. Mais elle ne dépend plus que de ce qui est dans l'image. Un
cache monté est une entrée de la construction qui n'est écrite nulle
part, ni dans le dépôt ni dans l'image. Pour une construction
reproductible, l'intégration continue construit sans cache, comme la
démonstration.

> [!NOTE]
> **Votre cache est peut-être dans le même état.** Le cache de modules
> monté par Podman (`/var/tmp/buildah-cache-<uid>`) sert à toutes les
> constructions du compte, pas seulement à celles du livre. Si une autre
> construction échoue de la même façon, le plus simple est de supprimer
> ce cache : il se reconstitue au téléchargement suivant.

## Ce qu'il faut retenir du chapitre

- **Une image contient tout ce qu'on y met** : l'image naïve embarque le
  compilateur, les sources, un shell, des centaines de paquets et leurs
  vulnérabilités connues. Deux étapes et une image distroless n'en
  gardent que le binaire.
- **Une image par service, sans configuration** : le binaire est le même
  partout ; la configuration et les secrets viennent de l'environnement,
  et le service refuse de démarrer sans ce qui lui manque.
- **Analyser l'image et le code** : Trivy lit les versions de tout ce que
  contient l'image ; `govulncheck` suit les appels du code jusqu'aux
  fonctions vulnérables. Le premier dit ce qui est présent, le second ce
  qui est atteint.
- **Reproductible, c'est dater l'image de ses sources** : le binaire Go
  l'est déjà ; l'image le devient avec l'horodatage du dernier commit. Une
  étiquette de base qui bouge, elle, s'épingle par son empreinte.
- **Un cache est une entrée cachée** : celui des modules, tronqué par le
  nettoyage du système, a cassé la construction ; celui de compilation a
  gardé l'erreur. Une construction fiable ne dépend que du dépôt.
