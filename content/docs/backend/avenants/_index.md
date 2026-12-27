---
title: "V.8 Les avenants dans le service"
bookCollapseSection: true
weight: 8
---

# Chapitre V.8 — Les avenants dans le service

Le chapitre IV.6 a montré, sur un petit programme, qu'un fait d'assurance a
deux dates : le jour où il prend effet, et le jour où on l'apprend. Le
service Contrats, lui, écrasait encore ses garanties à chaque avenant. Ce
chapitre y porte la bitemporalité : dans l'agrégat, dans PostgreSQL, dans
l'API et dans les événements, avec la suspension pour prime impayée.

## Le fil rouge : le courrier égaré de Mme Martin, dans le service

Mme Martin a demandé de porter son plafond dégât des eaux à 5 000 € au
1er mars. Son courrier s'est égaré ; l'avenant est saisi le 5 avril. Un
dégât des eaux du 10 mars a été réglé le 20 mars avec le plafond de
2 000 €. Plus tard, une prime impayée suspend le contrat du 1er au 20 mai.

| Situation | Ce qui peut mal tourner |
|---|---|
| L'avenant écrase la garantie | on ne sait plus quel plafond s'appliquait le 10 mars, ni lequel on connaissait le 20 |
| L'avenant rétroactif réécrit une seule version | l'ajout du vol du 21 mars garde l'ancien plafond |
| Un script corrige l'historique à la main | deux versions disent deux plafonds pour le même jour |
| Sinistres ignore les faits nouveaux | il couvre un dégât des eaux en pleine suspension |

## Résultats clés

Les démonstrations sont des tests du service (`exemples/contrats`,
Go 1.27.5), sur l'agrégat, sur PostgreSQL 17 (Testcontainers) et sur l'API ;
la dernière lit le décodeur de `exemples/sinistres`.

| Mesure | Résultat |
|---|---|
| Plafond dégât des eaux du 10 mars, selon ce qu'on savait le 20 mars | 2 000 € |
| Le même, selon ce qu'on sait après l'avenant du 5 avril | 5 000 € |
| Versions après l'avenant du 5 avril | 6 lignes : 3 remplacées, 3 saisies le 5 avril, aucune effacée |
| Un avenant rétroactif, vu de la base | 1 `RemplacerVersion`, 2 `AjouterVersion`, 2 événements |
| Une version qui en recouvre une autre, écrite à la main | refusée par la contrainte d'exclusion (`23P01`) |
| Requêtes pour lister vingt contrats (test du chapitre V.2) | 2, comme avant l'historique |
| Couverture le 12 mai, par l'API de Contrats | `couvert false (contrat suspendu)` |
| Couverture le 12 mai, vue de Sinistres | couverte : `contrat.suspendu.v1` ignoré |

![L'historique bitemporel de H-1042 : trois saisies, les versions remplacées gardées ; pour le sinistre du 10 mars, la lecture du 20 mars donne 2 000 €, celle d'aujourd'hui 5 000 €](avenants.svg)

## Plan du chapitre

1. [Deux dates dans le service](dates/) : l'historique dans l'agrégat,
   l'avenant rétroactif, un changement et non une valeur, les faits
   publiés.
2. [L'historique en base](base/) : une table où rien ne s'efface, la
   lecture bitemporelle en SQL, la contrainte d'exclusion, ce que coûte
   l'historique.
3. [Suspendre, et répondre à Sinistres](couverture/) : la suspension,
   l'API de la couverture à une date, et ce que fait Sinistres des faits
   qu'il ne connaît pas.
