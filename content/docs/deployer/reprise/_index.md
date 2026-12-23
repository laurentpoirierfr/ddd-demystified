---
title: "VIII.8 La reprise après sinistre"
bookCollapseSection: true
weight: 8
---

# Chapitre VIII.8 — La reprise après sinistre

Un assureur vit des sinistres des autres ; ce chapitre traite des siens.
Une correction faite à la main qui efface trop de lignes, un disque qui
lâche, une base de clés qu'il faut remonter : le système doit repartir, et
l'on doit savoir d'avance **ce qu'on perd** et **combien de temps** cela
prend.

Une sauvegarde qu'on n'a jamais restaurée n'est qu'une hypothèse. Ce
chapitre en fait trois restaurations réelles, dans le cluster, et mesure
le résultat.

## Le fil rouge : trois incidents

| Incident | Ce qui le rend difficile |
|---|---|
| Un `DELETE` sans le bon `WHERE` efface la garantie dommages électriques de tous les contrats | le système continue de servir : revenir à hier effacerait aussi le travail du jour |
| Le disque de PostgreSQL est perdu | des souscriptions confirmées au client n'étaient écrites que sur ce disque |
| Le coffre des clés est perdu, et remonté depuis sa sauvegarde de la nuit | une clé oubliée revient, une clé récente manque |

Deux nombres décrivent ce qu'on attend d'une reprise :

- la **perte de données admise** (RPO, *recovery point objective*) :
  jusqu'où, dans le passé, on accepte de revenir ;
- la **durée d'interruption admise** (RTO, *recovery time objective*) :
  combien de temps le service peut manquer.

L'un et l'autre se décident avec le métier, pas dans le cluster : une
souscription perdue se refait avec le client, un règlement perdu se
paie deux fois. Le cluster, lui, dit ce qu'on obtient.

## Résultats clés

Les démonstrations tournent dans le cluster du livre (minikube 1.39,
Kubernetes 1.37, PostgreSQL 18), avec une base de quelques milliers de
contrats : les durées sont celles d'une petite base, sur une seule
machine. Les comptes varient d'un passage à l'autre ; la fenêtre perdue
reste sous les 60 secondes de l'archivage.

| Mesure | Résultat |
|---|---|
| Restaurer à côté, à l'instant d'avant l'erreur | 3 s ; 14 garanties rendues, le contrat souscrit après l'erreur gardé |
| Perdre le disque pendant des souscriptions (30 par seconde) | 1 081 confirmées au client, perdues : les 34 dernières secondes |
| Les souscriptions perdues, dans le journal `contrats` | toutes : Redpanda n'était pas sur ce disque |
| Le coffre remonté depuis sa sauvegarde de la nuit | la clé oubliée depuis revient ; celle créée depuis manque |
| Rejouer les oublis | la clé oubliée l'est de nouveau ; rien ne rend celle qui manque |

![La restauration à un instant donné : la sauvegarde de base de la nuit, puis les journaux archivés, rejoués jusqu'à l'instant voulu ; ce qui n'était pas archivé est perdu](restauration.svg)

## Plan du chapitre

1. [Restaurer à un instant](erreur/) : l'archivage continu des journaux,
   une sauvegarde de base par nuit, et une instance restaurée à côté de
   celle qui tourne pour reprendre les lignes effacées, et seulement elles.
2. [Mesurer la perte](perte/) : le disque perdu pendant des souscriptions ;
   ce que l'archivage laisse perdre, ce que le journal d'événements garde,
   et ce qu'il faut faire des consommateurs.
3. [Restaurer le coffre](coffre/) : une sauvegarde rend les clés oubliées
   et perd les récentes ; rejouer les oublis, et donner au coffre au moins
   la protection des bases.
