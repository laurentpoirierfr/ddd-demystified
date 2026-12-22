---
title: "VIII.2.2 La configuration et les secrets"
weight: 2
---

# VIII.2.2 La configuration et les secrets

## Une base et des variantes

Les manifestes décrivent ce qui est vrai partout : les images, les ports,
les sondes, les sidecars. D'autres valeurs changent d'un environnement à
l'autre : l'adresse de Keycloak, les mots de passe, les noms publics. Les
mélanger obligerait à copier tous les manifestes pour chaque environnement.

**Kustomize**, intégré à `kubectl`, sépare les deux. Le dépôt contient :

```conf
exemples/kubernetes/
  base/                     les sept programmes du livre, et la passerelle
  composants/dependances/   PostgreSQL, Redpanda, NATS, Keycloak, au plus simple
  overlays/minikube/        la variante du livre : adresses, secrets, routes
  traefik/values.yaml       l'entrée, installée par Helm
  secrets.sh, deployer.sh, coredns.sh
```

La **base** ne connaît ni adresse publique ni secret. Une **variante**
(`overlays/minikube`) la reprend, ajoute ce qui est propre à son
environnement, et Kustomize assemble le tout. Une variante de production
reprendrait la même base, avec ses adresses, ses secrets, et des
dépendances gérées ailleurs que dans le cluster. Le **composant** des
dépendances est un morceau qu'une variante prend ou laisse : celle de
minikube le prend.

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) regarde ce que Kustomize produit :

```text
== Ce que Kustomize produit pour minikube
  ConfigMap   7
  Deployment  12
  Ingress     2
  Middleware  1
  Namespace   1
  Secret      10
  Service     10
```

## Des noms tirés du contenu

La configuration sans secret va dans des **ConfigMap**, que les pods
lisent comme des variables d'environnement. Celle de Contrats est générée
par Kustomize, à partir de quelques valeurs :

```yaml
configMapGenerator:
  - name: contrats
    literals:
      - MESSAGING_REDPANDA_BROKERS=redpanda:9092
      - LOG_FORMAT=json
      - POSTGRES_AUTO_MIGRATE=true
```

Le nom produit n'est pas `contrats`, mais `contrats` suivi d'une empreinte
du contenu :

```text
  noms générés, tirés du contenu :
    ConfigMap  contrats-4tg8c88md9
    ConfigMap  environnement-mhk29gd5gt
    ConfigMap  postgres-init-42b25bbhd6
    Secret     contrats-6ff4g89mm7
    Secret     contrats-sidecar-hm7th22d24
    Secret     postgres-ktcf62kbfh
```

Kustomize remplace le nom partout où les Deployment s'y réfèrent. C'est ce
qui résout un piège classique : un pod lit son environnement **au
démarrage**, et une ConfigMap modifiée sur place ne change rien aux pods
qui tournent. Avec un nom tiré du contenu, changer une valeur change le
nom, donc la description du pod, et Kubernetes remplace les pods. La
démonstration passe le journal de Contrats en mode `debug`, par une
variante d'essai qui ne change que cette valeur :

```text
== La configuration change
  LOG_LEVEL=debug pour Contrats : ConfigMap contrats-4tg8c88md9 → contrats-ffgg2b7h6m
  pods de contrats-api : remplacés
  pods de sinistres-api : inchangés
  le journal de l'API : {"level":"DEBUG","msg":"Adding middleware to handler"}
  configuration d'origine remise : ConfigMap contrats-4tg8c88md9
```

Seuls les pods qui lisent cette configuration sont remplacés, un à un
(chaque nouveau pod doit être prêt avant que le suivant parte). Revenir en
arrière redonne le même nom : la configuration d'origine a la même
empreinte.

Ce qui change d'un environnement à l'autre sans être secret est dans une
ConfigMap de la variante, `environnement` :

```yaml
  - name: environnement
    literals:
      - KEYCLOAK_URL=http://keycloak.localhost:18200
      - AUTH_ISSUER=http://keycloak.localhost:18200/realms/assurance
      - ESPACE_RETOUR=http://espace.localhost:18200/auth/retour
      - COOKIE_SECURE=false
```

`COOKIE_SECURE=false` n'est permis que parce que le banc d'essai n'a pas de
TLS. Une variante de production le passerait à `true`, et Traefik
servirait HTTPS.

## Des secrets hors du dépôt

Les mots de passe et les clés vont dans des **Secret**. La variante les
génère, comme les ConfigMap, mais à partir de fichiers `.env` que le dépôt
ne contient pas :

```yaml
secretGenerator:
  - {name: postgres, envs: [secrets/postgres.env]}
  - {name: contrats, envs: [secrets/contrats.env]}
  …
```

Le script
[`secrets.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/secrets.sh)
les crée sur le poste : un mot de passe tiré au hasard pour PostgreSQL et
pour l'administrateur de Keycloak, la paire de clés qui signe les
événements de Contrats (chapitre VII.6), les secrets des clients OpenID
Connect. Ces derniers sont ceux du realm du livre, publics : un banc
d'essai seulement.

```text
== Les secrets ne sont pas dans le dépôt
  overlays/minikube/secrets : 10 fichiers .env, 0 suivi(s) par git
  clés du Secret contrats : COFFRE_URL, POSTGRES_URL, SIGNATURE_CLE
```

Un `.gitignore` dans le dossier des secrets les tient hors de git. Un
secret commité ne s'efface pas : il reste dans l'historique, et dans
chaque clone du dépôt.

## Ce que vaut un Secret

Un Secret Kubernetes n'est pas chiffré pour autant :

```text
== Un Secret est encodé, pas chiffré
  postgres-ktcf62kbfh, POSTGRES_PASSWORD : 44 caractères en base64
  décodé par quiconque peut lire les Secret : 32 caractères en clair
```

Le base64 est un encodage, pas une protection : quiconque a le droit de
lire les Secret de l'espace de noms a les mots de passe. Un Secret vaut
par les droits qui l'entourent : qui peut le lire dans l'API de
Kubernetes, et comment il est rangé dans etcd, la base du cluster. Le
chapitre VIII.4 règle les deux : des droits limités par compte de service,
et le chiffrement des Secret au repos.

Reste une bonne nouvelle, héritée du chapitre VIII.1 : personne n'entre
dans les conteneurs pour lire leur environnement.

```text
== Entrer dans le conteneur
  exec: "sh": executable file not found in $PATH
```
