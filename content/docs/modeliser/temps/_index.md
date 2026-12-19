---
title: "IV.6 Le temps dans le domaine"
bookCollapseSection: true
weight: 6
---

# Chapitre IV.6 — Le temps dans le domaine

L'assurance vit de dates : date d'effet, date de survenance, date de
déclaration, date de règlement (chapitre I.2). Mais il en est une que les
modèles oublient : la **date de saisie**, le jour où le système a appris
un fait. Quand un avenant est saisi en avril avec effet au 1er mars, les
deux dates divergent, et la question « quel était le plafond le 10 mars ? »
a deux réponses justes.

## Le fil rouge : l'avenant qui arrive après le sinistre

Mme Martin a demandé en février de porter son plafond dégât des eaux à
5 000 € au 1er mars. Son courrier s'est égaré ; l'avenant n'est saisi que
le 5 avril, avec effet au 1er mars. Entre-temps, un dégât des eaux du
10 mars a été réglé le 20 mars, avec le plafond de 2 000 €.

| Situation | Ce qui peut mal tourner |
|---|---|
| Le plafond est écrasé à chaque saisie | On ne sait plus quel plafond s'appliquait avant |
| L'historique ne garde que les dates d'effet | On ne sait plus ce qu'on savait le jour du règlement ; il paraît faux |
| L'avenant rétroactif ne déclenche rien | Le sinistre reste réglé avec l'ancien plafond ; l'assurée est lésée |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/modele`) :

| Mesure | Écrasé | Effet seul | Bitemporel |
|---|---|---|---|
| Plafond qui s'appliquait le 10/03 | 5 000 € | 5 000 € | 5 000 € |
| Plafond connu le 20/03, jour du règlement | ? | ? | 2 000 € |
| Plafond qui s'appliquait le 10/02 | ? | 2 000 € | 2 000 € |

Le dossier réglé le 20/03 : 2 000 € versés, 2 500 € dus avec le plafond
réel, **500 € de complément**.

## Plan du chapitre

1. [Deux dates pour un fait](dates/) : la date d'effet et la date de saisie,
   et trois façons de garder une valeur.
2. [L'avenant rétroactif](retroactif/) : ce qu'il change aux dossiers déjà
   réglés.
3. [La bitemporalité](bitemporel/) : ne jamais effacer, et lire selon deux
   dates.
