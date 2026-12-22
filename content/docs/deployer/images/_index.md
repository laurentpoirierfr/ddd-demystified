---
title: "VIII.1 Les images"
bookCollapseSection: true
weight: 1
---

# Chapitre VIII.1 — Les images

Jusqu'ici, le système tourne sur un poste : des binaires compilés par
`go build`, lancés par un script, à côté de conteneurs pour PostgreSQL,
Redpanda, NATS et Keycloak. Pour le déployer dans Kubernetes, chaque
service doit devenir une **image** : un paquet qui contient le programme
et tout ce qu'il lui faut pour démarrer, identique d'un environnement à
l'autre.

Ce chapitre construit les sept images du système, regarde ce qu'elles
contiennent, et les rend reproductibles. Il les charge dans le cluster
minikube du livre, que le chapitre VIII.2 utilise.

## Le fil rouge : l'API Contrats, du poste au cluster

L'équipe de Contrats veut livrer son API. La première image qui marche
est la plus simple : l'image de Go, les sources copiées dedans, le binaire
compilé sur place. Elle démarre. Le reste est à découvrir.

| Situation | Ce qui peut mal tourner |
|---|---|
| L'image contient le compilateur, les sources, un shell | 1,6 Go à transférer, et tout ce qu'un intrus peut utiliser une fois entré |
| Des centaines de paquets Debian dans l'image | des vulnérabilités connues dans du code que le service n'appelle jamais |
| La configuration du poste copiée dans l'image | des identifiants de développement et des adresses `localhost` en production |
| Deux constructions des mêmes sources | deux images différentes : impossible de vérifier d'où vient celle qui tourne |
| Un cache partagé entre constructions | une construction qui casse, ou pire, qui réussit avec autre chose que le dépôt |

Résultats clés des démonstrations (Podman 5.7, Trivy 0.77, Go 1.27.5,
minikube 1.39, sur une seule machine) :

| Mesure | Image naïve | Image du livre |
|---|---|---|
| Taille de l'API Contrats | 1 663,7 Mo | 31,4 Mo |
| Paquets Debian installés | 208 | 6 |
| Vulnérabilités connues des paquets (Trivy) | 1 797, dont 2 critiques | 0 |
| Utilisateur | root | nonroot |
| Shell, gestionnaire de paquets, compilateur, sources | présents | absents |
| Deux constructions des mêmes sources | — | sans horodatage fixé : deux empreintes ; avec : une seule |

## Plan du chapitre

1. [Ce qu'il y a dans une image](contenu/) : l'image naïve et l'image en
   deux étapes, ce que chacune contient, et ce que Trivy y trouve.
2. [Une image par service](services/) : les sept images du système, le
   binaire qui dit de quoi il est fait, une configuration qui vient de
   l'environnement, le chargement dans minikube.
3. [Des images reproductibles](reproductible/) : la date, l'étiquette qui
   bouge, et un cache qui a menti pendant l'écriture de ce chapitre.
