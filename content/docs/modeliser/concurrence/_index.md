---
title: "IV.3 Invariants et concurrence"
bookCollapseSection: true
weight: 3
---

# Chapitre IV.3 — Invariants et concurrence

Le chapitre IV.2 a confié les invariants à la racine de l'agrégat. Elle les
garde bien, tant qu'une seule personne modifie le contrat. Mais deux
gestionnaires peuvent ouvrir le même contrat au même moment : chacun voit
un contrat valide, chacun fait un changement valide, et l'ensemble ne l'est
plus. Ce chapitre enregistre l'agrégat dans PostgreSQL et le protège avec
un **verrou optimiste**.

## Le fil rouge : le déménagement et le plafond

Alice enregistre le déménagement de Mme Martin vers un logement de
150 000 €. Au même moment, Bruno, qui ne le sait pas, porte le plafond
incendie à 280 000 €, ce que l'ancien logement de 300 000 € permettait.
Chacun a raison seul ; ensemble, le plafond dépasse la valeur du bien.

| Situation | Ce qui peut mal tourner |
|---|---|
| Chacun enregistre tout le contrat | Le dernier écrase le premier : un changement est perdu sans bruit |
| Chacun met à jour sa colonne | Les deux passent, et le contrat en base viole un invariant |
| Le verrou optimiste | Le second est refusé, relit, et l'agrégat juge son changement sur l'état réel |

Résultats clés de la démonstration (Go 1.27.4, PostgreSQL 18 dans un
conteneur, sqlc 1.31.1, golang-migrate 4.20.1) :

| Mesure | Résultat |
|---|---|
| Sans verrou, enregistrement complet | le déménagement d'Alice est perdu, en base : bien 300 000 €, plafond 280 000 € |
| Sans verrou, mises à jour partielles | les deux passent ; le contrat ne se relit plus : plafond 280 000 € pour un bien de 150 000 € |
| Verrou optimiste | Bruno reçoit un conflit ; il relit la version 2, et l'agrégat refuse son plafond |
| Verrou optimiste, changements compatibles | Chloé reçoit un conflit, rejoue, réussit au deuxième essai : version 3 |
| Migrations | 2 migrations, montées, redescendues, remontées ; code sqlc à jour |

## Plan du chapitre

1. [Deux modifications simultanées](simultanes/) : l'agrégat dans
   PostgreSQL, et ce qui arrive sans verrou.
2. [Le verrou optimiste](verrou/) : une version, une condition, un conflit,
   et la commande rejouée.
3. [Le schéma : migrations et sqlc](migrations/) : le schéma qui évolue par
   migrations, et les requêtes vérifiées par sqlc.
