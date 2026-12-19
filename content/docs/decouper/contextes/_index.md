---
title: "III.2 Les contextes délimités"
bookCollapseSection: true
weight: 2
---

# Chapitre III.2 — Les contextes délimités

Le chapitre II.5 l'a montré : « contrat » ne veut pas dire la même chose pour
la souscription et pour la gestion. Un **contexte délimité** (*bounded
context*) est la frontière à l'intérieur de laquelle un modèle, et le langage
qui va avec, s'appliquent sans ambiguïté. Au-delà de la frontière, un autre
modèle prend le relais, avec ses propres mots. C'est la notion centrale du
DDD stratégique, et celle qui découpe le logiciel.

## Le fil rouge : le contrat à vingt-trois champs

La compagnie a un seul type `Contrat`, partagé par la souscription, la
gestion des contrats, les sinistres et la comptabilité. Chaque équipe y a
ajouté ses champs. Il en compte vingt-trois. Quand la comptabilité ajoute une
provision, les quatre équipes doivent relire, recompiler et redéployer.

| Situation | Ce qui peut mal tourner |
|---|---|
| Chaque équipe ajoute ses champs au modèle commun | Le modèle grossit sans fin ; personne ne le comprend en entier |
| Un champ change de sens pour une équipe | Les trois autres le lisent avec l'ancien sens |
| Une modification pour un métier | Les quatre équipes doivent se coordonner pour livrer |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/contextes`) :

| Mesure | Résultat |
|---|---|
| Champs du contrat unique | 23 |
| Champs utilisés par chaque métier | souscription 10, gestion 12, sinistres 8, comptabilité 6 |
| Champs utilisés par les quatre métiers | 1 : le numéro |
| Part de champs communs entre deux métiers | de 0,08 (sinistres et comptabilité) à 0,33 (gestion et sinistres) |
| Modèle par contexte | quatre modèles de 5 à 10 champs, reliés par le numéro |

## Plan du chapitre

1. [Un modèle pour tout](unique/) : le contrat unique, ce que chaque
   métier en utilise, et pourquoi il ne cesse de grossir.
2. [Le contexte délimité](delimite/) : un modèle par contexte, chacun
   petit et précis, et ce qui les relie.
3. [Trouver les frontières](frontieres/) : les indices qui révèlent une
   frontière, et les contextes retenus pour la compagnie.
