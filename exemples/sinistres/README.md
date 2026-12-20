# sinistres

Le service du contexte **Sinistres** de la compagnie d'assurance fictive du
livre *DDD Demystified* (partie V). Il tient sa propre vue des contrats, les
**couvertures** : ce qui est couvert, jusqu'à combien, de quand à quand. Les
événements publiés par le contexte Contrats (`contrat.*.v1`, dans le journal
Redpanda `contrats`) la mettent à jour. Sinistres ne demande jamais rien à Contrats :
il répond seul, même quand Contrats est arrêté.

Il conduit aussi la **saga d'indemnisation** (chapitre V.5) : un sinistre
déclaré, couvert ou refusé selon la couverture, expertisé, puis réglé par le
contexte Indemnisation (`exemples/indemnisation`, un simulateur), à qui il
envoie des commandes par NATS JetStream.

Architecture hexagonale, comme Contrats : le domaine (`internal/domain` :
`couverture`, `sinistre`, `valeur`) ne dépend de rien ; les cas d'usage (`internal/app`)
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
- **L'ordre** : le journal `contrats` a pour clé le numéro du contrat ; les
  événements d'un contrat sont dans une partition, et un message en échec
  bloque sa partition pendant le délai de relivraison. Un « plafond
  modifié » ne double jamais la « garantie ajoutée » dont il dépend.
- **La relecture** : le journal est gardé sans limite ; vider la table des
  couvertures et relire le journal depuis le début reconstruit la même vue.

## Streaming ici, messaging pour la saga

Les couvertures sont une **projection** d'un journal : Sinistres le lit à
son rythme, dans l'ordre de chaque contrat, et peut le relire. C'est du
streaming, porté par Redpanda. Les commandes et réponses de la saga
d'indemnisation (chapitre V.5) sont de la messagerie : des messages
adressés, traités une fois, relivrés après un délai ; elles passent par
NATS JetStream (`internal/adapters/commandes`).

## La saga d'indemnisation

- **Le sinistre orchestre** (`internal/domain/sinistre`) : son état est
  l'étape de la saga (`en_expertise`, `reglement_demande`, `regle`…). Chaque
  commande, réponse ou échéance produit des effets : les commandes pour
  Indemnisation (`regler`, `annuler`, `recouvrer`) et les échéances à
  surveiller.
- **L'outbox** : les commandes sont écrites dans la transaction du sinistre,
  puis relayées vers le stream `INDEMNISATION` par le worker. Les réponses
  arrivent dans le stream `SINISTRES` ; un message en échec est relivré seul,
  après un délai, sans bloquer les autres.
- **Les compensations** : une résiliation du contrat antérieure au sinistre
  (reçue de Contrats) refuse le dossier, annule le règlement s'il n'est pas
  parti, ou engage un recours s'il l'est.
- **Les échéances** (table `echeances`) : relance de l'expert à J+10,
  gestionnaire senior à J+20, demande de règlement renvoyée après 3 jours
  sans réponse. Le worker les fait échoir (`saga.echeancier_interval`) ;
  plusieurs workers se les partagent (`FOR UPDATE SKIP LOCKED`).

## Le tableau de bord : lire autrement qu'on écrit

Le chapitre V.6 sépare la lecture de l'écriture (CQRS) :

- **Le journal des sinistres** : chaque changement d'un dossier produit un
  événement (`sinistre.declare.v1`, `sinistre.regle.v1`…) qui porte l'état
  du dossier et son rang (`sequence`). Il part dans l'outbox du journal
  (`watermill_journal`), dans la transaction du dossier, et le worker le
  relaie vers le topic Redpanda `sinistres` (clé = numéro du dossier,
  rétention sans limite).
