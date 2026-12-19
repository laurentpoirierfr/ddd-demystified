---
title: "II.2 Event Storming de processus"
bookCollapseSection: true
weight: 2
---

# Chapitre II.2 — Event Storming de processus

La vue d'ensemble a montré toute l'histoire ; le vote a désigné la phase de
sinistre comme celle qui coûte le plus. Le **niveau processus** la reprend en
détail. Aux événements s'ajoutent trois couleurs : les **commandes** (ce que
quelqu'un décide de faire), les **politiques** (ce qui doit se passer quand
un événement survient) et les **lectures** (ce qu'il faut savoir pour
décider). Le mur devient une suite de causes et d'effets, assez précise pour
qu'on y voie les règles du métier.

## Le fil rouge : la déclaration du dégât des eaux de H-2087

L'assuré de H-2087 déclare son dégât des eaux depuis l'espace assuré, un
dimanche soir. Le lundi, il ne s'est rien passé. Le mardi, il appelle : son
dossier existe, mais personne ne sait s'il faut un expert.

| Situation | Ce qui peut mal tourner |
|---|---|
| Une commande sans événement | On ne sait pas si l'action a réussi, ni ce qui se passe ensuite |
| Un événement sans suite | Le dossier attend que quelqu'un y pense : le lundi perdu |
| Une règle implicite (« au-delà de 1 500 €, un expert ») | Chacun l'applique à sa façon, ou l'oublie |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/tableau`) :

| Tableau | Colonnes | Règles du niveau processus | Politiques | Points chauds |
|---|---|---|---|---|
| Premier passage | 4 | ❌ 4 règles sur 6 violées | 1 | 0 |
| Même morceau, corrigé | 4 | ✅ | 2 | 0 |
| Déclaration de sinistre complète | 10 | ✅ | 7 | 4 |

## Plan du chapitre

1. [La grammaire du processus](grammaire/) : qui décide, avec quelle
   information, ce qui se produit et ce qui s'ensuit ; un morceau mal formé,
   puis corrigé.
2. [La déclaration de sinistre](declaration/) : le processus complet, de la
   déclaration en ligne à la clôture du dossier.
3. [Les règles qui apparaissent](regles/) : les politiques, les lectures et
   les points chauds, ce qu'ils deviendront dans le code.
