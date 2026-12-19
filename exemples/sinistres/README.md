# sinistres

Le service du contexte **Sinistres** de la compagnie d'assurance fictive du
livre *DDD Demystified* (partie V). Il tient sa propre vue des contrats, les
**couvertures** : ce qui est couvert, jusqu'à combien, de quand à quand. Les
événements publiés par le contexte Contrats (`contrat.*.v1`, stream NATS
`CONTRATS`) la mettent à jour. Sinistres ne demande jamais rien à Contrats :
il répond seul, même quand Contrats est arrêté.

Architecture hexagonale, comme Contrats : le domaine (`internal/domain` :
`couverture`, `valeur`) ne dépend de rien ; les cas d'usage (`internal/app`)
ne dépendent que du domaine et de leurs ports ; les adaptateurs implémentent
ces ports (`internal/adapters` : HTTP avec Huma, PostgreSQL avec sqlc,
messagerie avec Watermill) ; `cmd/` assemble le tout. Le service part du
squelette go-api-skeleton.

- **La traduction à l'entrée** (`internal/adapters/messaging/events.go`) :
  Sinistres recopie la forme des données publiées par Contrats, sans importer
  son code, et les traduit en faits de son domaine (`ContratOuvert`,
  `PlafondChange`…). Un événement d'un type inconnu est ignoré ; une version
  inconnue d'un type connu part en file des messages morts.
- **L'idempotence** : chaque message est inscrit dans la boîte de réception
  (`processed_messages`), dans la transaction qui modifie la couverture. Livré
  deux fois, il n'est appliqué qu'une fois.
- **L'ordre** : le consommateur JetStream traite un message à la fois
  (`MaxAckPending: 1`), pour qu'une relivraison ne double pas les messages
  suivants.

## Pourquoi NATS seulement

Le squelette offre aussi Redpanda. Sinistres ne l'a pas gardé : avec Kafka,
Contrats publie un topic par type d'événement, et l'ordre n'est garanti qu'à
l'intérieur d'un topic. Un « plafond modifié » pourrait alors arriver avant
la « garantie ajoutée » dont il dépend. Le stream `CONTRATS` de NATS, lui,
garde l'ordre de tous les événements.

## Tests

| Niveau | Ce qui est testé | Commande |
|--------|------------------|----------|
| unitaires | domaine, cas d'usage (adaptateurs en mémoire), traduction des événements, API, configuration | `make check` (avec `-short`) |
| intégration | adaptateurs face à un vrai PostgreSQL et NATS (Testcontainers) : suite de contrat des dépôts, consommateur (doublons, inconnus, DLQ), propagation des traces | `make test` |
| bout en bout | les binaires compilés, lancés comme des processus : des événements de Contrats publiés dans NATS, jusqu'à la réponse de l'API | `make e2e` |

Les tests d'intégration et de bout en bout ont besoin de Docker, ou de Podman
(son socket utilisateur : `systemctl --user enable --now podman.socket`).

## Développement

```bash
make help    # les tâches disponibles
make check   # formatage, analyse statique et tests
make up      # PostgreSQL, NATS, collecteur OpenTelemetry et Jaeger
make run-worker
make run-api
```

## Configuration

Chaque binaire lit, par ordre de priorité croissante : les valeurs par
défaut (documentées dans [`configs/reference.yaml`](configs/reference.yaml),
générée à partir du code), son fichier YAML (`configs/api.yaml` ou
`configs/worker.yaml`, ou celui de `-config`), puis les variables
d'environnement (`messaging.nats.url` → `MESSAGING_NATS_URL`).
`-print-config` affiche la configuration effective ; `make
config-reference` régénère la référence et les fichiers `.env` d'exemple.

## API HTTP

Le contrat OpenAPI 3.1 est généré à partir du code (Huma) et versionné dans
[`api/openapi.yaml`](api/openapi.yaml) : un test échoue s'il n'est pas à jour
(`make openapi` le régénère). L'API ne fait que lire : c'est le worker qui
écrit.

| Méthode | Route | Effet |
|---------|-------|-------|
| `GET` | `/v1/couvertures/{contrat}` | la couverture d'un contrat, et les changements reçus |
| `GET` | `/v1/couvertures/{contrat}/verification?nature=&date=` | ce dommage, ce jour-là, est-il couvert ? |
| `GET` | `/health/live`, `/health/ready` | sondes |

Un contrat que Sinistres ne connaît pas encore donne 404 ; une demande mal
formée, 422 (RFC 9457).

## Licence

[MIT](LICENSE) : réutilisation libre, y compris commerciale, en gardant la
mention de copyright.
