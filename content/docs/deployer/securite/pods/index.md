---
title: "VIII.4.3 Le pod et ses secrets"
weight: 3
---

# VIII.4.3 Le pod et ses secrets

## Ce qu'un conteneur peut demander

Un conteneur n'est pas une machine virtuelle. Il partage le noyau de la
machine. Ce qui l'en sépare, ce sont les droits de son processus : son
utilisateur, ses capacités Linux, les appels système qu'il peut faire.
Un conteneur en root, avec les capacités par défaut et sans profil
seccomp, est à une faille du noyau de sortir de son conteneur. Un
conteneur privilégié (`privileged: true`) n'a même pas besoin de faille.

Les services du livre ont été construits pour tourner sans droits : une
image distroless, l'utilisateur 65532, aucune capacité (chapitre VIII.1).
Mais rien n'empêchait un autre pod de demander plus. Les dépendances le
faisaient : PostgreSQL, NATS et Keycloak démarraient avec les réglages
par défaut de leur image.

## Pod Security : le niveau « restricted »

Kubernetes vérifie chaque pod à son admission, selon trois niveaux
(Pod Security Standards). `privileged` ne vérifie rien. `baseline` refuse
les escalades connues : conteneur privilégié, réseau de l'hôte, volumes de
l'hôte. `restricted` exige en plus un utilisateur non root, pas
d'élévation de privilèges, aucune capacité et un profil seccomp. Le niveau
se pose par une étiquette sur l'espace de noms :

```yaml
metadata:
  name: assurance
  labels:
    pod-security.kubernetes.io/enforce: restricted
    pod-security.kubernetes.io/enforce-version: latest
```

Avant de poser l'étiquette, un essai à blanc
(`kubectl label --dry-run=server`) liste les pods existants qui ne
passeraient pas. Il en a trouvé six, toutes les dépendances. Chacune a
reçu le même durcissement que les services : l'utilisateur de son image
par son UID (999 pour PostgreSQL, 101 pour Redpanda, 1000 pour Keycloak),
`allowPrivilegeEscalation: false`, `capabilities.drop: [ALL]` et le
profil `RuntimeDefault`.

```text
== Pod Security : le niveau restricted
  niveau de l'espace de noms         : restricted
  pods en écart                      : 0
  un pod busybox ordinaire :
    refusé, restricted:latest :
    allowPrivilegeEscalation != false (container "root" must set securityContext.allowPrivilegeEscalation=false)
    unrestricted capabilities (container "root" must set securityContext.capabilities.drop=["ALL"])
    runAsNonRoot != true (pod or container "root" must set securityContext.runAsNonRoot=true)
    seccompProfile (pod or container "root" must set securityContext.seccompProfile.type to "RuntimeDefault" or "Localhost")
```

Le refus est explicite, et dit quoi corriger. Les conteneurs éphémères des
démonstrations sont soumis à la même règle : ils sont lancés avec
`kubectl debug --profile=restricted`, et un utilisateur non root.

> [!WARNING]
> **Changer d'utilisateur un service qui a des données.** NATS tournait en
> root, et JetStream avait écrit ses fichiers en root sur son volume. Relancé
> sous l'utilisateur 1000, il s'est arrêté net : `storage directory is not
> writable`. Le réglage `fsGroup`, qui donne le volume au groupe du pod, ne
> s'applique pas aux volumes `hostPath` du provisionneur de minikube. Ici, le
> volume ne portait que des files de travail que les services recréent, et
> il a été recréé. Pour une base, il aurait fallu changer le propriétaire
> des fichiers par un Job ponctuel, avant le changement d'utilisateur. Mieux
> vaut durcir un pod avant d'y mettre des données.

## Le compte de service, sans jeton

Chaque pod tourne sous un compte de service. Par défaut, Kubernetes monte
dans le pod un jeton de ce compte (`/var/run/secrets/kubernetes.io/serviceaccount`).
Avec ce jeton, le pod s'adresse à l'API de Kubernetes. Le compte `default`
n'a pas de droits ici, mais il suffit d'un `RoleBinding` trop large,
ajouté un jour pour un outil, pour que chaque pod puisse lire les Secrets
de l'espace de noms. Aucun service du livre ne parle à l'API de Kubernetes :
le compte `default` ne monte donc plus de jeton.

```yaml
kind: ServiceAccount
metadata:
  name: default
  namespace: assurance
automountServiceAccountToken: false
```

```text
== Le compte de service
  automountServiceAccountToken       : false
  avant redémarrage                  : 19 pods, 10 avec un jeton
  après redémarrage                  : 19 pods, 0 avec un jeton
  default lit les Secrets            : no
  default liste les pods             : no
```

