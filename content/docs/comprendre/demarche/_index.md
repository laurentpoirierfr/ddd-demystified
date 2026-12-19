---
title: "I.3 La démarche du livre"
bookCollapseSection: true
weight: 3
---

# Chapitre I.3 — La démarche du livre

Ce livre ne présente pas le DDD comme un catalogue de motifs. Il le suit
comme une démarche, appliquée de bout en bout à la compagnie d'assurance :
on part d'un mur de post-it et on arrive à une application qui tourne dans
un cluster. Ce chapitre donne la carte du voyage : les étapes, ce que chacune
produit, l'application visée, et les outils.

## Le fil rouge : la déclaration d'un sinistre

Un seul parcours sert de repère dans tout le livre : l'assuré de H-2087
déclare son dégât des eaux depuis l'espace assuré, et reçoit son indemnité.
Chaque partie le reprend sous un autre angle.

| Partie | Ce qu'elle fait de la déclaration |
|---|---|
| II. Explorer | la raconte sur un mur, événement par événement, avec les gestionnaires |
| III. Découper | décide quels contextes y participent, et qui est propriétaire de quoi |
| IV. Modéliser | écrit en Go les règles du dossier de sinistre et du décompte |
| V. Construire | en fait des services, des API et des événements, jusqu'au règlement |
| VI. Interface | construit l'écran de déclaration et son BFF |
| VII. Sécuriser | vérifie que seul l'assuré déclare sur son contrat, et trace chaque décision |
| VIII. Déployer | fait tourner le parcours dans Kubernetes, et le suit dans les traces |

Les outils sur la machine de l'auteur ([`demo.sh`](outils/demo.sh)) :

| Outil | Version |
|---|---|
| Go | 1.27.4 |
| Podman | 5.7.0 |
| kubectl | 1.37.2 |
| minikube | 1.39.0 |
| Hugo | 0.169.0 |

## Plan du chapitre

1. [De l'atelier au cluster](etapes/) : les huit étapes, l'artefact que
   chacune produit, et pourquoi la démarche boucle au lieu de descendre en
   cascade.
2. [L'application vue d'avion](application/) : le BFF, quatre services,
   une base par contexte, des événements, et ce qui peut encore changer.
3. [Les outils et les exemples](outils/) : la pile technique, les deux
   squelettes de départ, et comment lancer une démonstration.
