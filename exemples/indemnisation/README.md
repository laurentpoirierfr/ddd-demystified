# indemnisation

Un simulateur du contexte **Indemnisation** de la compagnie d'assurance
fictive du livre *DDD Demystified* (chapitre V.5). Il reçoit par NATS
JetStream les commandes de la saga d'indemnisation conduite par Sinistres,
et répond :

| Commande (stream `INDEMNISATION`) | Effet | Réponse (stream `SINISTRES`) |
|---|---|---|
| `indemnisation.regler` | vire l'indemnité ; un compte de `INDEMNISATION_COMPTES_CLOS` est rejeté | `reglement-effectue` ou `reglement-rejete` |
| `indemnisation.annuler` | annule un règlement pas encore reçu ; un règlement parti ne s'annule plus | `reglement-annule` ou `reglement-effectue` |
| `indemnisation.recouvrer` | engage le recours contre l'assuré | aucune |

Une demande (`S-000001/R1`) n'est traitée qu'une fois : renvoyée, elle reçoit
la réponse déjà donnée. Ce n'est pas un service construit comme Contrats ou
Sinistres : un seul fichier, le client NATS sans Watermill, le schéma créé au
démarrage.

| Variable | Défaut |
|---|---|
| `INDEMNISATION_POSTGRES_URL` | `postgres://postgres:postgres@localhost:5432/indemnisation` |
| `INDEMNISATION_NATS_URL` | `nats://127.0.0.1:4222` |
| `INDEMNISATION_COMPTES_CLOS` | aucun (IBAN séparés par des virgules) |
| `INDEMNISATION_HTTP` | `127.0.0.1:8090` (`/health/ready`, `/v1/reglements`) |

## Licence

[MIT](LICENSE).
