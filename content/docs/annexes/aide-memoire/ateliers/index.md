---
title: "C.1 Les ateliers"
weight: 1
---

# C.1 Les ateliers

## La légende de l'Event Storming

![La légende de l'Event Storming sur deux moments d'un sinistre : une lecture verte « Dossier du sinistre », un acteur jaune « Gestionnaire », une commande bleue « Missionner un expert », un agrégat jaune pâle « Dossier de sinistre », un événement orange « Expert missionné », une politique violette, puis une seconde commande traitée par un système externe rose, et un point chaud rouge.](../../../explorer/vue-ensemble/atelier/legende.svg)

| Post-it | Ce qu'il représente | Exemple | Dès le niveau |
|---|---|---|---|
| **Événement** (orange) | un fait du métier, au passé | « Expert missionné » | vue d'ensemble |
| **Point chaud** (rouge) | une question, un désaccord, un problème connu | « Combien de relances avant suspension ? » | vue d'ensemble |
| **Acteur** (petit, jaune) | la personne ou le rôle qui décide | Gestionnaire | vue d'ensemble |
| **Système externe** (rose) | ce qui agit hors de notre périmètre | la banque, le cabinet d'expertise | vue d'ensemble |
| **Commande** (bleu) | une intention, une décision | « Missionner un expert » | processus |
| **Politique** (violet) | une règle réactive : « dès que…, alors… » | « Dès qu'un expert est missionné, prévenir l'assuré » | processus |
| **Lecture** (vert) | l'information dont l'acteur a besoin pour décider | « Dossier du sinistre » | processus |
| **Agrégat** (grand, jaune pâle) | ce qui reçoit la commande et garde les règles | « Dossier de sinistre » | conception |

Source : [II.1.1](../../../explorer/vue-ensemble/atelier/).

## Les trois niveaux

| Niveau | Question | Qui | Ce qui en sort | Où |
|---|---|---|---|---|
| **Vue d'ensemble** | que se passe-t-il dans tout le domaine ? | une douzaine de personnes, plusieurs métiers | la ligne de temps, les phases, les points chauds, les premières frontières | [II.1](../../../explorer/vue-ensemble/) |
| **Processus** | comment se déroule ce processus, pas à pas ? | ceux qui le vivent | la grammaire complète, les règles qui apparaissent | [II.2](../../../explorer/processus/) |
| **Conception** | qui reçoit chaque commande, et quels invariants garde-t-il ? | le métier et les développeurs d'un contexte | les agrégats, leurs invariants, leurs frontières de cohérence | [II.3](../../../explorer/conception/) |

## La grammaire du processus

Chaque règle est une question que la facilitatrice pose devant le mur
([II.2.1](../../../explorer/processus/grammaire/)) :

| Règle | Question devant le mur |
|---|---|
| chaque événement est un fait passé | « Qu'est-ce qui s'est passé, exactement ? » |
| chaque commande produit un événement | « Et alors ? Comment sait-on que c'est fait ? » |
| chaque commande a un déclencheur | « Qui fait ça ? Ou qu'est-ce qui le déclenche ? » |
| chaque événement a une cause | « D'où vient ce fait ? » |
| chaque politique réagit à un événement | « Dès que quoi ? » |
| chaque politique déclenche une commande | « Et que fait-on, concrètement ? » |

La phrase à retenir : un **acteur**, qui a consulté une **lecture**, décide
une **commande**, reçue par un **agrégat** ou un **système externe**, qui
produit un **événement** ; une **politique** réagit à l'événement et
déclenche la commande suivante.

## L'Example Mapping

| Carte | Ce qu'elle porte |
|---|---|
| **Jaune** | l'histoire, en haut de la table |
| **Bleue** | une règle, sous l'histoire ; une carte par règle |
| **Verte** | un exemple concret d'une règle, sous elle ; plusieurs par règle |
| **Rouge** | une question à laquelle personne ne sait répondre |

| Ce qu'on voit | Ce que cela signifie |
|---|---|
| beaucoup de cartes bleues | l'histoire est trop grosse : la couper |
| beaucoup de cartes rouges | le métier n'est pas prêt : poser les questions d'abord |

Chaque carte verte devient un test *given-when-then*
([II.4.3](../../../explorer/recits-exemples/tests/), [V.7.1](../../../backend/tests/scenarios/)).
Source : [II.4.2](../../../explorer/recits-exemples/carte/).

## Quel atelier choisir

| Besoin | Atelier | Durée |
|---|---|---|
| découvrir un domaine, trouver ses phases et ses frontières | Event Storming, vue d'ensemble | une demi-journée ou plus |
| comprendre un processus et ses règles | Event Storming de processus | deux heures environ |
| placer les agrégats avant d'écrire le code | Event Storming de conception | par contexte, après le processus |
| comprendre le travail réel sur un cas | Domain Storytelling | une heure |
| préciser une règle avant de la coder | Example Mapping | vingt-cinq minutes par histoire |
| fixer les mots d'un contexte | le glossaire vivant, relu à chaque atelier | en continu |

Sources : [II.4](../../../explorer/recits-exemples/), [II.5](../../../explorer/langage/).
