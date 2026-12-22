---
title: "VIII.4.1 Qui parle à qui"
weight: 1
---

# VIII.4.1 Qui parle à qui

## Un réseau plat

Dans Kubernetes, sans autre réglage, chaque pod joint tous les autres, dans
tous les espaces de noms, sur tous les ports. Il joint aussi Internet. Les
Services ne filtrent rien : ils donnent un nom et répartissent la charge.

Le système de la partie VIII a donc un réseau plat. La partie VII a pourtant
placé ses contrôles à des endroits précis : le sidecar vérifie le jeton
avant l'API, le BFF garde les sessions, chaque base a ses comptes. Ces
contrôles supposent que l'on passe par eux. Sur un réseau plat, on peut
les contourner.

La démonstration se place dans le pod du menu, comme un attaquant qui y
aurait trouvé une faille. Elle lance un conteneur éphémère dans ce pod
(`kubectl debug`) : il partage le réseau du pod, et il est donc soumis aux
mêmes règles que lui.

```text
== Sans politique réseau : depuis le menu
  PostgreSQL                         : ouvert
  le coffre                          : ouvert
  les sessions (Valkey)              : ouvert
  NATS                               : ouvert
  Redpanda                           : ouvert
  H-1042, faux en-têtes, port 8080   : répond : "numero":"H-1042" "nom":"Claire Martin"
  Internet                           : ouvert
```

La sixième ligne est la plus grave. L'API Contrats écoute sur le port 8080,
et le sidecar, dans le même pod, lui relaie les appels qu'il a vérifiés. Il
pose l'identité dans les en-têtes `X-Forwarded-*`, et l'API croit ces
en-têtes (chapitre VII.2.3). Depuis le menu, il suffit de les écrire
soi-même (`X-Forwarded-Groups: gestionnaire`) et d'appeler le port 8080
sans passer par le sidecar. L'API livre alors le contrat de Mme Martin, à
un appelant qui n'a présenté aucun jeton.

## Refuser tout, puis ouvrir

Une `NetworkPolicy` choisit des pods par leurs étiquettes, puis dit ce qui
peut entrer chez eux (`ingress`) et ce qui peut en sortir (`egress`). Dès
qu'une politique choisit un pod dans un sens, tout ce qu'elle ne permet pas
dans ce sens est refusé. Les politiques s'additionnent : un flux passe si
l'une d'elles le permet.

La première politique choisit tous les pods de l'espace de noms, et ne
permet rien :

```yaml
# Rien n'entre, rien ne sort : chaque pod de l'espace de noms.
kind: NetworkPolicy
metadata:
  name: refus-par-defaut
spec:
  podSelector: {}
  policyTypes: [Ingress, Egress]
```

Les sorties sont rouvertes pour tous, mais limitées à trois destinations.
La première est l'espace de noms lui-même, car chaque entrée y est filtrée
à son tour. La deuxième est le DNS du cluster. La troisième est Traefik, par
où passe `keycloak.localhost` (chapitre VIII.2.3). Les autres espaces de
noms et Internet restent fermés.

Puis vient une politique par destinataire. Elle dit qui peut l'appeler, et
sur quel port :

```yaml
# L'API Contrats : son sidecar seulement (4180), depuis le BFF et Traefik ;
# le port 8080 de l'API n'est ouvert à personne : seul le sidecar, dans le
# même pod, le joint par la boucle locale.
kind: NetworkPolicy
metadata:
  name: vers-contrats-api
spec:
  podSelector:
    matchLabels: {app.kubernetes.io/name: contrats-api}
  policyTypes: [Ingress]
  ingress:
    - from:
        - podSelector:
            matchLabels: {app.kubernetes.io/name: espace-assure}
        - namespaceSelector:
            matchLabels: {kubernetes.io/metadata.name: traefik}
          podSelector:
            matchLabels: {app.kubernetes.io/name: traefik}
      ports:
        - {protocol: TCP, port: 4180}
```

La promesse du chapitre VII.6 tient en une ligne : seul le port 4180 est
ouvert. Le sidecar joint l'API par la boucle locale du pod, et la boucle
locale ne passe pas par le réseau des pods. Aucune politique ne la filtre,
et aucune n'a besoin de le faire.