Le réglage ne vaut que pour les pods créés après lui. Dix pods, plus
anciens que le réglage, gardaient leur jeton jusqu'à leur redémarrage.
C'est vrai de la plupart des réglages d'un pod : les changer ne suffit
pas, il faut recréer les pods, puis vérifier sur ceux qui tournent.

Un service qui aurait besoin de l'API aurait son propre compte de service,
avec un `Role` limité à ce qu'il fait. Ce serait aussi son identité, celle
que le maillage de services transforme en certificat.

## Les Secrets, chiffrés dans etcd

Un Secret Kubernetes n'est pas chiffré : `data` est du base64, un encodage.
L'API de Kubernetes le range tel quel dans etcd. Qui lit le disque d'etcd,
ou l'une de ses sauvegardes, lit tous les mots de passe du cluster. Avant
ce chapitre, le mot de passe de Valkey se trouvait en clair dans la valeur
etcd de son Secret.

L'API de Kubernetes sait chiffrer certaines ressources avant de les
écrire. Une `EncryptionConfiguration` dit lesquelles, et avec quel
fournisseur :

```yaml
kind: EncryptionConfiguration
resources:
  - resources: [secrets]
    providers:
      - secretbox:
          keys:
            - name: cle-1
              secret: …        # 32 octets aléatoires, créés sur le nœud
      # Pour relire les Secrets écrits avant le chiffrement.
      - identity: {}
```

Le script `exemples/kubernetes/chiffrement.sh` crée la clé sur le nœud,
ajoute `--encryption-provider-config` au manifeste de l'API server, puis
réécrit tous les Secrets, car ceux qui existent déjà restent en clair tant
qu'on ne les réécrit pas. `deployer.sh` le lance d'abord, et il ne fait
rien si le chiffrement est déjà en place.

```text
== Dans etcd
  le Secret valkey, en tête          : k8s:enc:secretbox:v1:cle-1:…
  son mot de passe, en clair         : 0 fois
  AUTH_ISSUER, dans la ConfigMap     : 1 fois en clair
  Secrets chiffrés, tous espaces     : 34 sur 34
  la clé, sur le nœud                : -rw------- root
```

La troisième ligne rappelle une règle simple : seuls les Secrets sont
chiffrés. Une ConfigMap reste en clair, et un mot de passe n'a rien à y
faire. Le livre les sépare depuis le chapitre VIII.2 : `secrets.sh` écrit
les uns, `kustomization.yaml` les autres.

La dernière ligne en dit la limite. La clé est sur le nœud, à côté d'etcd :
qui a le disque entier a la clé et les données. Le chiffrement protège des
sauvegardes d'etcd qui sortent de la machine, pas de la machine elle-même.
En production, un fournisseur KMS garde la clé dans un service à part :
le KMS du fournisseur de cloud, ou Vault. L'API de Kubernetes lui demande
de chiffrer et de déchiffrer, et ne voit jamais la clé.

Reste la question de qui lit les Secrets par l'API. Ici, c'est le compte du
poste (`minikube`), administrateur du cluster, et personne d'autre. Dans un
cluster d'équipe, la règle est la même que pour la création de pods : la
chaîne de déploiement écrit les Secrets, et les personnes ne les lisent
pas.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt). Elle recrée tous les pods.

## Ce qu'il faut retenir du chapitre

- **Refuser tout, puis ouvrir** : une politique réseau par défaut qui ne
  permet rien, une par destinataire qui dit qui l'appelle et sur quel port.
  Le port 8080 des API n'est ouvert à personne, et les faux en-têtes
  n'arrivent plus. Vérifier que le plugin réseau applique les politiques,
  sinon elles n'ont aucun effet.
- **Une étiquette n'est pas une identité** : qui crée un pod choisit ses
  droits réseau. Réserver la création de pods et le `port-forward` à la
  chaîne de déploiement, et garder les contrôles derrière le réseau.
- **Les bus ont des comptes** : SASL et des ACL chez Redpanda, qui rendent
  la carte des contextes vérifiable ; chez NATS, des gestes JetStream
  écrits en entier, car `*` ne vaut qu'un mot du sujet.
- **Le pod ne demande rien** : le niveau `restricted` de Pod Security pour
  tout l'espace de noms, dépendances comprises, et pas de jeton de l'API là
  où personne ne s'en sert. Recréer les pods pour qu'un réglage s'applique.
- **Chiffrer etcd, et savoir où est la clé** : les Secrets chiffrés avant
  d'être écrits, réécrits une fois ; une clé locale protège les sauvegardes,
  un KMS protège aussi de la machine.
