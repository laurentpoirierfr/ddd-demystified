---
title: "A.2 Modéliser et construire"
weight: 2
---

# A.2 Modéliser et construire

Les termes des parties IV à VI : modéliser l'intérieur d'un contexte,
construire le service qui le porte, l'intégrer aux autres, et le tester.

## Les motifs tactiques

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Objet-valeur** | *value object* | une valeur du métier, valide dès sa construction, immuable, égale à une autre quand ses attributs le sont : un montant, une franchise | [IV.1](../../../modeliser/objets-valeurs/) |
| **Obsession des primitifs** | *primitive obsession* | représenter un montant par un `int64` ou un numéro par une `string`, et laisser la règle à chaque appelant | [IV.1.1](../../../modeliser/objets-valeurs/primitifs/) |
| **Entité** | *entity* | un objet qui a une identité, et qui reste lui-même quand ses attributs changent | [IV.2.1](../../../modeliser/agregats/entites/) |
| **Agrégat** | *aggregate* | un groupe d'objets modifié d'un bloc, en une transaction, et qui garantit ses invariants | [IV.2](../../../modeliser/agregats/) |
| **Racine de l'agrégat** | *aggregate root* | la seule entité de l'agrégat qu'on désigne et qu'on modifie de l'extérieur | [IV.2.2](../../../modeliser/agregats/racine/) |
| **Invariant** | *invariant* | une règle toujours vraie après chaque commande : « une garantie ne dépasse pas la valeur du bien » | [II.3.2](../../../explorer/conception/invariants/), [IV.3](../../../modeliser/concurrence/) |
| **Frontière de cohérence** | *consistency boundary* | ce qui doit être cohérent dans la même transaction ; au-delà, la cohérence est différée | [II.3.3](../../../explorer/conception/frontieres/) |
| **Verrou optimiste** | *optimistic locking* | chaque écriture vérifie la version qu'elle a lue ; la seconde de deux modifications simultanées échoue au lieu d'écraser la première | [IV.3.2](../../../modeliser/concurrence/verrou/) |
| **Événement du domaine** | *domain event* | un fait passé du métier, nommé au passé, émis par l'agrégat qui l'a produit | [IV.4](../../../modeliser/evenements/) |
| **Politique** | *policy* | une règle qui réagit à un événement : « dès que l'expertise est rendue, calculer l'indemnité » | [IV.5.3](../../../modeliser/regles/politiques/) |
| **Spécification** | *specification* | une règle métier nommée, qui dit si un objet la satisfait ; la même sert à valider et à sélectionner | [IV.5.2](../../../modeliser/regles/specifications/) |
| **Date d'effet**, **date de saisie** | *valid time*, *transaction time* | le jour où un fait s'applique, et le jour où l'on l'a appris | [IV.6.1](../../../modeliser/temps/dates/) |
| **Bitemporalité** | *bitemporal modelling* | garder les deux dates, pour répondre à « qu'est-ce qui s'appliquait tel jour, selon ce qu'on savait à tel instant ? » | [IV.6.3](../../../modeliser/temps/bitemporel/), [V.8](../../../backend/avenants/) |
| **Modèle anémique** | *anemic domain model* | des objets réduits à leurs données, les règles éparpillées dans des services ; ce que le DDD évite | [I.1](../../../comprendre/pourquoi-ddd/) |

## Le service

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Architecture hexagonale** | *hexagonal architecture*, *ports and adapters* | le domaine au centre, sans dépendance technique ; tout le reste se branche autour | [V.1](../../../backend/hexagonale/) |
| **Port** | *port* | une interface que le cœur déclare, pour ce dont il a besoin (un dépôt) ou ce qu'il offre (un cas d'usage) | [V.1.2](../../../backend/hexagonale/ports/) |
| **Adaptateur** | *adapter* | ce qui met en œuvre un port avec une technique : PostgreSQL, HTTP, Redpanda, ou la mémoire pour les tests | [V.1.2](../../../backend/hexagonale/ports/) |
| **Cas d'usage** | *use case*, *application service* | une commande du métier, de bout en bout : charger l'agrégat, le faire décider, enregistrer, publier | [V.1.3](../../../backend/hexagonale/cas-d-usage/) |
| **Dépôt** | *repository* | le port qui charge et enregistre un agrégat entier, comme une collection | [V.2.1](../../../backend/persistance/depot/) |
| **Unité de travail** | *unit of work* | ce qui exécute un cas d'usage dans une seule transaction : tout est enregistré, ou rien | [V.1.2](../../../backend/hexagonale/ports/), [V.2.3](../../../backend/persistance/transaction/) |
| **Commande plutôt que CRUD** | *task-based API* | une API qui expose les gestes du métier (ajouter une garantie, résilier), et non la modification libre de champs | [V.3.1](../../../backend/api/commandes/) |
| **Détails d'un problème** | *problem details* (RFC 9457) | le format standard des erreurs HTTP ; ici, il porte les refus du métier avec leur motif | [V.3.3](../../../backend/api/erreurs/) |
| **Backend pour le frontend** | *Backend for Frontend* (BFF) | une passerelle par interface, qui compose les API pour un écran sans décider à la place des contextes | [VI.1](../../../interface/bff/) |
| **Traitement par lots** | *batch processing* | un traitement déclenché par le calendrier et non par un événement, une transaction par lot, relançable sans dommage | [V.12.1](../../../backend/encaissement/appels/) |

