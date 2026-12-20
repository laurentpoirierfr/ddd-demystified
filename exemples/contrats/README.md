# contrats

Le service du contexte **Contrats** de la compagnie d'assurance fictive du
livre *DDD Demystified* (partie V) : souscrire un contrat d'habitation, le
consulter, le faire évoluer par des commandes du métier (ajouter ou retirer
une garantie, changer un plafond, déclarer un déménagement, résilier), et
publier chaque changement en événement. Un worker écrit à l'assuré à chaque
événement.

Architecture hexagonale : le domaine (`internal/domain`) ne dépend de rien ;
les cas d'usage (`internal/app`) ne dépendent que du domaine et de leurs
ports ; les adaptateurs (`internal/adapters` : HTTP avec Huma, PostgreSQL avec
sqlc, messagerie avec Watermill) implémentent ces ports ; `cmd/` assemble le
tout. Le service part du squelette go-api-skeleton, dont il garde
l'infrastructure (outbox, relais, boîte de réception, configuration,
traces).

## Tests

| Niveau | Ce qui est testé | Commande |
|--------|------------------|----------|
| unitaires | domaine, cas d'usage (adaptateurs en mémoire), configuration, middlewares | `make check` (avec `-short`) |
| intégration | adaptateurs face à un vrai PostgreSQL et Redpanda (Testcontainers) : suite de contrat des dépôts, outbox, consommateur, propagation des traces | `make test` |
| bout en bout | les binaires compilés, lancés comme des processus et configurés par l'environnement : la vie d'un contrat par l'API HTTP, jusqu'au courrier du worker | `make e2e` |

Les tests d'intégration et de bout en bout ont besoin de Docker, ou de Podman
(son socket utilisateur : `systemctl --user enable --now podman.socket`).

## Développement

```bash
make help    # les tâches disponibles
make check   # formatage, analyse statique et tests
make lint    # golangci-lint (dans un conteneur)
make vuln    # vulnérabilités des dépendances
```

## Configuration

Chaque binaire lit, par ordre de priorité croissante :

1. les valeurs par défaut, documentées dans
   [`configs/reference.yaml`](configs/reference.yaml) (générée à partir du code) ;
2. son fichier YAML : `configs/api.yaml` ou `configs/worker.yaml`, ou celui de
   `-config` (ou `CONFIG_FILE`) ;
3. les variables d'environnement : la clé en majuscules, les points remplacés
   par `_` (`messaging.redpanda.brokers` → `MESSAGING_REDPANDA_BROKERS`).

```bash
go run ./cmd/api -print-config   # configuration effective, source de chaque valeur, secrets masqués
make config-reference            # régénère configs/reference.yaml après un changement de Config
```

Les fichiers de `configs/` ne contiennent que ce qui diffère des valeurs par
défaut en développement. Une configuration invalide arrête le binaire au
démarrage, avec la liste complète des erreurs.

## Le journal des événements : Redpanda

Contrats publie ses événements d'intégration dans un **journal** : le topic
Redpanda `contrats`, gardé sans limite de durée, et lu par chaque contexte
à son rythme. C'est du *streaming*, et non de la messagerie : l'événement
n'est pas adressé à un destinataire, il reste dans le journal après
lecture, et un nouveau lecteur (ou une vue à reconstruire) le relit depuis
le début.

| | |
|-|-|
| Topic | `contrats`, tous les types d'événements (`contrat.souscrit.v1`…) |
| Clé de partition | le numéro du contrat : les événements d'un contrat restent dans l'ordre |
| Rétention | sans limite, sans compaction (elle ne garderait que le dernier événement de chaque contrat) |
| Doublons | possibles (relais arrêté entre la publication et l'effacement de l'outbox) : chaque consommateur les écarte par sa boîte de réception |
| Relivraison après échec | le consommateur attend le délai, en bloquant sa partition : l'ordre prime |
| Messages morts | `dlq.<consommateur>` |

```bash
make up                          # PostgreSQL, Redpanda (console : http://localhost:8082), collecteur OpenTelemetry, Jaeger
make run-api
```

