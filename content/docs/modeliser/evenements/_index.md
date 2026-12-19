---
title: "IV.4 Les événements du domaine"
bookCollapseSection: true
weight: 4
---

# Chapitre IV.4 — Les événements du domaine

Les ateliers de la partie II ont commencé par des événements : des faits
au passé, sur des post-it orange. Ce chapitre les fait entrer dans le code.
Un **événement du domaine** (*domain event*) est un fait survenu dans un
agrégat, qui intéresse d'autres parties du système : les sinistres doivent
savoir qu'un plafond a changé, la comptabilité qu'un contrat est résilié.

## Le fil rouge : le plafond que les sinistres ignoraient

Le plafond incendie de H-1042 est passé de 140 000 € à 200 000 € en mars.
Le contexte Sinistres garde une copie datée des garanties (chapitre III.2).
Il l'apprend comment ? Par un message « contrat modifié », qui l'oblige à
rappeler l'API des contrats ? Et si le message part avant que la base ait
validé le changement, ou s'il se perd après ?

| Situation | Ce qui peut mal tourner |
|---|---|
| Un message « contrat modifié », sans contenu | L'abonné rappelle l'API, et lit l'état d'aujourd'hui, pas celui du moment |
| Le message part après l'enregistrement | Une panne entre les deux, et l'événement est perdu |
| Le message part avant l'enregistrement | Une panne entre les deux, et l'événement annonce un fait qui n'a pas eu lieu |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/modele`) :

| Mesure | Résultat |
|---|---|
| Six commandes sur H-1042, dont une refusée | 5 événements, aucun pour la commande refusée |
| 1 000 contrats, événements maigres traités avec retard | 5 000 appels à l'API, 2 000 plafonds faux dans la copie datée |
| Les mêmes, événements riches | 0 appel, 0 plafond faux ; 5,7 fois plus d'octets |
| 1 000 enregistrements, une panne sur cinquante | enregistrer puis publier : 20 perdus ; publier puis enregistrer : 20 fantômes ; boîte d'envoi : 0 perdu, 0 fantôme, 20 doublons |

## Plan du chapitre

1. [Des faits au passé](passe/) : l'agrégat consigne ses événements, nommés
   dans le langage du métier.
2. [Ce que porte un événement](contenu/) : l'enveloppe et le contenu,
   l'événement maigre et l'événement riche.
3. [Publier sans perdre ni inventer](publication/) : trois ordres possibles,
   et la boîte d'envoi.