Les treize politiques sont dans `exemples/kubernetes/base/reseau/`. Le
schéma du chapitre les résume en un tableau : une ligne par appelant, une
colonne par destinataire.

```text
== Avec les politiques : depuis le menu
  politiques dans l'espace de noms : 13
  PostgreSQL                         : ouvert
  le coffre                          : bloqué
  les sessions (Valkey)              : bloqué
  NATS                               : bloqué
  Redpanda                           : bloqué
  H-1042, faux en-têtes, port 8080   : bloqué
  Internet                           : bloqué
```

Le menu ne garde que PostgreSQL, dont il a besoin. Il y entre avec le
compte `menu_service`, qui ne peut que lire ses entrées (chapitre
VIII.3.2). Le BFF, lui, garde exactement ses chemins :

```text
== Avec les politiques : depuis le BFF
  Contrats, par son sidecar          : ouvert
  Contrats, port 8080                : bloqué
  les sessions (Valkey)              : ouvert
  Keycloak, par Traefik              : ouvert
  PostgreSQL                         : bloqué
```

> [!WARNING]
> **Une politique que personne n'applique.** Ce n'est pas Kubernetes qui
> applique les `NetworkPolicy`, c'est le plugin réseau du cluster (CNI). Avec
> un plugin qui ne les gère pas, elles sont acceptées sans erreur et n'ont
> aucun effet. Le cluster du livre utilise kindnet, qui les applique ; un
> essai l'a vérifié avant d'écrire la moindre règle. Cet essai est simple à
> refaire sur tout nouveau cluster : un pod qui répond, une politique qui
> refuse tout, et un deuxième appel qui doit échouer.

Un piège est apparu en route. Redpanda annonce son adresse aux clients
(`redpanda:9092`), et ses outils (`rpk`), lancés dans le pod du broker, la
suivent. Ils sortent donc du pod par le Service, puis y reviennent. La
politique de Redpanda n'autorisait pas Redpanda lui-même, et les commandes
d'administration attendaient sans fin. Les brokers d'un cluster de
plusieurs nœuds se parlent de la même façon : la politique les autorise
donc, sur les ports Kafka, d'administration et de réplication.

## Une étiquette n'est pas une identité

Les politiques reconnaissent les pods à leurs étiquettes. Or une étiquette
se choisit au moment de créer un pod.

```text
== Une étiquette n'est pas une identité
  étiquette : aucune
  le coffre                          : bloqué
  Redpanda                           : bloqué
  étiquette : contrats-api
  le coffre                          : ouvert
  Redpanda                           : ouvert
```

Le même pod, avec l'étiquette `app.kubernetes.io/name: contrats-api`,
reçoit les droits réseau de l'API Contrats. Les politiques réseau tiennent
donc tant que personne d'autre ne crée de pods dans l'espace de noms.
Cette limite se règle de trois façons :

- **réserver la création de pods** (RBAC) à la chaîne de déploiement
  (chapitre VIII.6), et non aux personnes ;
- **ne pas compter sur le réseau seul** : derrière la porte réseau, il y a
  encore le compte PostgreSQL, les ACL de Redpanda (page suivante), le
  jeton vérifié par le sidecar ;
- **une identité cryptographique** pour chaque service, que l'on ne choisit
  pas en écrivant une étiquette. C'est ce qu'apporte un maillage de
  services, qui identifie chaque pod par un certificat lié à son compte de
  service (mTLS, identités SPIFFE). Le livre y consacre un chapitre à part,
  « Du sidecar au maillage ».

Il manque aussi le chiffrement. Entre les pods, les échanges passent en
clair : les mots de passe de PostgreSQL et des bus, les jetons, les
événements. Sur un réseau que l'on contrôle, sur une seule machine, c'est
acceptable. Dans un cluster partagé ou réparti, ce ne l'est plus. C'est le
deuxième apport d'un maillage : du mTLS partout, sans changer les services.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt). Elle retire puis remet les politiques, et
garde le reste du système tel qu'il est.