- **Les projections** (`internal/adapters/postgres/tableau.go`) : le groupe
  `tableau` tient le modèle de lecture (`tableau_dossiers`, des compteurs par
  nature et état, la date du dernier événement appliqué) ; le groupe
  `delais-expertise` tient le délai entre déclaration et rapport. Un
  événement de rang déjà appliqué est écarté : relire le journal ne compte
  rien deux fois.
- **La lecture** : `GET /v1/tableau` lit le modèle tel quel, sans agrégat ni
  cas d'usage, et dit de quand il date (`a_jour_au`).

## Tests

| Niveau | Ce qui est testé | Commande |
|--------|------------------|----------|
| unitaires | domaine, cas d'usage (adaptateurs en mémoire), traduction des événements, API, configuration | `make check` (avec `-short`) |
| intégration | adaptateurs face à un vrai PostgreSQL et Redpanda (Testcontainers) : suite de contrat des dépôts, consommateur (doublons, inconnus, DLQ), propagation des traces, compensations et échéances de la saga, projections du tableau | `make test` |
| bout en bout | les binaires compilés, lancés comme des processus : des événements de Contrats publiés dans le journal, jusqu'à la réponse de l'API ; un sinistre réglé par un Indemnisation joué par le test sur NATS, puis lu dans le tableau de bord | `make e2e` |

Les tests d'intégration et de bout en bout ont besoin de Docker, ou de Podman
(son socket utilisateur : `systemctl --user enable --now podman.socket`).

## Développement

```bash
make help    # les tâches disponibles
make check   # formatage, analyse statique et tests
make up      # PostgreSQL, Redpanda, NATS, collecteur OpenTelemetry et Jaeger
make run-worker
make run-api
```

## Configuration

Chaque binaire lit, par ordre de priorité croissante : les valeurs par
défaut (documentées dans [`configs/reference.yaml`](configs/reference.yaml),
générée à partir du code), son fichier YAML (`configs/api.yaml` ou
`configs/worker.yaml`, ou celui de `-config`), puis les variables
d'environnement (`messaging.redpanda.brokers` → `MESSAGING_REDPANDA_BROKERS`).
`-print-config` affiche la configuration effective ; `make
config-reference` régénère la référence et les fichiers `.env` d'exemple.

## API HTTP

Le contrat OpenAPI 3.1 est généré à partir du code (Huma) et versionné dans
[`api/openapi.yaml`](api/openapi.yaml) : un test échoue s'il n'est pas à jour
(`make openapi` le régénère). L'API tient les sinistres ; c'est le worker
qui tient les couvertures, relaie les commandes et applique les réponses.

| Méthode | Route | Effet |
|---------|-------|-------|
| `GET` | `/v1/couvertures/{contrat}` | la couverture d'un contrat, et les changements reçus |
| `GET` | `/v1/couvertures/{contrat}/verification?nature=&date=` | ce dommage, ce jour-là, est-il couvert ? |
| `POST` | `/v1/sinistres` | déclarer un sinistre (couvert : en expertise ; sinon refusé, avec le motif) |
| `GET` | `/v1/sinistres/{numero}` | le sinistre, l'état de son règlement et son historique |
| `POST` | `/v1/sinistres/{numero}/expertise` | le rapport de l'expert : l'indemnité est chiffrée et son règlement demandé |
| `PUT` | `/v1/sinistres/{numero}/coordonnees` | un nouvel IBAN, après un rejet de la banque |
| `GET` | `/v1/tableau` | le tableau de bord : compteurs par nature et état, dossiers escaladés, date du dernier événement appliqué |
| `GET` | `/v1/tableau/delais-expertise` | le délai moyen d'expertise, par mois de déclaration |
| `GET` | `/health/live`, `/health/ready` | sondes |

Un contrat que Sinistres ne connaît pas encore donne 404 ; une demande mal
formée ou un IBAN invalide, 422 ; une commande impossible à l'étape du
sinistre, 409 (RFC 9457).

## Licence

[MIT](LICENSE) : réutilisation libre, y compris commerciale, en gardant la
mention de copyright.
