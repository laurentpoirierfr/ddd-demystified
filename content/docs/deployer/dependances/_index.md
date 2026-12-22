---
title: "VIII.3 Les dépendances dans le cluster"
bookCollapseSection: true
weight: 3
---

# Chapitre VIII.3 — Les dépendances dans le cluster

Au chapitre VIII.2, PostgreSQL, Redpanda et NATS tournaient sans disque :
un pod redémarré, et les contrats, les événements, les clés du coffre
disparaissaient. Tous les services se connectaient à PostgreSQL avec le
compte `postgres`, qui peut tout. Et le BFF n'avait qu'une copie, parce
qu'il gardait les sessions en mémoire.

Ce chapitre rend les dépendances solides. Chacune a son disque. Chaque
contexte a sa base et deux comptes : l'un passe les migrations, l'autre
sert les données. Le coffre des clés a son instance, ses comptes et ses
sauvegardes. Les sessions du BFF vont dans Valkey, et le BFF passe à deux
copies.

Les promesses des chapitres précédents sont tenues ici : un compte qui n'a
sur le journal d'audit que l'ajout et la lecture (VII.4), le coffre hors
des bases des contextes et ses sauvegardes qui expirent (VII.5), un menu
que son service ne peut que lire (VII.7).

## Le fil rouge : le contrat de Mme Martin, après une panne

M. Lefebvre souscrit H-1042 ; le contrat est dans la base de Contrats, son
événement dans Redpanda, sa couverture dans la base de Sinistres, la clé
de Mme Martin dans le coffre. Puis tout redémarre.

| Situation | Ce qui peut mal tourner |
|---|---|
| Le pod de PostgreSQL redémarre | les contrats disparaissent avec le conteneur |
| Une faille dans l'API Contrats | le compte `postgres` permet de réécrire l'audit, de lire les autres bases |
| Le service désarme le déclencheur de l'audit | le journal qui ne se réécrit pas se réécrit |
| Les clés du coffre dans la même instance que les données | une sauvegarde volée contient de quoi tout ouvrir |
| Une copie du BFF tombe | les assurés qu'elle servait sont déconnectés |

Résultats clés des démonstrations (minikube 1.39, Kubernetes 1.37,
PostgreSQL 18, Valkey 9.0, sur une seule machine) :

| Mesure | Résultat |
|---|---|
| Pods des dépendances arrêtés puis recréés | 6 ; contrat, couverture, événement, clé et compte Keycloak retrouvés |
| Compte de l'API Contrats : réécrire l'audit, désarmer son déclencheur, créer une table, ouvrir la base de Sinistres | refusé, refusé, refusé, refusé |
| Compte du menu : ajouter une entrée, lire l'historique | refusé, refusé |
| Les clés, dans la base de Contrats | absentes : instance à part |
| Une sauvegarde du coffre de onze jours | effacée (rétention 7 jours) |
| Une copie du BFF supprimée en pleine session | Mme Martin reste connectée |
| Ce que Valkey voit de la session | ni l'identifiant du cookie, ni un jeton lisible |

## Plan du chapitre

1. [Des données qui durent](durables/) : StatefulSet et volumes
   persistants, Keycloak sur PostgreSQL, tout redémarre et rien ne se perd.
2. [Un compte par contexte](comptes/) : le propriétaire et le service,
   les migrations dans un conteneur d'initialisation, le coffre et ses
   sauvegardes.
3. [Les sessions partagées](sessions/) : Valkey, deux copies du BFF, des
   sessions scellées.
