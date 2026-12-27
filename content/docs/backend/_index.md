---
title: "V. Construire le backend"
bookCollapseSection: true
weight: 5
---

# Partie V — Construire le backend

Le modèle dans une application : architecture hexagonale, persistance, API,
intégration par événements, saga, CQRS et tests.

Le contexte Contrats y devient un service, `exemples/contrats`, construit à
partir du squelette `go-api-skeleton` ; le contexte Sinistres en devient un
second, `exemples/sinistres`, au chapitre V.4.

- **V.1** [L'architecture hexagonale](hexagonale/) : le domaine au centre,
  ports et adaptateurs, la règle de dépendance vérifiée par un test.
- **V.2** [La persistance](persistance/) : l'agrégat sur deux tables, sqlc
  et les migrations, un agrégat par transaction.
- **V.3** [L'API](api/) : des commandes plutôt que du CRUD, le contrat
  OpenAPI, les erreurs du métier en HTTP.
- **V.4** [L'intégration entre contextes](integration/) : publier par
  l'outbox, la vue locale de Sinistres, les doublons et l'ordre.
- **V.5** [Le processus d'indemnisation](indemnisation/) : la saga
  orchestrée par le sinistre, les commandes par NATS, les compensations
  et les délais.
- **V.6** [CQRS et projections](cqrs/) : le tableau de bord tenu par une
  projection du journal des sinistres, le retard assumé, les vues
  reconstruites.
- **V.7** [Tester le domaine et le service](tests/) : les règles en
  *given-when-then*, la même suite sur la mémoire et sur PostgreSQL, un
  seul test de bout en bout.
- **V.8** [Les avenants dans le service](avenants/) : l'historique
  bitemporel dans l'agrégat et en base, l'avenant rétroactif, la
  suspension, et ce que Sinistres fait des faits nouveaux.
- **V.9** [Le tarif dans le service](tarif/) : les règles du chapitre IV.5
  portées dans Contrats, des grilles versionnées et immuables, le devis
  qui s'explique après coup, ouvert sans compte.
- **V.10** [Les tests de contrat entre contextes](tests-contrat/) : les
  attentes de Sinistres déduites de son décodeur, vérifiées par Contrats
  contre ses vrais messages ; la construction casse avant la production.
- **V.11** [L'*event sourcing*](event-sourcing/) : le dossier de sinistre
  rangé par ses faits, rejoué à l'identique ; instantanés, projection
  refaite, formes des faits, effacement, et quand le choisir.
- **V.12** [Les échéances et les paiements](encaissement/) : les
  cotisations appelées par lots, le prestataire de paiement derrière sa
  couche anticorruption, la clé d'idempotence, le rapprochement des
  relevés, l'impayé jusqu'à la suspension de la garantie.
- **V.13** [Les documents](documents/) : l'attestation tirée du contrat à
  une date, un PDF aux octets reproductibles, le sceau de la compagnie et
  ses limites, l'archive à valeur probante reliée au journal d'audit.
- **V.14** [Les données pour l'analyse](analyse/) : un entrepôt nourri par
  les événements, des pseudonymes dérivés des clés du coffre, les
  quasi-identifiants et les petites cases, l'oubli jusque dans l'entrepôt.

