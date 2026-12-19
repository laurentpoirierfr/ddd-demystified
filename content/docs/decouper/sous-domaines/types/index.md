---
title: "III.1.2 Cœur, support, générique"
weight: 2
---

# III.1.2 Cœur, support, générique

## Trois types

Eric Evans distingue trois types de sous-domaines, selon ce qu'ils
apportent à l'entreprise.

| Type | Ce qu'il est | À la compagnie |
|---|---|---|
| **Cœur** (*core domain*) | ce qui distingue l'entreprise de ses concurrents, ce pour quoi les clients la choisissent | la tarification, la gestion des sinistres |
| **Support** (*supporting subdomain*) | nécessaire au cœur, propre à l'entreprise, mais sans avantage concurrentiel | la gestion des contrats, les recours |
| **Générique** (*generic subdomain*) | nécessaire, mais le même dans toutes les entreprises | la comptabilité, la gestion des identités |

La question décisive est celle de la **différenciation** : « Si nous
faisions cela exactement comme nos concurrents, perdrions-nous des
clients ? » Pour la comptabilité, non : elle suit le plan comptable, comme
partout. Pour la tarification, oui : un tarif mieux ajusté au risque attire
les bons risques et laisse les mauvais aux concurrents. Pour la gestion des
sinistres, oui aussi : c'est le moment où l'assuré juge sa compagnie.

## Deux notes par sous-domaine

Pour sortir des impressions, l'atelier note chaque sous-domaine sur deux
axes, de 1 à 5, comme le proposent les *Core Domain Charts* de Nick Tune :

- la **différenciation** : ce que le sous-domaine apporte face aux
  concurrents ;
- la **complexité du modèle** : le nombre de règles, d'exceptions,
  d'évolutions.

La direction, les responsables métier et les architectes notent ensemble ;
les désaccords sont discutés, comme les points chauds d'un Event Storming.
Le résultat est dans `sousdomaines.yaml` ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
Sous-domaine             diff. cplx.  type       stratégie
Tarification                 5     5  cœur       construire, DDD complet
Gestion des sinistres        4     4  cœur       construire, DDD complet
Indemnisation                4     4  cœur       construire, DDD complet
Souscription                 4     3  cœur       construire, DDD complet
Gestion des contrats         3     3  support    construire, modèle sobre
Recours                      2     3  support    construire, modèle sobre
Encaissement des primes      2     2  support    construire en CRUD
Identité et accès            1     4  générique  acheter un logiciel éprouvé
Comptabilité générale        1     4  générique  acheter un logiciel éprouvé
Courriers et SMS             1     1  générique  service externe
Annuaire des agences         1     1  générique  service externe
Total : 4 cœur, 3 support, 4 générique
```

Le programme range chaque sous-domaine d'après sa différenciation : 4 ou 5
pour le cœur, 2 ou 3 pour le support, 1 pour le générique. La complexité ne
change pas le type ; elle change la stratégie (page suivante).

![La carte des sous-domaines : différenciation en abscisse, complexité en ordonnée, trois bandes verticales (générique, support, cœur). La tarification est en haut à droite ; l'identité et la comptabilité, en haut à gauche ; les courriers et l'annuaire, en bas à gauche.](sousdomaines.svg)

## Lire la carte

Trois zones de la carte méritent l'attention.

- **En haut à droite** : la tarification, très différenciante et très
  complexe. C'est le cœur du cœur, là où le DDD rapporte le plus.
- **En haut à gauche** : l'identité et la comptabilité, complexes mais
  génériques. C'est la zone dangereuse : leur complexité attire les
  développeurs, qui ont envie de les construire, alors que des logiciels
  éprouvés existent. Construire sa propre gestion des identités, c'est
  refaire, moins bien, ce que Keycloak fait déjà.
- **Le milieu** : la gestion des contrats, notée 3 partout. Le groupe a
  hésité : les avenants et les échéances ont des règles, mais toutes les
  compagnies les gèrent de la même façon. Elle reste en support.

> [!WARNING]
> Les notes sont des jugements, pas des mesures. Leur valeur est dans la
> discussion qui les produit, et dans l'accord obtenu entre la direction et
> les équipes. Une carte remplie par un architecte seul ne vaut que son avis.

Suite : [Où investir](../investir/).
