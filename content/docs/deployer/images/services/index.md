---
title: "VIII.1.2 Une image par service"
weight: 2
---

# VIII.1.2 Une image par service

## Sept images

Le système compte sept programmes qui tournent en permanence : l'API et le
worker de Contrats, l'API et le worker de Sinistres, le simulateur
d'Indemnisation, le BFF de l'espace assuré, et le service du menu. Chacun
a son image, construite par le Dockerfile de son module. Contrats et
Sinistres n'ont qu'un Dockerfile pour leurs deux programmes, choisi par
l'argument `APP`. Indemnisation et le menu ont reçu le leur dans ce
chapitre.

Le script du chapitre, [`images.sh`](../../images.sh), les construit
toutes (`construire_tout`) avec les mêmes options, et les range sous
`localhost/ddd/<service>:1.0.0`. La démonstration ([`demo.sh`](demo.sh),
sortie complète dans [`resultats.txt`](resultats.txt)) commence par là :

```text
== Les images du système
  image                                  taille    utilisateur      port
  localhost/ddd/contrats-api:1.0.0       31,4 Mo   nonroot:nonroot  8080/tcp 
  localhost/ddd/contrats-worker:1.0.0    30,5 Mo   nonroot:nonroot  8081/tcp 
  localhost/ddd/sinistres-api:1.0.0      29,0 Mo   nonroot:nonroot  8080/tcp 
  localhost/ddd/sinistres-worker:1.0.0   32,2 Mo   nonroot:nonroot  8081/tcp 
  localhost/ddd/indemnisation:1.0.0      15,4 Mo   nonroot:nonroot  8090/tcp 
  localhost/ddd/espace-assure:1.0.0      22,8 Mo   nonroot:nonroot  8080/tcp 
  localhost/ddd/menu:1.0.0               16,5 Mo   nonroot:nonroot  8080/tcp 
```

Le BFF est plus léger que les API alors qu'il embarque l'application
React : il n'a ni pilote PostgreSQL, ni client Redpanda. Le worker de
Sinistres est le plus lourd : il parle aux deux bus.

**Pourquoi pas une image par contexte**, avec l'API et le worker
ensemble ? Parce qu'ils ne vivent pas au même rythme. L'API répond aux
écrans ; on en lance plusieurs copies quand le trafic monte. Le worker
consomme les messages ; il en faut peu, et souvent un seul pour certaines
tâches. Deux images, c'est deux déploiements que Kubernetes règle chacun
de son côté (chapitre VIII.2).

## Ce que le binaire dit de lui-même

Un binaire Go porte la liste de ce qui le compose. `go version -m` la lit,
sur le binaire tiré de l'image :

```text
== Ce que le binaire de contrats-api dit de lui-même (go version -m)
  path github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/cmd/api
  mod github.com/laurentpoirierfr/ddd-demystified/exemples/contrats
  build -trimpath=true
  build CGO_ENABLED=0
  build GOARCH=amd64
  build GOOS=linux
  go go1.27.5, 68 dépendances, chacune avec sa version et son empreinte
```

C'est déjà une nomenclature (SBOM) : la version de Go, chaque module avec
sa version et l'empreinte de son contenu, les options de compilation.
C'est elle que Trivy lit pour trouver les vulnérabilités du binaire. Les
options `-ldflags` (dont la version de l'application) n'y figurent pas :
Go les omet avec `-trimpath`, car elles peuvent contenir des chemins.

## Une configuration qui vient de l'environnement

Les Dockerfile hérités des squelettes copiaient `configs/api.yaml` dans
l'image. C'est la configuration du poste de développement : les
identifiants PostgreSQL de `compose.yaml`, les migrations au démarrage,
la télémétrie vers `localhost`. Une image qui la contient démarre « avec
quelque chose » en production, et ce quelque chose est faux. Les
Dockerfile ne la copient plus. L'image ne garde que les valeurs par
défaut du code, et le service refuse de démarrer sans ce qui lui manque :

```text
== La configuration vient de l'environnement
  sans rien :
    postgres.url: ""  # défaut
    postgres.auto_migrate: false  # défaut
    telemetry.enabled: false  # défaut
    api: invalid configuration:
    postgres.url: required
  avec POSTGRES_URL et TELEMETRY_ENABLED :
    postgres.url: "postgres://contrats:xxxxx@postgres:5432/contrats"  # env POSTGRES_URL
    telemetry.enabled: true  # env TELEMETRY_ENABLED
```

L'option `-print-config`, héritée du squelette des API, dit d'où vient chaque valeur, et
masque le mot de passe. Le conteneur a tourné ici comme il tournera dans
le cluster : système de fichiers en lecture seule (`--read-only`), sans
aucune capacité Linux (`--cap-drop=ALL`), sans élévation de privilèges
possible. Le service n'écrit rien sur son disque ; il n'en a pas besoin.

Il ne reste dans les images que des variables sans secret : où trouver les
certificats, le format du journal, l'adresse d'écoute d'Indemnisation.

```text
  variables d'environnement inscrites dans les images :
    contrats-api      SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
    contrats-api      LOG_FORMAT=json
    indemnisation     SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
    indemnisation     INDEMNISATION_HTTP=:8090
    menu              SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
```

Indemnisation écoutait sur la boucle locale (`127.0.0.1:8090`) : dans un
conteneur, personne d'autre que lui ne l'aurait jointe. Son image fixe
l'adresse sur toutes les interfaces.

## Dans le cluster

Le cluster du livre est un profil minikube à part, `ddd-demystified`. Pour
qu'il trouve les images sans registre, la fonction `charger` les y met.
minikube ne lit pas le stockage de Podman ; elle passe donc par une archive
(`podman save`, puis `minikube image load`) :

```text
== Dans le cluster minikube (ddd-demystified)
  localhost/ddd/contrats-api:1.0.0
  localhost/ddd/contrats-worker:1.0.0
  localhost/ddd/espace-assure:1.0.0
  localhost/ddd/indemnisation:1.0.0
  localhost/ddd/menu:1.0.0
  localhost/ddd/sinistres-api:1.0.0
  localhost/ddd/sinistres-worker:1.0.0
```

En production, les images iraient dans un registre, et les nœuds les y
prendraient. Le chapitre VIII.6 (la livraison continue) les y pousse,
signées.
