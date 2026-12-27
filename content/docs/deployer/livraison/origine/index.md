---
title: "VIII.6.2 Des images dont on connaît l'origine"
weight: 2
---

# VIII.6.2 Des images dont on connaît l'origine

## Épingler les images de base

Le chapitre VIII.1 l'avait noté : `golang:1.27` est un nom, pas un
contenu. Le jour de ce chapitre, il désignait Go 1.27.5 ; à la prochaine
version corrective, le même Dockerfile compilera avec un autre Go. Les
cinq Dockerfile du livre épinglent maintenant leurs trois images de base
par empreinte :

```dockerfile
FROM docker.io/library/golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS build
…
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
```

Quand une référence porte une étiquette et une empreinte, c'est
l'empreinte qui décide : le registre sert ce contenu-là, ou rien.
L'étiquette reste pour le lecteur, et pour Renovate, qui saura proposer
la prochaine empreinte (page [VIII.6.3](../mises-a-jour/)). L'argument
`GO_VERSION` a disparu des Dockerfile : une version qui se change d'un
côté sans changer l'empreinte de l'autre serait un piège.

> [!NOTE]
> L'empreinte d'une image multi-architecture est celle de son index : une
> seule empreinte pour amd64 et arm64, et chaque machine en tire sa
> variante. C'est celle-là qu'il faut épingler, et non celle de
> la variante d'une seule architecture.

## Une étiquette, une empreinte

En production, le cluster ne tire pas les images du poste : il les tire
d'un registre. Le registre stocke chaque image sous son empreinte, le
hachage SHA-256 de son manifeste, et lui associe des étiquettes. Une
étiquette se déplace ; une empreinte désigne un contenu, et un seul.

La démonstration, [`demo.sh`](demo.sh), lance un registre local
(`registry:3.1.5`, sur le poste), y pousse l'image de l'API Sinistres, et
lit l'empreinte que le registre lui donne :

```text
== Une étiquette, une empreinte
  étiquette                          : ddd/sinistres-api:1.0.0
  empreinte                          : sha256:cb7e6d989ddc…
```

Déployer `sinistres-api@sha256:cb7e…` plutôt que `sinistres-api:1.0.0`
garantit que le cluster lance ce qui a été testé. Mais rien ne dit encore
*qui* a construit cette image, ni ce qu'elle contient.

## La nomenclature

Une **nomenclature logicielle** (SBOM, *software bill of materials*) est
la liste de ce que contient l'image : chaque paquet, sa version, sa
licence, son identifiant (un *purl*, comme
`pkg:golang/github.com/jackc/pgx/v5@v5.12.0`). Quand la prochaine
vulnérabilité sera publiée, la question « quelles images la contiennent ? »
se résoudra par une recherche dans les nomenclatures, sans reconstruire
ni rescanner. syft, lancé en conteneur, la produit au format SPDX :

```text
== La nomenclature (SBOM)
  paquets                            : 83
  dont modules Go                    : 76
  dont paquets Debian (distroless)   : 6
    github.com/IBM/sarama v1.50.1
    github.com/jackc/pgx/v5 v5.12.0
    go.opentelemetry.io/otel v1.47.0
    stdlib go1.27.5
    tzdata 2026f-0+deb13u1
```

La bibliothèque standard y figure (`stdlib go1.27.5`) : c'est elle que
govulncheck accusait à la page précédente. Les six paquets Debian sont
ceux de distroless : les fuseaux horaires, les certificats racine, les
fichiers de base. Il n'y a ni shell ni gestionnaire de paquets à lister.

## Signer, et attester

Une **signature** lie une empreinte à une clé : « le détenteur de cette
clé atteste cette image ». cosign signe l'empreinte et range la signature
dans le registre, à côté de l'image. Il peut aussi signer une
**attestation** : un document (ici, la nomenclature) rattaché à
l'empreinte, que personne ne peut modifier sans casser la signature.

```text
== Signer l'image, attester la nomenclature
  paire de clés                      : cosign.key cosign.pub
  vérifier la signature              : valide
  vérifier l'attestation             : 83 paquets, signés
```

Le livre signe avec une paire de clés générée pour la démonstration, et
sans journal de transparence, pour rester hors ligne. Une chaîne
d'entreprise fait autrement : cosign signe **sans clé** (*keyless*), avec
l'identité OIDC de la chaîne elle-même (« le workflow `exemples.yml` du
dépôt X, sur la branche `main` »), et inscrit la signature dans un
journal public (Rekor). Il n'y a alors aucune clé privée à garder, et la
vérification porte sur l'identité qui a signé.

## Ce que la vérification refuse

La signature ne vaut que par ce qu'elle refuse. Deux fraudes :

```text
== Ce que la vérification refuse
  même étiquette, autre image        : refusé : no signatures found
  la bonne image, par empreinte      : valide
  la bonne image, une autre clé      : refusé : no matching attestations
```

D'abord, l'image du worker est poussée sous l'étiquette de l'API.
L'étiquette `sinistres-api:1.0.0` désigne maintenant une autre empreinte,
qui n'a aucune signature : refusée. L'image signée, elle, n'a pas bougé,
et se vérifie toujours par son empreinte. Ensuite, la bonne image est
vérifiée avec la clé publique d'un autre signataire : refusée. Ce qui
est vérifié, c'est le couple empreinte et clé.

## Faire vérifier le cluster

Vérifier à la main ne protège de rien. Le contrôle doit se faire à
l'admission : un contrôleur d'admission refuse tout pod dont l'image
n'est pas signée par la bonne identité. Le contrôleur de politiques de
Sigstore (*policy-controller*) et Kyverno le font tous les deux ; ils
remplacent aussi l'étiquette par l'empreinte vérifiée, pour qu'un
déplacement d'étiquette entre la vérification et le démarrage ne serve à
rien.

Le livre ne le déploie pas dans son cluster : ses images ne passent par
aucun registre, minikube les reçoit par archive (chapitre VIII.1).
L'admission des seules images signées appartient au registre et à la
chaîne de l'entreprise, et elle se règle avec eux : quelle identité
signe, quels espaces de noms sont contrôlés, que faire d'une image
d'éditeur non signée. Le chapitre [VIII.11.3](../../gitops/signees/) la
met en place dans le cluster du livre, avec un registre et Kyverno.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt). Le registre et les clés sont détruits
à la fin.
