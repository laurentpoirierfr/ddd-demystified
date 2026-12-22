---
title: "VIII.1.1 Ce qu'il y a dans une image"
weight: 1
---

# VIII.1.1 Ce qu'il y a dans une image

## L'image qui marche du premier coup

Une image de conteneur est une pile de couches de fichiers, plus une
configuration : l'utilisateur, la commande à lancer, les variables
d'environnement. La façon la plus courte d'en faire une pour l'API
Contrats part de l'image officielle de Go :

```dockerfile
FROM docker.io/library/golang:1.27
WORKDIR /src
COPY . .
RUN go build -o /usr/local/bin/contrats-api ./cmd/api
CMD ["contrats-api"]
```

Elle se construit, elle démarre, elle sert l'API. Mais tout ce qui a servi
à compiler reste dans l'image : le compilateur, les sources, l'outillage
de Debian sur lequel repose l'image de Go.

## Deux étapes

Le Dockerfile du livre
([`exemples/contrats/Dockerfile`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/Dockerfile))
sépare la compilation de l'exécution. La première étape compile dans
l'image de Go ; la seconde ne reprend que le binaire, dans une image
**distroless** : quelques fichiers de base (certificats, fuseaux horaires,
un utilisateur sans privilège), sans shell ni gestionnaire de paquets.

```dockerfile
FROM docker.io/library/golang:${GO_VERSION} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w …" -o /out/app ./cmd/${APP}

FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /app
COPY --from=build /out/app /app/app
USER nonroot:nonroot
ENTRYPOINT ["/app/app"]
```

Trois options du compilateur rendent la chose possible. `CGO_ENABLED=0`
produit un binaire statique, qui tourne sans bibliothèque C : l'image
`static` lui suffit. `-trimpath` retire les chemins du poste de
construction. `-s -w` retire les symboles de débogage.

## Les deux images, côte à côte

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) construit les deux images de l'API
Contrats, puis regarde ce qu'elles contiennent :

```text
== Ce que contient chaque image
                              naïve                du livre
  taille                      1663,7 Mo            31,4 Mo
  utilisateur                 root                 nonroot:nonroot
  paquets Debian installés    208                  6
  un shell                    /bin/sh              aucun
  un gestionnaire de paquets  apt-get              aucun
  le compilateur Go           go1.27.5             aucun
  les sources                 78 fichiers .go      aucune
  fichiers de configuration   5                    aucun
```

Cinquante fois moins lourde, l'image du livre se télécharge en une
seconde sur chaque nœud du cluster. Mais la taille n'est pas l'essentiel.
Ce qui compte, c'est ce qu'un intrus trouverait une fois entré dans le
conteneur, par une faille de l'API par exemple. Dans l'image naïve, il est
`root`, il a un shell, `apt-get` pour installer ses outils, un compilateur
pour fabriquer les siens, et les sources pour chercher la faille suivante.
Dans l'image du livre, il n'a qu'un binaire, celui qu'il vient d'attaquer,
et un utilisateur sans droit. La dernière ligne, la configuration, est le
sujet de la page suivante.

L'absence de shell a un prix : on ne peut plus entrer dans le conteneur
pour regarder (`kubectl exec … sh` échoue). Kubernetes offre pour cela des
conteneurs éphémères de débogage (`kubectl debug`), qui s'attachent au pod
avec leurs propres outils, le temps de l'enquête.

## Ce que l'analyse y trouve

[Trivy](https://trivy.dev) compare chaque paquet et chaque module Go d'une
image à une base de vulnérabilités connues. La démonstration le lance sur
les deux images :

```text
== Les vulnérabilités connues (Trivy, base du jour)
  localhost/ddd/contrats-api:naif
    paquets debian : 1797 vulnérabilité(s)
      dont CRITICAL 2, HIGH 149, LOW 963, MEDIUM 664, UNKNOWN 19
    binaires Go : 11, 0 vulnérabilité(s)
  localhost/ddd/contrats-api:1.0.0
    paquets debian : 0 vulnérabilité(s)
    binaires Go : 1, 0 vulnérabilité(s)
```

L'API n'appelle aucun de ces 208 paquets Debian. Mais ils sont dans
l'image : chaque rapport d'analyse les liste, chaque alerte demande qu'on
vérifie qu'elle ne s'applique pas, et un intrus peut s'en servir. L'image
du livre n'en a plus que six, sans vulnérabilité connue ce jour-là. Les
onze binaires Go de l'image naïve sont l'API et l'outillage de Go.

Le chiffre dépend du jour : la base de Trivy s'enrichit chaque jour, et
une image sans vulnérabilité connue aujourd'hui en aura demain. C'est
pourquoi l'analyse se refait à chaque construction et chaque jour sur les
images déployées (chapitre VIII.6).

> [!NOTE]
> **Constaté en écrivant ce chapitre.** La première analyse de l'image du
> livre a trouvé deux vulnérabilités dans le binaire de l'API, l'une
> élevée, l'autre moyenne, dans le module `golang.org/x/net` v0.63.0,
> corrigées en v0.64.0. `govulncheck`, l'outil de l'équipe Go, qui suit les appels
> du code jusqu'aux fonctions vulnérables, ne les signalait pas : l'API
> n'appelle pas ces fonctions. Les deux outils se complètent. Trivy dit ce
> qui est **présent** dans l'image ; `govulncheck` dit ce qui est
> **atteint** par le code. Le module est passé en v0.64.0 dans Contrats,
> Sinistres et le BFF, et la démonstration tourne après cette correction.
