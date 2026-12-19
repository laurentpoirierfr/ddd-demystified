---
title: "V. Construire le backend"
bookCollapseSection: true
weight: 5
---

# Partie V — Construire le backend

Le modèle dans une application : architecture hexagonale, persistance, API,
intégration par événements, saga, CQRS et tests.

Le contexte Contrats y devient un service, `exemples/contrats`, construit à
partir du squelette `go-api-skeleton`.

- **V.1** [L'architecture hexagonale](hexagonale/) : le domaine au centre,
  ports et adaptateurs, la règle de dépendance vérifiée par un test.
- **V.2** [La persistance](persistance/) : l'agrégat sur deux tables, sqlc
  et les migrations, un agrégat par transaction.
- **V.3** [L'API](api/) : des commandes plutôt que du CRUD, le contrat
  OpenAPI, les erreurs du métier en HTTP.

*Les chapitres suivants sont en cours de rédaction : voir la table des
matières prévue dans la [préface](../../).*
