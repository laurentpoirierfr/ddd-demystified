---
title: "III.4 Contextes et équipes"
bookCollapseSection: true
weight: 4
---

# Chapitre III.4 — Contextes et équipes

Un contexte délimité a un modèle, un langage, et **une équipe** qui le fait
évoluer. Le découpage du chapitre III.2 ne tient que si l'organisation le
suit : des équipes rangées autrement que les contextes finissent par
produire un logiciel rangé comme elles. C'est la loi de Conway, et le DDD
s'en sert au lieu de la subir.

## Le fil rouge : trois équipes pour un délai de déclaration

La compagnie est organisée par couche technique : une équipe des écrans, une
équipe des services, une équipe des données. Pour passer le tarif à la
surface du logement, il faut les trois : trois plannings, trois revues, deux
passages de relais. Et personne ne possède « la souscription » en entier.

| Situation | Ce qui peut mal tourner |
|---|---|
| Des équipes par couche technique | Chaque changement métier traverse toutes les équipes |
| Un contexte partagé par deux équipes | Le modèle se coupe en deux, comme l'organisation |
| Une équipe qui porte trop de contextes | Elle ne peut plus en connaître aucun en profondeur |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/strategie`, six changements de l'année) :

| Mesure | Par couche | Par contexte |
|---|---|---|
| Équipes mobilisées, au total | 13 | 10 |
| Changements faits par une seule équipe | 1 sur 6 | 4 sur 6 |
| Le changement transverse (garantie bris de glace) | 3 équipes | 4 équipes |
| Premier jet d'organisation par contexte | — | refusé : un contexte partagé par deux équipes |

## Plan du chapitre

1. [La loi de Conway](conway/) : la structure du logiciel copie celle de
   l'organisation ; deux organisations face aux mêmes changements.
2. [Team Topologies](topologies/) : quatre types d'équipes, trois modes
   d'interaction, et la carte des contextes traduite en relations entre
   équipes.
3. [Un contexte, une équipe](proprietaire/) : la règle, la charge
   cognitive, et une organisation refusée.