## L'intégration entre contextes

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Outbox** | *transactional outbox* | l'événement écrit dans la même transaction que les données, puis relayé vers le bus : ni perdu, ni inventé | [IV.4.3](../../../modeliser/evenements/publication/), [V.4.1](../../../backend/integration/publier/) |
| **CloudEvents** | *CloudEvents* | une norme d'enveloppe pour les événements : identifiant, type versionné, source, sujet, date | [V.4.1](../../../backend/integration/publier/) |
| **Livraison au moins une fois** | *at-least-once delivery* | un message peut arriver deux fois ; le consommateur doit le traiter une seule fois | [V.4.3](../../../backend/integration/idempotence/) |
| **Consommateur idempotent**, **inbox** | *idempotent consumer*, *inbox* | le consommateur note les messages déjà traités, dans la transaction de leur effet | [V.4.3](../../../backend/integration/idempotence/) |
| **File des messages en échec** | *dead letter queue* (DLQ) | là où vont les messages qu'on ne sait pas traiter, pour qu'ils ne bloquent pas les suivants | [V.4.3](../../../backend/integration/idempotence/) |
| **Clé d'idempotence** | *idempotency key* | le nom stable d'une intention, envoyé avec la requête : rejouée, elle ne produit qu'un effet | [VI.2.3](../../../interface/frontend/une-fois/), [V.12.2](../../../backend/encaissement/prestataire/) |
| **Lecteur tolérant** | *tolerant reader* | un consommateur qui ne lit que les champs dont il a besoin, et ignore le reste | [V.4.2](../../../backend/integration/consommer/) |
| **Saga** | *saga* | un processus long, réparti entre contextes, mené pas à pas par des événements et des commandes | [V.5.1](../../../backend/indemnisation/saga/) |
| **Compensation** | *compensating action* | l'action qui défait l'effet d'une étape déjà validée, quand une étape suivante échoue | [V.5.2](../../../backend/indemnisation/compensations/) |
| **CQRS** | *Command Query Responsibility Segregation* | lire autrement qu'on écrit : un modèle pour décider, un ou plusieurs autres pour répondre aux questions | [V.6](../../../backend/cqrs/) |
| **Projection** | *projection*, *read model* | une vue construite à partir des événements, et qu'on peut reconstruire en les relisant | [V.6.2](../../../backend/cqrs/projection/) |
| **Event sourcing** | *event sourcing* | ranger un agrégat par la suite de ses faits, et retrouver son état en les rejouant | [V.11](../../../backend/event-sourcing/) |
| **Instantané** | *snapshot* | l'état d'un agrégat à un rang donné, pour ne rejouer que les faits suivants | [V.11.3](../../../backend/event-sourcing/prix/) |
| **Montée de forme** | *upcasting* | lire un fait écrit sous une ancienne forme en le convertissant à la forme actuelle | [V.11.3](../../../backend/event-sourcing/prix/) |
| **Versionner un événement** | *event versioning* | publier une v2 à côté de la v1, le temps que les consommateurs suivent | [VIII.7.2](../../../deployer/evolution/versions/) |
| **Étendre puis contracter** | *expand and contract* | changer un schéma sans interruption : ajouter, migrer, basculer, puis retirer l'ancien | [VIII.7.3](../../../deployer/evolution/migration/) |

## Les tests

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Given-when-then** | *given-when-then* | un scénario de test dans les mots du métier : étant donné un état, quand une commande arrive, alors tel fait ou tel refus | [V.7.1](../../../backend/tests/scenarios/) |
| **Suite de contrat d'un port** | *contract test suite* | les mêmes tests passés à chaque adaptateur d'un port, la mémoire et PostgreSQL | [V.7.2](../../../backend/tests/service/) |
| **Test de contrat piloté par le consommateur** | *consumer-driven contract test* | le consommateur écrit ce qu'il lit, le producteur le vérifie à chaque construction | [V.10](../../../backend/tests-contrat/) |
| **Pyramide des tests** | *test pyramid* | beaucoup de tests rapides près du domaine, peu de tests de bout en bout, chacun au niveau où il trouve ses bogues | [VI.4.3](../../../interface/tests/pyramide/) |
