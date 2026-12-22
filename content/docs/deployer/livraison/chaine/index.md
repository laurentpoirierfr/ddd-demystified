---
title: "VIII.6.1 Une chaîne qui vérifie tout"
weight: 1
---

# VIII.6.1 Une chaîne qui vérifie tout

## Ce que l'auteur faisait à la main

Avant chaque version, l'auteur lançait `make exemples` (formatage,
`go vet`, tests) et golangci-lint, module par module. Un oubli passait
inaperçu, et un test qui ne marchait que sur son poste aussi : un fichier
généré et jamais commité, une image déjà en cache.

Une **chaîne d'intégration continue** fait ces gestes sur une machine
neuve, à chaque poussée et à chaque pull request, et refuse le changement
si l'un d'eux échoue. Celle du livre est un workflow GitHub Actions,
[`.github/workflows/exemples.yml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/.github/workflows/exemples.yml),
en trois travaux parallèles :

| Travail | Ce qu'il fait | Échoue si |
|---|---|---|
| `tests` | `make exemples` : gofmt, `go vet` et `go test` sur les 15 modules, Testcontainers compris | un fichier mal formaté, un test rouge |
| `analyse` | golangci-lint et govulncheck, pour chacun des 5 services | un avertissement, une vulnérabilité atteignable |
| `images` | les 7 images, Trivy, la nomenclature | une vulnérabilité haute ou critique déjà corrigée en amont |

Avant de l'écrire, le livre a vérifié qu'un clone neuf passe ses tests :
`make exemples`, lancé dans une copie de travail vide (`git worktree`),
termine sans erreur. Rien ne dépend de fichiers restés sur le poste.

```yaml
jobs:
  tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.work
      - name: Formatage, go vet et tests
        run: make exemples
```

Les actions sont désignées par l'empreinte de leur commit, et non par une
étiquette comme `v7`. Une action reçoit le code du dépôt et ses secrets ;
une étiquette se déplace, et un compte compromis peut la faire pointer
vers un autre code. Le commentaire garde la version lisible, pour le
lecteur et pour Renovate (page [VIII.6.3](../mises-a-jour/)).

## govulncheck : ce qui est vraiment appelé

Une alerte de sécurité nomme un module et une version. Mais un service
qui importe le module sans appeler la fonction fautive n'est pas exposé.
**govulncheck** confronte la base de vulnérabilités de Go au graphe
d'appels du programme : il ne signale que ce que le code peut atteindre,
avec le chemin d'appel.

La démonstration, [`demo.sh`](demo.sh), lance govulncheck sur les cinq
services, d'abord avec le Go du poste :

```text
== govulncheck, avec le Go du poste
  go version                         : go1.27.4
  contrats                           : 6, dans la bibliothèque standard
  sinistres                          : 6, dans la bibliothèque standard
  espace-assure                      : 6, dans la bibliothèque standard
  indemnisation                      : 6, dans la bibliothèque standard
  menu                               : 6, dans la bibliothèque standard
```

Six vulnérabilités, toutes dans la bibliothèque standard, et aucune dans
les modules importés : trois dans `net/http`, une dans sa partie HTTP/2,
une dans `mime/multipart` et une dans `encoding/json`. Pour chacune,
govulncheck donne des chemins d'appel depuis le code du service : chez
Sinistres, `runner.HTTPServer` appelle `http.Server.Serve`, qui atteint
le serveur HTTP/2 et la lecture des formulaires multipart ;
`commandes.Encode` appelle `json.Marshal`. Ce sont des chemins possibles
dans le graphe d'appels, et non la preuve qu'une requête les emprunte :
govulncheck penche du côté de la prudence. Toutes sont corrigées dans
Go 1.27.5.

## Une version de Go, au même endroit

Le poste avait Go 1.27.4 ; l'image `golang:1.27` contenait déjà 1.27.5 ;
la chaîne aurait pris ce que GitHub installe par défaut. Trois versions
pour un même code. Le livre fixe la version dans `go.work`, par la
directive `toolchain` :

```conf
go 1.27.4

toolchain go1.27.5
```

La directive `go` reste le minimum exigé par les modules ; `toolchain`
dit avec quel Go compiler. Sur le poste, la commande `go` télécharge et
lance cette version d'elle-même (`GOTOOLCHAIN=auto`, la valeur par
défaut) ; dans la chaîne, `setup-go` la lit dans `go.work`. Même
commande, même résultat :

```text
== govulncheck, avec la chaîne d'outils de go.work
  toolchain (go.work)                : go1.27.5
  go version                         : go1.27.5
  contrats                           : aucune
  sinistres                          : aucune
  espace-assure                      : aucune
  indemnisation                      : aucune
  menu                               : aucune
```

> [!NOTE]
> `go.work` ne sert qu'au développement : les modules sont aussi compilés
> seuls (`GOWORK=off`), comme dans les Dockerfile. C'est l'image de base
> du Dockerfile qui fixe alors le Go des images ; la page suivante
> l'épingle, et vérifie que le binaire de chaque image a bien été compilé
> avec Go 1.27.5.

## Trivy : ce que contient l'image

govulncheck regarde le code. **Trivy** regarde l'image : les paquets
Debian de l'image distroless, et les modules Go inscrits dans le binaire
(la commande `go version -m` les liste). Il ne sait pas ce qui est
appelé, mais il voit tout ce qui est livré, y compris ce que govulncheck
ne couvre pas.

Le premier passage a trouvé cinq vulnérabilités hautes dans l'image
d'Indemnisation, et aucune dans les six autres
([`resultats-avant.txt`](resultats-avant.txt)) :

```text
== Trivy, l'image indemnisation
  github.com/klauspost/compress v1.18.5 → 1.18.7 (HIGH)
  github.com/klauspost/compress v1.18.5 → 1.20.2 (HIGH)
  golang.org/x/net v0.59.0 → 0.60.0 (HIGH)
  golang.org/x/net v0.59.0 → 0.62.0 (HIGH)
  golang.org/x/net v0.59.0 → 0.64.0 (HIGH)
```

Deux modules indirects, tirés par le client NATS et par l'exportateur
OpenTelemetry, qu'Indemnisation
n'avait pas mis à jour depuis sa création, quand Contrats et Sinistres
avaient suivi. govulncheck ne les signalait pas : le code n'atteint pas
les fonctions fautives. Faut-il les corriger quand même ? Oui, quand la
correction est une mise à jour de version corrective : elle coûte moins
qu'une analyse qui démontre, pour chaque alerte, qu'elle ne s'applique
pas, et qu'il faudrait refaire à chaque changement de code. La chaîne ne
retient donc que les vulnérabilités **déjà corrigées en amont**
(`ignore-unfixed`) : celles-là, une mise à jour suffit.

Après `go get` des deux modules et une nouvelle construction, la
démonstration donne, pour les sept images :

```text
== Les images, depuis des bases épinglées
  docker.io/library/golang:1.27.5 @ sha256:3e9fdd830830…
  docker.io/library/node:24.24.0-alpine @ sha256:deb5d6677935…
  gcr.io/distroless/static-debian13:nonroot @ sha256:8ce6dd87e982…
  contrats-api                       : go1.27.5, govulncheck : aucune, Trivy : 0
  contrats-worker                    : go1.27.5, govulncheck : aucune, Trivy : 0
  sinistres-api                      : go1.27.5, govulncheck : aucune, Trivy : 0
  sinistres-worker                   : go1.27.5, govulncheck : aucune, Trivy : 0
  indemnisation                      : go1.27.5, govulncheck : aucune, Trivy : 0
  espace-assure                      : go1.27.5, govulncheck : aucune, Trivy : 0
  menu                               : go1.27.5, govulncheck : aucune, Trivy : 0
```

govulncheck tourne ici en mode binaire (`-mode=binary`) : il lit le
binaire extrait de l'image, sans les sources. C'est la vérification qui
compte pour le cluster : ce qui tourne, et non ce qui est dans le dépôt.

## Ce que la chaîne ne fait pas

Elle ne publie rien. Les images construites restent sur la machine de la
chaîne, et ne servent qu'à l'analyse. Publier dans un registre, signer,
puis déployer, c'est l'objet de la page suivante, et la décision de
chaque équipe : un registre d'entreprise, une clé gardée dans un coffre.

Elle ne remplace pas non plus les tests du cluster : les politiques
réseau, les comptes des bus et l'observabilité (chapitres VIII.4 et
VIII.5) se vérifient dans un cluster, par les démonstrations du livre.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
