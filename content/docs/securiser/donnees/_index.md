---
title: "VII.5 Les données personnelles"
bookCollapseSection: true
weight: 5
---

# Chapitre VII.5 — Les données personnelles

Un système découpé en contextes, qui publient des événements dans un
journal gardé sans limite, multiplie les copies. Le nom d'une assurée part
dans un événement, son courriel dans la projection d'un autre contexte,
son IBAN dans un dossier et dans une demande de virement. Le jour où elle
demande l'effacement de ses données, il faut savoir où elles sont, et
pouvoir les effacer d'un journal qui, par construction, ne se réécrit pas.

C'est l'exigence E5 du chapitre VII.1 : *ne publier et ne garder que les
données personnelles nécessaires*. Ce chapitre en fait l'inventaire, puis
scelle chaque donnée personnelle avec une clé par contrat, gardée dans un
coffre. Oublier la clé efface toutes les copies à la fois.

## Le fil rouge : l'effacement de Mme Martin

Le contrat H-1042 a pris fin, et Mme Martin demande que l'assureur efface
ses données. Son nom, son courriel, son adresse et ses IBAN sont passés
par Contrats, Redpanda, Sinistres, NATS et Indemnisation.

| Situation | Ce qui peut mal tourner |
|---|---|
| L'assureur cherche les données de Mme Martin | une copie oubliée, dans un contexte ou un journal |
| Une sauvegarde de la base de Sinistres est volée | elle livre l'IBAN de chaque assuré |
| Il faut effacer l'adresse du journal d'événements | supprimer un message casse le rejeu de l'histoire |
| Mme Martin est effacée | le dossier ne se lit plus, ou le journal d'audit perd sa preuve |

Résultats clés des démonstrations (les gestes du chapitre VII.4, sur le
système du chapitre VII.3 : PostgreSQL 18, Redpanda, NATS, Keycloak et
oauth2-proxy, dans des conteneurs, sur une seule machine) :

| Mesure | Résultat |
|---|---|
| Lieux où se trouvent les données de Mme Martin, sans coffre | 6 : base de Contrats, couverture et dossier de Sinistres, Indemnisation, topic `contrats`, journaux des sidecars |
| Les mêmes, avec le coffre | 3 lisibles : la base de Contrats, Indemnisation, les journaux des sidecars |
| Sauvegarde de la base de Sinistres, sans le coffre | 0 IBAN complet, 0 courriel |
| Messages de H-1042 dans le topic `contrats` après l'oubli | 3 avant, 3 après : aucun réécrit, leurs données personnelles illisibles |
| Contrat, couverture et dossier après l'oubli | lisibles, sans la personne ; Mme Martin ne voit plus son dossier |
| Journal d'audit après l'oubli | chaîne intacte, identifiant de connexion gardé |

## Plan du chapitre

1. [Où vont les données de Mme Martin ?](ou/) : l'inventaire, lieu par
   lieu ; ce qui se réécrit, et ce qui ne se réécrit pas.
2. [Sceller les données personnelles](chiffrer/) : minimiser d'abord ;
   puis une clé par contrat dans un coffre, et des adaptateurs qui scellent
   en sortant et ouvrent en entrant.
3. [Effacer ce qu'on ne peut pas réécrire](effacer/) : oublier la clé ; ce
   que l'effacement laisse, et les lieux qui ont leur propre règle.
