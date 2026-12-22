---
title: "VIII.3.1 Des données qui durent"
weight: 1
---

# VIII.3.1 Des données qui durent

## Un pod n'a pas de mémoire

Un conteneur écrit dans son propre système de fichiers, qui disparaît avec
lui. Pour une API sans état, c'est ce qu'on veut : un pod en remplace un
autre sans rien perdre. Pour PostgreSQL, c'est la perte de toutes les
données au premier redémarrage. Au chapitre VIII.2, c'était le cas : la
démonstration de l'entrée remettait le système à zéro en supprimant
simplement les pods.

Kubernetes sépare le disque du pod. Un **volume persistant**
(PersistentVolume) est un disque qui vit à part ; un pod le demande par une
**réclamation** (PersistentVolumeClaim), et le retrouve quand il renaît.
Dans minikube, le disque est un dossier de la machine du cluster ; dans un
cluster de production, un disque du fournisseur (bloc réseau, disque
local d'un nœud).

## Le StatefulSet

Un Deployment traite ses pods comme interchangeables : des noms tirés au
hasard, aucun lien entre un pod et un disque. Pour une base de données, il
faut l'inverse. Le **StatefulSet** donne à chaque pod un nom stable
(`postgres-0`) et sa propre réclamation, créée d'après un modèle :

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
spec:
  serviceName: postgres
  replicas: 1
  template:
    spec:
      containers:
        - name: postgres
          image: docker.io/library/postgres:18
          volumeMounts:
            - {name: donnees, mountPath: /var/lib/postgresql}
  volumeClaimTemplates:
    - metadata:
        name: donnees
      spec:
        accessModes: [ReadWriteOnce]
        resources:
          requests: {storage: 2Gi}
```

`postgres-0` qui redémarre retrouve `donnees-postgres-0`, sur n'importe
quel nœud qui peut y accéder. PostgreSQL, le coffre, Redpanda et NATS (ses
flux JetStream, `-sd /data`) sont maintenant des StatefulSet. La
démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) part d'un système neuf, et commence par
les volumes :

```text
== Les volumes des dépendances
  donnees-coffre-0       1Gi   Bound
  donnees-nats-0         1Gi   Bound
  donnees-postgres-0     2Gi   Bound
  donnees-redpanda-0     2Gi   Bound
  sauvegardes-coffre     1Gi   Bound
```

Le dernier volume n'appartient à aucun pod : il reçoit les sauvegardes du
coffre (page suivante).

Keycloak, lui, reste un Deployment, mais range ses données dans
PostgreSQL, dans sa propre base (`KC_DB=postgres`). Au chapitre VIII.2, il
gardait tout dans une base embarquée : chaque redémarrage réimportait le
realm, et perdait ce qui avait changé depuis (un mot de passe modifié, une
session). Le realm n'est plus importé qu'une fois.

## Tout redémarre

M. Lefebvre souscrit H-1042, par l'API des partenaires. La démonstration
relève ce que le système en garde, à chaque endroit :

```text
== M. Lefebvre souscrit H-1042
  souscription : 201
  contrats (Contrats, PostgreSQL)    : H-1042
  couverture de H-1042 (Sinistres)   : oui
  événements dans Redpanda           : 1
  clés du coffre                     : 1
  jeton de Mme Martin (Keycloak)     : délivré
```

Puis elle supprime les pods de toutes les dépendances à la fois :
PostgreSQL, le coffre, Redpanda, NATS, Keycloak et Valkey.

```text
== Tous les pods des dépendances arrêtés
  recréés                            : 6
  contrats (Contrats, PostgreSQL)    : H-1042
  couverture de H-1042 (Sinistres)   : oui
  événements dans Redpanda           : 1
  clés du coffre                     : 1
  jeton de Mme Martin (Keycloak)     : délivré
```

Rien n'est perdu. Redpanda a gardé l'événement, et avec lui la position
de chaque consommateur dans le flux ; un message relu malgré tout serait
écarté par l'idempotence (chapitre V.4). Les services, eux, n'ont pas été
touchés : leurs sondes les ont déclarés pas prêts le temps que la base
revienne (chapitre VIII.2), puis prêts à nouveau.

## Ce que le volume ne fait pas

Un volume persistant survit au pod ; il ne survit pas à tout.

- **La panne du disque** : un seul exemplaire des données. PostgreSQL se
  réplique (une instance principale, des réplicas en lecture qui peuvent
  la remplacer) ; Redpanda et NATS aussi, avec trois nœuds et un facteur
  de réplication de trois. Une seule copie de chaque, ici, suffit au banc
  d'essai.
- **L'erreur humaine** : un `DELETE` sans `WHERE` est fidèlement
  conservé. Seules les sauvegardes, gardées ailleurs, permettent de
  revenir en arrière.
- **La suppression de l'espace de noms** : elle emporte les réclamations,
  donc les données. C'est ce que fait la démonstration pour repartir de
  zéro.

En production, PostgreSQL se confie le plus souvent à un service géré
(celui du fournisseur du cloud), ou à un opérateur Kubernetes
(CloudNativePG) qui en tient les réplicas, les bascules et les
sauvegardes. Le livre garde un StatefulSet, pour que chaque pièce reste
visible.
