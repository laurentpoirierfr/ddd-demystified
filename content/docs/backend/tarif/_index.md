---
title: "V.9 Le tarif dans le service"
bookCollapseSection: true
weight: 9
---

# Chapitre V.9 — Le tarif dans le service

Le chapitre IV.5 a sorti le calcul de la prime et les règles d'acceptation
du gestionnaire HTTP, sur un petit programme. Le service Contrats, lui, ne
savait pas encore faire un devis. Ce chapitre y porte ces règles, avec ce
que le service ajoute : des **grilles de tarif versionnées et datées**, un
**devis qui garde la grille qui l'a calculé**, et une prime qui
**s'explique après coup**, même quand la grille a été corrigée depuis.

## Le fil rouge : la grille 2027 corrigée après coup

Le 15 décembre 2026, la compagnie publie sa grille habitation 2027. Le
20 décembre, M. Garnier, sans compte, demande un devis pour son appartement
de 92 m² en zone 3, à partir du 1er janvier : 286,81 €. Le 5 janvier,
l'actuaire s'aperçoit que le coefficient de la zone 3 a été mal saisi :
140 % au lieu de 135 %. Le 6, le voisin de M. Garnier, même appartement,
obtient 279,17 €. Le 10, M. Garnier appelle : pourquoi lui paierait-il
plus ?

| Situation | Ce qui peut mal tourner |
|---|---|
| On corrige la grille en place | le devis de M. Garnier ne se refait plus ; personne ne peut dire d'où venaient ses 286,81 € |
| Le devis ne garde que sa prime | on sait combien, pas pourquoi : ni la grille, ni les règles, ni les facteurs |
| La grille se choisit à la date du jour | un contrat qui prend effet le 28 décembre est tarifé avec la grille 2027 |
| Le devis exige un compte | le prospect qui compare trois assureurs s'en va |
| La base accepte un `UPDATE` sur une grille | un script « de correction » réécrit le passé sans laisser de trace |

## Résultats clés

Les démonstrations sont des tests du service (`exemples/contrats`,
Go 1.27.5), sur le domaine, sur PostgreSQL 17 (Testcontainers) et sur
l'API.

| Mesure | Résultat |
|---|---|
| Prime de Mme Petit (chapitre IV.5), dans le service | 836,58 €, la même |
| Devis du 20/12/2026, effet au 01/01/2027 | `habitation 2027, version 1`, 286,81 €, en 4 lignes |
| Même jour, effet au 28/12/2026 | `habitation 2026, version 1`, 261,36 € |
| Le même risque après la correction du 05/01/2027 | `habitation 2027, version 2`, 279,17 € |
| Le devis du 20/12, expliqué le 10/01 | refait 286,81 €, à l'identique `true` ; aujourd'hui 279,17 € |
| `UPDATE` ou `DELETE` d'une grille publiée | refusés par la base (`23001`) |
| Risque non souscriptible, par l'API | 409, `urn:contrats:regle:non-souscriptible`, avec les raisons |
| Devis sans compte ; grilles sans compte | 201 ; 403 |

![Les grilles habitation en deux dates : la date d'effet choisit la grille, l'instant du devis choisit la version ; le devis du 20/12 garde la version 1, celui du 06/01 prend la version 2](tarif.svg)

## Plan du chapitre

1. [Les règles du chapitre IV.5, dans le service](regles/) : un paquet du
   domaine pour le tarif, la grille choisie à deux dates, le calcul ligne
   à ligne, les refus qui disent pourquoi.
2. [Corriger une grille sans réécrire le passé](grilles/) : la version
   suivante plutôt que la correction en place, l'explication d'un devis,
   des grilles que la base refuse de modifier.
3. [Le devis sans compte](devis/) : l'API ouverte à l'anonyme, ce qu'elle
   garde et ce qu'elle ne garde pas, les grilles réservées aux
   gestionnaires, le registre des menaces.
