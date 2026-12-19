---
title: "IV.2.3 La taille d'un agrégat"
weight: 3
---

# IV.2.3 La taille d'un agrégat

## La tentation du grand agrégat

Puisque l'agrégat garde la cohérence, pourquoi ne pas tout y mettre : le
contrat, ses avenants, son échéancier de paiements, ses dossiers de
sinistre ? Tout serait toujours cohérent.

Le prix se paie à chaque opération : un agrégat se charge en entier, se
modifie en entier, s'enregistre en entier. Et deux personnes qui le
modifient en même temps entrent en conflit, même si l'une paie une
mensualité et l'autre instruit un sinistre.

## Une année simulée

Le programme simule une année d'activité sur 10 000 contrats, avec une
graine fixe : de 0 à 3 avenants par contrat (15 minutes chacun), un paiement
en ligne par mois (1 minute), et pour un contrat sur dix un sinistre, avec
8 à 20 actions d'un gestionnaire sur deux mois (30 minutes chacune). Il
compare deux découpages :

- **un agrégat** : le contrat contient tout, avec cinq ans d'historique ;
- **trois agrégats** : le contrat et ses avenants, l'échéancier de l'année,
  le dossier de sinistre.

Un conflit est une opération qui commence sur un agrégat pendant qu'une
autre le modifie encore ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== go run . taille
Une année, 10 000 contrats (graine 42)
                                           un agrégat        trois
opérations                                     149160       149160
conflits (même agrégat, même moment)               74            3
entités chargées par opération                   82.2          6.8
```

Mêmes opérations, mais vingt-cinq fois moins de conflits, et douze fois
moins d'objets chargés à chaque fois. Les 3 conflits restants sont deux
paiements tombés à la même minute sur un même échéancier : de vrais
conflits, rares, que le chapitre IV.3 apprend à détecter.

Ces chiffres dépendent des hypothèses de la simulation (durées, fréquences),
qui sont plausibles mais inventées ; l'ordre de grandeur de l'écart, lui,
tient à la structure : dans le grand agrégat, des opérations sans rapport
se gênent.

## Les règles de Vaughn Vernon

Vaughn Vernon, dans *Implementing Domain-Driven Design*, résume la
conception des agrégats en quatre règles :

| Règle | À la compagnie |
|---|---|
| **Protéger les vrais invariants** dans l'agrégat | les garanties sont dans le contrat, parce que la catastrophe naturelle et les plafonds les lient |
| **Concevoir de petits agrégats** | le dossier de sinistre et l'échéancier sont des agrégats à part |
| **Référencer les autres agrégats par leur identité** | le dossier garde le numéro du contrat, et une copie datée de ses garanties (chapitre III.2), pas un pointeur vers le contrat |
| **Cohérence à terme entre agrégats** | un paiement manqué suspend le contrat plus tard, par un événement (chapitre IV.4), pas dans la même transaction |

La question à poser pour chaque objet : **quel invariant m'oblige à le
modifier en même temps que la racine ?** Si aucun, il est ailleurs. Les
ateliers du chapitre II.3 avaient déjà tracé ces frontières : le dossier et
le décompte étaient deux agrégats, avec leurs invariants propres.

## Ce qu'il faut retenir du chapitre

- **Une entité a une identité qui dure**, des attributs qui changent ; on
  la compare par son identité, jamais avec `==`.
- **Un agrégat groupe ce qui doit rester cohérent ensemble**, derrière une
  racine, seule porte d'entrée, qui vérifie tous les invariants à chaque
  modification.
- **La racine fait tout ou rien** : un refus ne laisse jamais l'agrégat à
  moitié modifié ; en Go, elle ne rend jamais ses tranches internes.
- **Un agrégat se veut petit** : un grand agrégat charge des dizaines
  d'objets et fait se heurter des opérations sans rapport, 74 conflits
  contre 3 sur l'année simulée.
- **Entre agrégats, une référence par identité et la cohérence à terme** :
  le dossier garde le numéro du contrat, pas le contrat.
