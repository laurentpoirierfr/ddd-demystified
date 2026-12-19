---
title: "III.4.1 La loi de Conway"
weight: 1
---

# III.4.1 La loi de Conway

## L'énoncé

En 1968, Melvin Conway écrit, dans l'article *How Do Committees Invent?* :
toute organisation qui conçoit un système en produit un dont la structure
copie la structure de communication de l'organisation.

Ce n'est pas une règle à suivre ; c'est un constat. Trois équipes qui se
parlent peu produisent trois morceaux reliés par des interfaces étroites.
Une équipe des écrans, une des services et une des données produisent une
couche d'écrans, une couche de services et une base partagée : exactement
l'architecture en couches, avec le modèle unique du chapitre III.2 au fond.

## Deux organisations, six changements

Le programme compare deux organisations de la compagnie sur les six
changements de l'année (`exemples/strategie/equipes.yaml`). Chaque
changement touche certaines couches de certains contextes ; chaque équipe
couvre des couples (contexte, couche). Le programme compte les équipes qui
doivent travailler ensemble ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== go run . equipes compare equipes.yaml
changement                         par couche   par contexte
Tarif selon la surface             3            1
Nouveau motif de résiliation       2            1
Délai de 2 jours pour le vol       1            1
Indemnisation en valeur à neuf     2            1
Afficher la franchise au dossier   2            2
Garantie bris de glace             3            4
équipes mobilisées, au total       13           10
changements faits par une équipe   1 sur 6      4 sur 6
```

Par couche, un seul changement sur six est fait par une équipe seule : le
délai de déclaration, qui ne touche qu'une règle. Les autres passent de main
en main ([`resultats.txt`](resultats.txt)) :

```text
Organisation par couche :
  Tarif selon la surface             Données, Services, Écrans
  Nouveau motif de résiliation       Données, Services
  Délai de 2 jours pour le vol       Services
  Indemnisation en valeur à neuf     Données, Services
  Afficher la franchise au dossier   Services, Écrans
  Garantie bris de glace             Données, Services, Écrans
```

Par contexte, quatre changements sur six restent dans une équipe.

## Le changement qui coûte plus cher

Un changement coûte plus cher par contexte : la garantie bris de glace
touche la souscription, les contrats, les sinistres et l'espace assuré.
Quatre équipes, au lieu de trois ([`resultats.txt`](resultats.txt)) :

```text
Organisation par contexte :
…
  Garantie bris de glace             Contrats, Espace assuré, Sinistres, Souscription
```

Aucun découpage ne rend tous les changements locaux. Le bon découpage rend
locaux **les changements fréquents** : les règles d'un métier changent bien
plus souvent qu'un produit entier ne naît. Une nouvelle garantie est un
projet, qui se planifie entre équipes ; un nouveau délai, un plafond, un
motif de résiliation sont le quotidien, et ne doivent concerner qu'une
équipe.

> [!TIP]
> La **manœuvre inverse de Conway** consiste à organiser les équipes comme
> on veut que le logiciel soit découpé, plutôt que l'inverse. C'est ce que
> fait la compagnie ici : les contextes du chapitre III.2 dessinent les
> équipes.

Suite : [Team Topologies](../topologies/).
