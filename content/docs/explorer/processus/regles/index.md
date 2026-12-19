---
title: "II.2.3 Les règles qui apparaissent"
weight: 3
---

# II.2.3 Les règles qui apparaissent

## Les politiques, des règles écrites

Le programme rassemble les politiques du mur ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
Politiques (règles réactives) :
  - Dès qu'un sinistre est déclaré
  - Dès qu'un dossier est ouvert
  - Si dommages estimés au-delà de 1 500 €
  - Dès qu'un expert est missionné
  - Dès qu'une prise en charge est décidée
  - Dès qu'un décompte est établi
  - Dès qu'une indemnité est versée
```

Chaque politique est une règle qu'il faudra coder, et dont il faudra
décider où elle vit. Elles ne se ressemblent pas toutes :

| Politique | Nature | Ce qu'elle deviendra |
|---|---|---|
| Dès qu'un sinistre est déclaré, ouvrir le dossier | enchaînement immédiat | un traitement dans le même contexte |
| Si dommages estimés au-delà de 1 500 €, missionner un expert | **règle métier**, avec un seuil | une règle du modèle, testée, avec un seuil configurable ou non (à demander) |
| Dès qu'un expert est missionné, prévenir l'assuré | notification | un consommateur d'événement, qui peut échouer et réessayer |
| Dès qu'une prise en charge est décidée, établir le décompte | passage à un autre métier | un événement d'intégration entre contextes |
| Dès qu'un décompte est établi, verser l'indemnité | appel à un système externe | un processus avec reprise sur erreur : une saga ([chapitre V.5](../../../backend/)) |

Le seuil de 1 500 € est la règle la plus intéressante. C'est un nombre que
tout le monde connaissait, mais que personne n'avait écrit. Il appelle des
questions précises : 1 500 € toutes taxes ? Avant ou après franchise ? Qui
peut le changer ? Le chapitre II.4 les traduit en exemples, qui
deviendront des tests.

## Les lectures, ce qu'il faut savoir pour décider

```text
Lectures (informations pour décider) :
  - Mes contrats en cours
  - Contrat à la date de survenance
  - Dossier et photos
  - Dommages, garanties, franchise
```

Chaque lecture est un écran, ou une partie d'écran, et une requête. « Mes
contrats en cours » est la page d'accueil de l'espace assuré
([partie VI](../../../interface/)). « Dommages, garanties, franchise » est
l'écran de décision du gestionnaire, qui rassemble des données de plusieurs
origines : un bon candidat pour une projection dédiée à la lecture
([chapitre V.6](../../../backend/)). « Contrat à la date de survenance »
demande une version historique du contrat, pas son état du jour : le
[chapitre IV.6](../../../modeliser/) y revient.

## Les points chauds, toujours

```text
Questions ouvertes (points chauds) :
  - Déclaration par téléphone, qui la saisit ?
  - Si refusée, qui signe le courrier ?
  - En dessous de 1 500 €, qui chiffre ?
  - Plafond de délégation du gestionnaire ?
```

Deux questions de la vue d'ensemble reviennent, plus précises ; deux sont
nouvelles. « En dessous de 1 500 €, qui chiffre ? » est née de l'écriture
de la politique : en rendant la règle explicite, on a vu son cas contraire.
C'est le principal intérêt de ce niveau.

## Du mur au code, déjà

Le mur de processus est assez précis pour annoncer la forme du logiciel :

| Sur le mur | Dans le code (plus tard) |
|---|---|
| Commande | une méthode du modèle, appelée par une API ou un consommateur |
| Événement | un événement du domaine, publié après la commande ([chapitre IV.4](../../../modeliser/)) |
| Politique | un consommateur d'événement, ou une règle du modèle |
| Lecture | une requête, ou une projection |
| Système externe | un adaptateur, derrière un port ([chapitre V.1](../../../backend/)) |
| Acteur | un rôle, et une autorisation ([partie VII](../../../securiser/)) |

Il manque une chose : **qui** reçoit chaque commande, et garde les règles qui
la valident. Ce sont les agrégats, et c'est l'objet du niveau suivant, la
conception ([chapitre II.3](../../)).

## Ce qu'il faut retenir du chapitre

- **Le niveau processus ajoute commandes, politiques et lectures** : chaque
  colonne se lit comme une phrase, de la décision à ses suites.
- **Six règles de grammaire repèrent les trous** : une commande sans
  événement, un événement sans cause, une politique qui ne mène à rien sont
  autant de questions à poser.
- **Les politiques sont les règles du métier, enfin écrites** : un seuil de
  1 500 € que tout le monde connaissait, et dont personne n'avait vu le cas
  contraire.
- **Les lectures annoncent les écrans et les requêtes** ; certaines, comme
  le contrat à la date de survenance, posent déjà des problèmes de modèle.
- **Le mur annonce la forme du logiciel**, mais pas encore qui garde les
  règles : c'est le rôle des agrégats, au niveau conception.