La messagerie (NATS JetStream) sert ailleurs dans le livre : aux commandes
et aux réponses de la saga d'indemnisation, portées par le contexte
Sinistres.

## Observabilité : traces OpenTelemetry

Les deux binaires envoient leurs traces en OTLP au **collecteur
OpenTelemetry** (`deploy/otel-collector.yaml`), qui les relaie vers Jaeger :
changer de backend ne touche que la configuration du collecteur.

```text
api, worker ──OTLP :4318──▶ collecteur ──▶ Jaeger (http://localhost:16686)
```

Une même trace suit une commande du métier de bout en bout : la requête HTTP (nommée par
sa route), chaque requête SQL, la publication de l'événement, puis son
traitement par le worker. Le contexte traverse l'outbox et le broker dans
l'en-tête `traceparent` du message. Chaque ligne
de journal écrite dans une trace porte `trace_id` et `span_id`.

| Clé | Rôle |
|-----|------|
| `telemetry.enabled` | envoyer les traces (activé dans `configs/*.yaml`, désactivé par défaut) |
| `telemetry.endpoint` | URL OTLP HTTP du collecteur |
| `telemetry.sample_ratio` | part des nouvelles traces gardées |

## Fichiers .env d'exemple

`configs/api.env.example` et `configs/worker.env.example` contiennent toutes
les variables d'un binaire, documentées, avec les valeurs du développement
local. Ils sont générés à partir du code (`make config-reference`), et suffisent
seuls à démarrer :

```bash
set -a; . ./configs/api.env.example; set +a; go run ./cmd/api
docker run --env-file configs/worker.env.example contrats-worker:dev
```

## Images Docker

Un seul `Dockerfile` construit les deux binaires (`--build-arg APP=api|worker`),
en deux étapes : compilation dans `golang`, puis exécution dans
`distroless/static:nonroot` (une dizaine de Mo, sans shell, non root).

```bash
make images                        # contrats-api et -worker, version issue de git
make images VERSION=1.2.0          # une version précise
make up-apps                       # les dépendances et les deux applications
```

L'image embarque `configs/<app>.yaml` ; chaque clé reste surchargeable par
l'environnement (`POSTGRES_URL`, `MESSAGING_REDPANDA_BROKERS`…), et le journal y est en JSON.

## API HTTP

L'API est décrite par son contrat OpenAPI 3.1, généré à partir du code (Huma)
et versionné dans [`api/openapi.yaml`](api/openapi.yaml) : un test échoue s'il
n'est pas à jour (`make openapi` le régénère). En fonctionnement, l'API sert
aussi `/openapi.json` et une documentation interactive sur `/docs`.

| Méthode | Route | Effet |
|---------|-------|-------|
| `POST` | `/v1/contrats` | souscrit un contrat (201, en-têtes `Location` et `ETag`) |
| `GET` | `/v1/contrats/{numero}` | lit un contrat (`ETag` = sa version) |
| `GET` | `/v1/contrats?courriel=&apres=&limite=` | liste par numéro, pagination par curseur |
| `POST` | `/v1/contrats/{numero}/garanties` | ajoute une garantie |
| `DELETE` | `/v1/contrats/{numero}/garanties/{nature}` | retire une garantie |
| `PUT` | `/v1/contrats/{numero}/garanties/{nature}/plafond` | change un plafond |
| `POST` | `/v1/contrats/{numero}/changement-de-bien` | déclare un déménagement |
| `POST` | `/v1/contrats/{numero}/resiliation` | résilie le contrat |
| `GET` | `/health/live`, `/health/ready` | sondes |

Les erreurs suivent la RFC 9457 (`application/problem+json`) : 422 pour une
demande mal formée, avec la position de chaque champ invalide
(`body.assure.courriel`) ; 409 quand une règle du contrat la refuse ; 412
quand l'en-tête `If-Match` porte une version dépassée ; 404 pour un contrat
inconnu. Chaque requête porte un
identifiant (`X-Request-ID`, repris ou créé), présent dans le journal.

## Licence

[MIT](LICENSE) : réutilisation libre, y compris commerciale, en gardant la
mention de copyright.
