---
title: "VIII.8.3 Restaurer le coffre"
weight: 3
---

# VIII.8.3 Restaurer le coffre

## Une base pas comme les autres

Le coffre (chapitre VII.5) garde une clé par contrat. Les données
personnelles de l'assuré sont scellées avec elle partout où elles sont
copiées : dans le journal d'événements, dans les couvertures de
Sinistres, dans les dossiers. Oublier une personne, c'est détruire sa
clé : toutes ses copies deviennent illisibles d'un coup.

Cette base a donc deux propriétés que les autres n'ont pas. Une clé qui
revient fait revenir une personne qui a demandé l'oubli. Une clé qui
manque efface, sans qu'on l'ait voulu, les données d'un client qui n'a
rien demandé. Une restauration peut faire les deux.

## Restaurer la sauvegarde de la nuit

La démonstration, [`demo.sh`](demo.sh), suit la journée du coffre. Mme
Martin souscrit un contrat la veille. La nuit, la sauvegarde du coffre
passe. Le jour, Mme Martin demande l'oubli (les deux gestes de la commande
`oubli` : la base de Contrats, puis la clé), et un autre contrat est
souscrit.

```text
== Avant la nuit : le contrat de Mme Martin
  souscrire H-28986646               : 201 ; clé dans le coffre : oui
  lu par Sinistres                   : 200, courriel « martin@example.com »

== La nuit : la sauvegarde du coffre
  sauvegarde : coffre-20261223T122947Z.dump

== Le jour : Mme Martin demande l'oubli, un autre contrat est souscrit
  oubli de H-28986646                : clé dans le coffre : non
  lu par Sinistres                   : 200, courriel «  »
  souscrire H-28990518               : 201 ; clé dans le coffre : oui
  lu par Sinistres                   : 200, courriel « martin@example.com »
```

Puis le coffre est perdu, et on le remonte depuis sa sauvegarde de la
nuit, par `pg_restore` :

```text
== Le coffre est perdu : restaurer la sauvegarde de la nuit
  sauvegarde                         : coffre-20261223T122947Z.dump
  clé de H-28986646                  : oui
  lu par Sinistres                   : 200, courriel « martin@example.com »
  clé de H-28990518                  : non
  lu par Sinistres                   : 200, courriel «  »
```

Les deux accidents à la fois. Mme Martin, oubliée le matin, est de
nouveau lisible dans Sinistres : sa clé était dans la sauvegarde. Le
contrat du jour ne l'est plus : sa clé n'y était pas encore. Aucune
erreur dans un cas comme dans l'autre : Sinistres lit ce que le coffre lui
donne.

## Rejouer les oublis

Un oubli est un fait du domaine, et une restauration ne doit pas le
défaire. Après avoir remonté le coffre, on rejoue donc les oublis survenus
depuis la sauvegarde. Il faut pour cela un registre des oublis, gardé
**ailleurs que dans le coffre**. Ici, c'est la base de Contrats : un
contrat dont l'assuré a été effacé.

```text
== Rejouer les oublis
  contrats oubliés, selon Contrats   : 1
  clés oubliées à nouveau            : 1
  lu par Sinistres, H-28986646       : 200, courriel «  »
  lu par Sinistres, H-28990518       : 200, courriel «  »
  lu par Contrats, H-28990518        : 200, courriel « martin@example.com »
```

Mme Martin est de nouveau oubliée. Le contrat du jour, lui, reste
illisible pour Sinistres : sa clé n'existe plus nulle part, et ses copies
scellées (la couverture, le fait `contrat.souscrit` dans le journal) ne se
liront plus jamais. Contrats a encore les données en clair, dans sa base ;
elles ne reviendront chez Sinistres que par un nouvel événement, à
concevoir.

Ce registre a une limite : il vit dans une base qu'on peut, elle aussi,
restaurer. Remonter la base de Contrats à un instant d'avant l'oubli
remettrait le nom de Mme Martin en clair, et effacerait la trace de sa
demande. Le registre des oublis doit survivre à **toutes** les
restaurations : un événement `assure-oublie` publié dans le journal, que
Redpanda garde hors de PostgreSQL, ou un registre à part, sauvegardé avec
ses propres règles. Après chaque restauration, quelle qu'elle soit, on
rejoue les oublis. Le livre le note comme une suite à donner : la
commande `oubli` ne publie pas encore d'événement.

## Le coffre mérite plus que les bases

D'où une règle qui semble inverser celle du chapitre VII.5. Les
sauvegardes du coffre y étaient gardées **moins longtemps** que celles des
contextes : une clé oubliée doit disparaître aussi des sauvegardes, au
bout de sept jours. C'est toujours vrai. Mais la perte de données admise
pour le coffre doit être **plus petite** que pour les bases : chaque clé
perdue efface un client. Le coffre a besoin de l'archivage continu de la
page [VIII.8.1](../erreur/), au moins, et d'une réplique, idéalement ;
ses journaux archivés suivent la même durée de rétention que ses
sauvegardes. En production, c'est l'argument pour un service de gestion de
clés (KMS, Vault) : répliqué, sauvegardé et restauré par ceux dont c'est
le métier.

> [!WARNING]
> Restaurer le coffre et les bases à des instants différents peut
> produire des clés sans données (sans gravité) et des données sans clé
> (perdues). L'ordre de reprise : le coffre d'abord, au plus près de
> l'instant de la panne, puis les bases, puis les oublis rejoués, puis les
> consommateurs replacés.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Une sauvegarde qu'on n'a jamais restaurée est une hypothèse** : la
  restauration se répète, se chronomètre, et ses résultats se comparent
  aux objectifs de perte et de durée, fixés avec le métier.
- **L'archivage des journaux fait la différence** : une sauvegarde de
  base par nuit, plus chaque segment archivé, permet de revenir à la
  transaction près, et de restaurer à côté pour reprendre seulement ce que
  l'erreur a détruit.
- **La perte se lit dans la configuration** : ce qui n'est pas archivé est
  perdu avec le disque, au plus `archive_timeout`. Une réplique synchrone
  la ramène à zéro.
- **Restaurer une base, c'est désaccorder un système** : le journal
  d'événements garde ce que la base a perdu, les consommateurs doivent
  être replacés, et leur idempotence rend le rejeu sans danger.
- **Le coffre se restaure à part, et mieux** : une sauvegarde rend les
  clés oubliées et perd les récentes. Les oublis se rejouent depuis un
  registre qui survit aux restaurations ; une clé perdue ne se rattrape
  pas.
