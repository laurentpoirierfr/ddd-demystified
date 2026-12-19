---
title: "I.3.1 De l'atelier au cluster"
weight: 1
---

# I.3.1 De l'atelier au cluster

## Huit étapes, huit artefacts

Chaque partie du livre est une étape de la démarche. Chacune produit un
**artefact** concret, que l'étape suivante utilise.

![Les huit étapes de la démarche en deux rangées : comprendre, explorer, découper, modéliser, puis construire, interface, sécuriser, déployer. Une flèche en pointillés revient de la construction vers l'exploration.](demarche.svg)

| Étape | Artefact | Qui y participe |
|---|---|---|
| I. Comprendre | une culture du domaine, un premier glossaire | l'équipe, avec de la lecture et des questions |
| II. Explorer | le tableau d'Event Storming, le glossaire du langage omniprésent, des exemples | experts du métier et développeurs, en atelier |
| III. Découper | la carte des contextes, la liste des sous-domaines | architectes, responsables d'équipes, experts |
| IV. Modéliser | le modèle Go de chaque contexte, et ses tests | développeurs, avec les experts pour les règles |
| V. Construire | des services, leurs API et leurs événements | développeurs |
| VI. Interface | le BFF et l'application React | développeurs, avec les utilisateurs pour les écrans |
| VII. Sécuriser | le modèle de menaces, les règles d'autorisation, le journal d'audit | développeurs, sécurité, juristes |
| VIII. Déployer | les images, les manifestes, le cluster, les tableaux de bord | développeurs et exploitation |

Les quatre premières étapes sont le cœur du DDD ; les quatre suivantes
montrent que le modèle survit au contact de la technique. Un livre qui
s'arrête au modèle laisse croire que tout ira bien ensuite ; c'est souvent là
que le modèle se dégrade.

## Une boucle, pas une cascade

La démarche se lit dans l'ordre, mais elle ne se pratique pas en cascade. Le
modèle de la partie IV sera faux par endroits, et on ne le découvrira qu'en
codant, ou en production. Un malentendu découvert à n'importe quelle étape
renvoie à l'exploration : on réunit les experts, on corrige le langage, puis
le modèle, puis le code.

> [!TIP]
> Un bon signe qu'il faut revenir à l'exploration : un développeur qui
> invente un nom, faute d'en connaître un dans le langage du métier
> (`DossierHelper`, `StatutSpecial2`). Le mot manquant est une question à
> poser à un expert.

Le livre montre ces retours. Le [chapitre VIII.7](../../../deployer/) ajoute
une garantie à un domaine déjà en production, et suit la modification de
l'atelier jusqu'au cluster.

## Démontrer chaque étape

Comme dans le reste de la collection, chaque affirmation est démontrée :

- les **ateliers** de la partie II produisent un tableau décrit comme une
  donnée (`tableau.yaml`) ; un programme Go en génère le schéma et vérifie ce
  qu'il affirme : chaque commande produit un événement, chaque politique
  réagit à un événement qui existe ;
- le **modèle** est du Go qui compile, et ses règles sont des tests qui
  passent ;
- les **services** tournent avec une vraie base PostgreSQL et un vrai
  broker, dans des conteneurs jetables ;
- le **déploiement** tourne dans un cluster local, et sa sortie est recopiée
  dans les pages.

Suite : [L'application vue d'avion](../application/).
