---
title: "VIII.9.3 Refuser plutôt que tomber"
weight: 3
---

# VIII.9.3 Refuser plutôt que tomber

## La capacité a une fin

La page précédente a repoussé le goulot, puis l'a trouvé dans la machine
elle-même. Il y aura toujours une tempête plus forte que la capacité. La
question n'est pas d'éviter la saturation, mais de choisir **comment** le
système se comporte au-delà : en servant tout le monde de plus en plus
lentement, jusqu'à ne plus servir personne, ou en servant bien ceux qu'il
peut, et en disant vite aux autres de revenir.

Les deux limites de ce chapitre sont posées à l'entrée, dans Traefik, sur
la route des API de l'espace assuré
([`limites.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/base/entree/limites.yaml)) :
rien ne sert de laisser entrer un appel qu'on refusera plus loin.

## Par client

Un assuré ne déclare pas des dizaines de sinistres par seconde. Un client
qui le fait est un script, une boucle mal écrite, ou une attaque :

```yaml
rateLimit:
  average: 10
  period: 1s
  burst: 20
  sourceCriterion:
    requestHeaderName: Cookie
```

La clé est l'en-tête `Cookie`, donc la session de l'espace assuré : dix
déclarations par seconde, vingt d'avance. Au-delà, Traefik répond **429
Too Many Requests**, sans déranger le BFF ni Sinistres.

```text
== Un client qui insiste : une seule session, 100 déclarations par seconde
  demandé 100/s, obtenu 100/s, abandonnées 0
  durée p50 1 ms, p95 64 ms, p99 65 ms
  codes : 201 × 220, 429 × 1781
```

Vingt d'avance, puis dix par seconde pendant vingt secondes : 220
déclarations acceptées, le reste refusé en une milliseconde. La clé par
session suppose qu'il y a une session ; pour une API ouverte, on limite
par adresse IP (`ipStrategy`), avec les précautions que demandent les
proxies et les réseaux partagés.

## Pour tous

La limite par client ne protège pas d'une tempête : deux cents assurés à
dix par seconde, c'est déjà 2 000 déclarations par seconde, plus que la
capacité. Le second middleware plafonne le nombre d'**appels en cours** à
la fois, tous clients confondus :

```yaml
inFlightReq:
  amount: 100
```

Le chiffre vient de la mesure : un débit multiplié par une durée donne un
nombre d'appels simultanés (la loi de Little). Un peu plus de 1 000
déclarations par seconde en 20 à 60 ms, c'est quelques dizaines d'appels
en cours ; 100 laisse une marge. La démonstration,
[`demo.sh`](demo.sh), envoie 2 400 déclarations par seconde, deux fois la
capacité, à 2 pods d'API et 2 pods de BFF, sans puis avec le plafond :

```text
== La tempête : 200 assurés, 2400 déclarations par seconde, sans plafond
  demandé 2400/s, obtenu 636/s, abandonnées 49978
  durée p50 984 ms, p95 3597 ms, p99 10000 ms
  codes : 0 × 357, 201 × 21666

== La même, avec le plafond d'appels en cours
  plafond                            : 100 appels en cours
  demandé 2400/s, obtenu 2361/s, abandonnées 1001
  durée p50 62 ms, p95 115 ms, p99 142 ms
  codes : 201 × 42307, 429 × 28688
```

Sans plafond, le système accepte tout et sert mal : une file se forme
partout (Traefik, le BFF, l'API), chaque déclaration attend derrière les
autres, une sur vingt attend plus de 3,6 secondes, et les clients
abandonnent. Avec le plafond, il sert **deux fois plus** de déclarations,
en 115 ms au 95e centile, et refuse vite les autres. Refuser n'a pas fait
baisser le débit : la file supprimée était du travail perdu.

Le 429 demande à l'écran de faire sa part : dire à l'assuré que le service
est très demandé et réessayer un peu plus tard, avec un délai qui
s'allonge et un peu de hasard pour que tous ne reviennent pas à la même
seconde. Grâce à la clé d'idempotence (pages [V.3.1](../../../backend/api/commandes/) et [VI.2.3](../../../interface/frontend/une-fois/)), réessayer une
déclaration ne la crée jamais deux fois.

## Les opérations planifiées

Une tempête n'est pas le seul moment où le service perd des pods. Mettre
un nœud à jour, c'est le vider (`kubectl drain`) : Kubernetes en évince
les pods, qui redémarrent ailleurs. Sans précaution, il peut évincer les
deux pods d'un service en même temps.

Un **budget de perturbation** (PodDisruptionBudget,
[`budgets.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/base/disponibilite/budgets.yaml))
le lui interdit : pour l'API Contrats, l'API Sinistres, le BFF, la
passerelle et le menu, au plus un pod absent à la fois.

```text
== Vider le nœud : l'éviction des pods de l'API Sinistres, un à un
  budget                             : au plus 1 pod absent à la fois
  premier pod                        : accordée
  second pod, aussitôt               : refusée : Cannot evict pod as it would violate the pod's disruption budget
  second pod, remplaçant prêt        : accordée
  pods prêts                         : 2
```

La seconde éviction est refusée tant que le remplaçant de la première
n'est pas prêt ; `kubectl drain` réessaie, et passe ensuite. Le budget ne
protège que des gestes **volontaires** : une panne de nœud ne demande pas
la permission. Et un budget trop strict (aucun pod absent, ou un service à
un seul pod) bloque le vidage du nœud pour toujours.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Mesurer avant de régler** : une charge en modèle ouvert, des
  centiles et non des moyennes, et regarder ce que le système **attend**.
  Ici, ni le processeur ni la mémoire : un verrou.
- **Un invariant global est un goulot global** : la chaîne d'audit
  verrouillée à chaque geste limitait tout le système, quel que soit le
  nombre de pods. Scellée par lots, elle reste une chaîne, et cède sa
  place.
- **Rendre un service extensible déplace le goulot** : après Sinistres, le
  BFF, puis les connexions à PostgreSQL, que PgBouncer met en commun ; et
  à la fin, la machine.
- **L'autoscaler suit en minutes, la tempête arrive en secondes** : des
  demandes de processeur justes, des pods montés à l'avance pour un pic
  annoncé, et l'entrée protégée pour le reste.
- **Refuser vite vaut mieux que servir lentement** : une limite par client,
  un plafond pour tous, des 429 que l'écran sait réessayer ; et un budget
  de perturbation pour que les opérations planifiées n'arrêtent pas le
  service.
