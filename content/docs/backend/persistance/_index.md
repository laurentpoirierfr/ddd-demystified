---
title: "V.2 La persistance"
bookCollapseSection: true
weight: 2
---

# Chapitre V.2 — La persistance

Le port `ContratRepository` du chapitre V.1 promet d'enregistrer un contrat
entier et de le rendre tel qu'il était, invariants vérifiés. Ce chapitre
ouvre l'adaptateur PostgreSQL qui tient cette promesse : un agrégat sur deux
tables, du SQL écrit à la main et du Go généré par sqlc, un schéma versionné
par des migrations, et une règle de conception qui décide de tout le reste :
**un agrégat par transaction**.

## Le fil rouge : le plafond que tout le monde modifie

Le contrat H-1042 de Mme Martin est enregistré avec ses trois garanties.
Une conseillère porte le plafond dégât des eaux à 5 000 € ; au même moment,
un autre conseiller du service traite une réclamation sur le même contrat.

| Situation | Ce qui peut mal tourner |
|---|---|
| Le contrat est lu, puis ses garanties une à une, pour chaque contrat d'une liste | Vingt contrats affichés coûtent quarante requêtes (le N+1) |
| Une requête cite une colonne renommée par une migration | L'erreur apparaît en production, à la première exécution |
| Deux conseillers enregistrent le même contrat | La seconde écriture efface la première ; ou l'événement est publié pour une modification perdue |

Résultats clés des démonstrations (Go 1.27.4, PostgreSQL 17 par
Testcontainers, module `exemples/contrats`) :

| Mesure | Résultat |
|---|---|
| Une modification de plafond | 1 transaction : 2 lectures, 3 écritures, 1 événement dans l'outbox |
| Lister vingt contrats | 2 requêtes, contre 40 en les lisant un par un |
| Une colonne inconnue dans une requête | refusée par sqlc à la génération, sauf dans l'argument d'une fonction |
| 8 conseillers × 25 commandes sur un même contrat | environ 60 % de 409 malgré 3 essais ; aucune modification perdue |
| Les mêmes, chacun sur son contrat | 200 réussies, 0 conflit |

## Plan du chapitre

1. [Du modèle aux tables](depot/) : l'agrégat sur deux tables, ce qu'une
   commande envoie à la base, et une liste sans N+1.
2. [Le SQL écrit, le Go généré](sqlc/) : les migrations embarquées, les
   requêtes nommées, et ce que sqlc vérifie ou non.
3. [Un agrégat par transaction](transaction/) : le verrou optimiste sous
   concurrence, la relance d'une commande, et ce qui ne tient pas dans une
   transaction.
