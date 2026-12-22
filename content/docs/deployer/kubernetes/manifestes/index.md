---
title: "VIII.2.1 Les manifestes"
weight: 1
---

# VIII.2.1 Les manifestes

## Décrire, pas lancer

Sur le poste, un script lance chaque binaire, puis attend qu'il réponde
(`systeme.sh`, chapitre V.4). S'il tombe, il reste par terre. Kubernetes
renverse la démarche : on ne lui dit pas quoi lancer, on lui décrit ce qui
doit tourner, et il s'en occupe. Il compare sans cesse ce qui tourne à ce
qui est décrit, et corrige l'écart.

La description tient dans des **manifestes** YAML. Pour chaque programme du
système, il y en a deux :

- un **Deployment** : l'image, le nombre de copies (`replicas`), la
  configuration, les sondes, les limites ; Kubernetes en tire des **pods**,
  un par copie ;
- un **Service** : un nom stable (`contrats-api`) et une adresse, qui
  répartit les appels entre les pods prêts.

Les pods vont et viennent, leur adresse change à chaque fois ; le nom du
service reste. C'est lui que les autres programmes appellent : le BFF joint
`http://contrats-api`, le worker joint `redpanda:9092`.

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) déploie le système
([`deployer.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/deployer.sh)),
puis le regarde :

```text
== Les déploiements du système (espace de noms assurance)
  contrats-api       2/2
  contrats-worker    1/1
  espace-assure      1/1
  indemnisation      1/1
  keycloak           1/1
  menu               2/2
  nats               1/1
  passerelle         2/2
  postgres           1/1
  redpanda           1/1
  sinistres-api      2/2
  sinistres-worker   1/1
```

Les API et le menu tournent en deux copies : l'une peut tomber sans que les
écrans s'arrêtent. Les workers en ont une : deux workers de Contrats
relaieraient l'outbox à deux, sans dommage grâce à l'idempotence (chapitre
V.4), mais sans gain non plus. Le BFF n'en a qu'une, parce qu'il garde les
sessions en mémoire (chapitre VII.2) : deux copies ne partageraient pas les
sessions, et l'assuré serait déconnecté une fois sur deux. Les dépendances
aussi n'ont qu'une copie, sans disque durable : le chapitre VIII.3 les
rend solides.

## Le sidecar dans le pod

Au chapitre VII.2, l'oauth2-proxy de chaque API tournait comme un
conteneur à côté du service, sur la boucle locale. Dans Kubernetes, le pod
est fait pour ça : plusieurs conteneurs qui partagent le réseau, donc la
boucle locale.

```text
== Un pod de l'API Contrats
  oauth2-proxy : conteneur d'initialisation, restartPolicy Always, port 4180
  api : conteneur principal, port 8080
  utilisateur 65532, racine en lecture seule : true
  le service contrats-api mène au port nommé http : celui du sidecar
```

Le sidecar est déclaré comme un **conteneur d'initialisation qui ne
s'arrête pas** (`restartPolicy: Always`), la forme native des sidecars
depuis Kubernetes 1.29. Il démarre avant l'API et s'arrête après elle :
aucun appel n'arrive à l'API sans passer par lui, même au démarrage.

```yaml
initContainers:
  - name: oauth2-proxy
    image: quay.io/oauth2-proxy/oauth2-proxy:v7.15.6
    restartPolicy: Always
    args:
      - --oidc-issuer-url=$(AUTH_ISSUER)
      - --client-id=contrats
      - --upstream=http://127.0.0.1:8080
      - --skip-jwt-bearer-tokens=true
      …
```

Le service, lui, mène au port du sidecar, pas à celui de l'API. L'API
n'écoute que pour son sidecar. Le chapitre VIII.4 ferme le dernier passage :
un autre pod qui viserait directement le port 8080.

Chaque conteneur tourne sans privilège, comme l'image du chapitre VIII.1
le promettait : utilisateur sans droit, système de fichiers en lecture
seule, aucune capacité Linux, pas d'élévation possible.

## Un pod disparaît

La démonstration supprime un des deux pods de l'API Contrats :

```text
== Un pod disparaît
  contrats-api-b54448d6b-jxbkh supprimé ; remplacé, prêt en 2 s
  pods de l'API : 2 × 2/2
```

Personne n'a relancé l'API. Le Deployment en voulait deux, il n'en restait
qu'un : Kubernetes en a créé un autre. Pendant ces deux secondes, le service
envoyait les appels au pod restant. C'est la même chose quand un nœud du
cluster tombe : ses pods renaissent ailleurs.

## Les sondes : prêt ou vivant

Kubernetes ne sait pas si un programme marche. Il le demande, par deux
**sondes** que le squelette des API offrait déjà (chapitre V.4) :

```yaml
readinessProbe:
  httpGet: {path: /health/ready, port: api}   # la base et Redpanda répondent
livenessProbe:
  httpGet: {path: /health/live, port: api}    # le processus répond
```

Un pod qui n'est **pas prêt** ne reçoit plus d'appels. Un pod qui n'est
**plus vivant** est redémarré. La démonstration arrête PostgreSQL :

```text
== PostgreSQL s'arrête
  contrats-api, pods : 2 × 1/2 Running
  adresses prêtes derrière le service : 0
  redémarrages de l'API : 0
  PostgreSQL revenu : 2 adresses prêtes, sans redémarrage
```

L'API ne peut plus servir : elle se déclare pas prête, et le service la
retire. Un appel reçoit une erreur tout de suite, au lieu d'attendre le
délai de la base. Mais elle reste vivante, et personne ne la redémarre :
redémarrer ne ferait pas revenir la base. Quand PostgreSQL revient, les
pods redeviennent prêts d'eux-mêmes.

L'erreur classique est de mettre la base dans la sonde de vie : chaque
panne de la base redémarre alors tous les pods, en boucle, et ils
retombent ensemble quand elle revient.

## L'utilisateur que le kubelet ne sait pas vérifier

Le premier déploiement de ce chapitre a échoué. Sept des douze déploiements
restaient bloqués, avec cette erreur, que la démonstration reproduit sur
un pod d'essai :

```text
== Un utilisateur par son nom
  état : CreateContainerConfigError
  Error: container has runAsNonRoot and image has non-numeric user (nonroot), cannot verify user is non-root
```

Les manifestes demandent `runAsNonRoot: true` : Kubernetes doit refuser un
conteneur qui tournerait en root. L'image dit `USER nonroot:nonroot`, un
nom. Pour savoir si ce nom est root, il faudrait lire le `/etc/passwd` de
l'image, ce que le kubelet ne fait pas ; il refuse donc. Les manifestes
donnent l'identifiant numérique de l'utilisateur de distroless :

```yaml
securityContext:
  runAsNonRoot: true
  runAsUser: 65532
  runAsGroup: 65532
```

L'autre correction, meilleure, est d'écrire `USER 65532:65532` dans le
Dockerfile : l'image dit alors elle-même un numéro, et le contrôle marche
sans aide. Les images du chapitre VIII.1 gardent le nom, pour que cette
erreur reste visible ici.
