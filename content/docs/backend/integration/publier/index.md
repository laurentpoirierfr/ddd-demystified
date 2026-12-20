---
title: "V.4.1 Publier"
weight: 1
---

# V.4.1 Publier

## Événement du domaine, événement d'intégration

Le chapitre IV.4 a nommé les faits du contrat : `PlafondModifie`,
`GarantieAjoutee`, `ContratResilie`. Ce sont des **événements du domaine** :
des types Go, dans le paquet `contrat`, que l'agrégat consigne et que seul
le contexte Contrats connaît. Ils peuvent changer à chaque refonte du
modèle, comme n'importe quel code interne.

Ce que Contrats envoie à Sinistres est autre chose : un **événement
d'intégration**, une promesse faite à d'autres équipes. Il a un nom stable
(`contrat.plafond-modifie.v1`), un schéma JSON que l'on ne casse pas, et
une enveloppe standard. C'est le **langage publié** de la carte des
contextes ([chapitre III.3](../../../decouper/carte/)) : Contrats le
définit, les autres s'y conforment, et une version nouvelle porte un nom
nouveau.

| | Événement du domaine | Événement d'intégration |
|---|---|---|
| Où il vit | `internal/domain/contrat` | dans le journal des événements, et dans le contrat avec les autres équipes |
| Qui le lit | le contexte lui-même (son outbox, ses politiques) | les autres contextes |
| Forme | un type Go | CloudEvents : des attributs de contexte en en-têtes `ce_*`, et `data` en JSON |
| Change | à chaque refonte du modèle | jamais en place : `v2` à côté de `v1` |
| Exemple | `contrat.PlafondModifie{Contrat, Nature, Ancien, Nouveau, Le}` | `contrat.plafond-modifie.v1`, montants en centimes |

La traduction de l'un vers l'autre est dans l'adaptateur de messagerie de
Contrats (`internal/adapters/messaging/events.go`) : le domaine ne connaît
ni JSON, ni CloudEvents, ni le broker.

## Messaging ou streaming

Reste à choisir ce qui transporte l'événement. Deux familles de brokers
se ressemblent de loin, et ne promettent pas la même chose.

La **messagerie** (*messaging*) transporte des messages **à traiter**.
Chaque message attend qu'un consommateur s'en charge. Une fois acquitté, il
a fini sa vie. Le broker suit chaque message : livré, acquitté, à relivrer
dans 30 s. Plusieurs workers peuvent se partager la même file, chacun
prenant le message suivant. NATS JetStream, RabbitMQ ou Amazon SQS
appartiennent à cette famille.

Le **streaming** ajoute des événements à un **journal** (*log*), et les y
garde. Lire n'efface rien. Chaque consommateur retient sa propre position
dans le journal (un *offset* par partition), et peut la ramener en
arrière pour relire. Le journal est découpé en partitions. L'ordre est
garanti dans une partition, et une **clé** choisit la partition de chaque
événement. Kafka et Redpanda, qui en parle le protocole, appartiennent à
cette famille.

| | Messagerie | Streaming |
|---|---|---|
| Ce qui circule | un message à traiter | un fait, ajouté à un journal |
| Après lecture | le message disparaît pour ce consommateur | l'événement reste, jusqu'à la fin de la rétention |
| La position de lecture | le broker suit chaque message | le consommateur garde un offset par partition |
| Un nouveau consommateur | reçoit les messages à venir | peut relire tout l'historique |
| L'ordre | celui de la file, tant qu'un seul message est en vol | celui de la partition, donc par clé |
| Un message en échec | relivré seul, plus tard ; les autres passent | bloque sa partition jusqu'à son succès ou la DLQ |
| Le parallélisme | autant de workers qu'on veut | autant de consommateurs que de partitions |

## Choisir selon le cas d'usage

Le choix ne se fait pas sur le produit, mais sur ce que le message dit et
sur ce qu'on attend de lui. Cinq questions suffisent le plus souvent :

1. **Le message dit-il ce qui s'est passé, ou demande-t-il qu'on fasse
   quelque chose ?** Un fait (« le plafond a changé ») n'a pas de
   destinataire : chacun en fait ce qu'il veut. Une commande (« payez
   cette indemnité ») en a un, qui doit répondre.
2. **Faudra-t-il le relire ?** Pour reconstruire une vue perdue, corriger
   un bogue de projection, ou brancher un consommateur qui n'existe pas
   encore.
3. **L'ordre compte-t-il, et à quelle maille ?** Souvent par entité (tous
   les événements d'un contrat dans l'ordre), rarement pour tout le
   système.
4. **Que faire d'un message qui échoue ?** Le réessayer seul plus tard
   et laisser passer les autres, ou s'arrêter, parce que les suivants en
   dépendent.
5. **Combien de lecteurs, et à quel rythme ?** Un worker qui se partage le
   travail avec d'autres, ou dix contextes qui lisent chacun à leur
   vitesse.

| Cas d'usage, dans la compagnie | Modèle | Ce qui décide |
|---|---|---|
| Tenir la vue des couvertures chez Sinistres (ce chapitre) | streaming | des faits, dans l'ordre de chaque contrat ; la vue se reconstruit en relisant le journal |
| Brancher le tableau de bord des sinistres ([chapitre V.6](../../cqrs/)) sur ce qui s'est déjà passé | streaming | un consommateur nouveau lit le journal depuis le début |
| Garder la piste d'audit des changements de contrats | streaming | un journal gardé, que personne ne modifie |
| Alimenter l'entrepôt de données ou l'actuariat | streaming | du volume, des lecteurs nombreux, et la relecture |
| Demander le paiement d'une indemnité (la saga du chapitre V.5) | messagerie | une commande adressée, traitée une fois, avec une réponse |
| Envoyer les courriers aux assurés, produire les PDF d'avenants | messagerie | du travail réparti entre workers, acquitté message par message |
| Relancer l'expert à J+10 | messagerie | une relivraison différée, propre à ce message |
| Rafraîchir un écran ouvert | messagerie, sans persistance | un message perdu ne coûte rien ; la latence compte |

Deux réflexes aident à trancher. Si l'on veut **effacer le message une
fois traité**, c'est de la messagerie. Si l'on veut **relire depuis le
début**, c'est du streaming. Un fait publié par un contexte pour les
autres, l'événement d'intégration de ce chapitre, appelle presque toujours
le streaming : son auteur ne sait pas qui le lira, ni quand.

Les frontières se recouvrent en pratique. JetStream garde ses streams et
sait les relire. Un groupe de consommateurs Kafka se partage les
partitions comme des workers se partagent une file. On peut donc tout
faire avec un seul broker, et une petite équipe a raison de n'en exploiter
qu'un : deux brokers, ce sont deux systèmes à installer, à surveiller, à
sécuriser et à mettre à jour. Le livre en garde deux parce que la
distinction s'y voit mieux : **Redpanda** porte le journal des événements
de Contrats, et **NATS JetStream** porte les commandes et réponses de la
saga d'indemnisation ([chapitre V.5](../../indemnisation/)).

Le journal de Contrats est un seul topic, `contrats`. Sa clé est le numéro
du contrat, et sa rétention est sans limite : un événement n'en sort
jamais. Le journal n'est pas compacté, car le compactage ne garde que le
dernier événement de chaque clé : on y perdrait la souscription de chaque
contrat modifié depuis.

## L'enveloppe : attributs de contexte et data

Un CloudEvent a deux parties. Les **attributs de contexte** décrivent
l'événement : ce qu'il est, d'où il vient, de quoi il parle. Les **données**
(`data`) portent le fait lui-même.

| Attribut | Rôle | Chez Contrats |
|---|---|---|
| `id` | identifier l'événement, pour écarter les doublons | un UUID v7, croissant dans le temps |
| `source` | dire qui l'a émis | `assurance/contrats` |
| `type` | dire ce qu'il est, et en quelle version | `contrat.plafond-modifie.v1` |
| `specversion` | la version de CloudEvents | `1.0` |
| `subject` | dire de quoi il parle | le numéro du contrat, aussi clé de partition |
| `time` | dater la publication | l'heure de l'écriture dans l'outbox |
| `datacontenttype` | dire comment lire `data` | `application/json` |

En **mode binaire**, que le livre suit, les attributs vont dans les
en-têtes du transport et `data` reste le corps du message, sans enveloppe.
Un consommateur peut alors router ou ignorer un message sans lire son
corps. Le **mode structuré** met tout dans un seul document JSON
(`{"specversion": …, "type": …, "data": {…}}`) : plus simple à journaliser,
mais il faut tout lire pour router.

Chaque transport a sa règle de nommage des en-têtes : le binding HTTP de
CloudEvents écrit `ce-type`, le binding Kafka `ce_type`. Dans les deux,
`datacontenttype` passe par l'en-tête `content-type`. Dans le code, les
attributs sont les **métadonnées** du message Watermill, et `data` son
**corps** (*payload*). Watermill en fait les en-têtes et la valeur du
message Kafka.

## L'outbox, pour de vrai

Le chapitre [IV.4.3](../../../modeliser/evenements/publication/) l'a
montré sur une simulation : publier après la transaction perd des
événements, publier avant en invente. La solution est l'**outbox** :
l'événement est écrit dans une table de la même base, dans la même
transaction que le contrat ([chapitre V.2.1](../../persistance/depot/) en a
montré la trace SQL). Un **relais** (le *forwarder* de Watermill, dans le
processus de l'API) lit cette table toutes les 200 ms, publie chaque
événement dans le topic `contrats`, puis l'efface.

Le relais ne dédoublonne pas. S'il s'arrête entre la publication et
l'effacement, il republie l'événement à son retour, et le journal le
contient deux fois. C'est la boîte de réception du consommateur qui
l'écarte (page [V.4.3](../idempotence/)).

## La démonstration : le système complet

Le script lance le système tel qu'il sera déployé, en plus petit :

- PostgreSQL, avec une base par contexte ;
- Redpanda, en un seul nœud ;
- trois binaires compilés, configurés par leurs seules variables
  d'environnement : l'API de Contrats (avec son relais), le worker et l'API
  de Sinistres.

Le même script démarre aussi NATS et le simulateur d'Indemnisation, qui
servent au chapitre V.5 ; les démonstrations de ce chapitre ne s'en
servent pas.

Les sources : [`demo.sh`](demo.sh), [`../systeme.sh`](../systeme.sh),
[`resultats.txt`](resultats.txt). Le script souscrit le contrat de
Mme Martin, puis cinq autres sur le système déjà chaud :

```text
== 1. Souscrire chez Contrats, lire chez Sinistres
POST /v1/contrats (Contrats)          → 201
GET /v1/couvertures/H-1042 (Sinistres) → 200, 1990 ms après
…
souscription H-2001, système chaud → Sinistres après 140 ms
souscription H-2002, système chaud → Sinistres après 190 ms
souscription H-2003, système chaud → Sinistres après 190 ms
souscription H-2004, système chaud → Sinistres après 210 ms
souscription H-2005, système chaud → Sinistres après 210 ms
```

Une fois le système chaud, un événement met de 140 à 210 ms à passer d'un
contexte à l'autre : c'est le rythme du relais, qui lit l'outbox toutes
les 200 ms. Les délais sont mesurés au centième de seconde. Le premier
événement, juste après le démarrage, a mis environ 2 s, à chaque passage.
Nous n'avons pas mesuré d'où viennent ces 2 s. La cause probable est le
temps que le consommateur de Sinistres rejoigne son groupe et reçoive ses
partitions.

Le script arrête ensuite Redpanda au milieu des modifications :

```text
== 2. Redpanda s'arrête ; Contrats continue d'accepter les commandes
sonde de Contrats                     → 503
PUT plafond dégât des eaux 5 000 €    → 200
POST garantie vol                     → 200
POST changement de bien               → 200
événements en attente dans l'outbox   : 3
Sinistres, « le vol est-il couvert ? » → {"couvert":false,"motif":"contrat H-1042, vol : garantie non souscrite"}
```

Sans broker, Contrats continue de servir : les trois commandes réussissent,
parce qu'elles n'écrivent que dans sa base. Les événements attendent dans
l'outbox. La sonde `/health/ready` passe à 503 : elle signale à
l'exploitation que les événements ne partent plus, sans gêner les
conseillers.

Pendant ce temps, Sinistres répond encore, mais avec ce qu'il savait : pour
lui, le vol n'est pas couvert. C'est le prix de l'autonomie, la
**cohérence à terme** : les deux contextes ne sont pas d'accord pendant
quelques instants, ici pendant toute la coupure du broker. La page
[V.4.2](../consommer/) dit pourquoi c'est acceptable ici.

## Un événement tel qu'il part

Voici le premier des trois événements en attente, tel que le relais le lit
dans l'outbox :

```text
== 3. Un événement tel qu'il attend dans l'outbox
{
  "destination_topic": "contrats",
  "metadata": {
    "ce_id": "01a29263-081b-7343-b2cd-94fc254e1203",
    "ce_source": "assurance/contrats",
    "ce_specversion": "1.0",
    "ce_subject": "H-1042",
    "ce_time": "2026-12-20T07:38:13.403216154Z",
    "ce_type": "contrat.plafond-modifie.v1",
    "content-type": "application/json"
  },
  "data": {
    "contrat": "H-1042",
    "nature": "degat-des-eaux",
    "ancien_centimes": 200000,
    "nouveau_centimes": 500000,
    "le": "2026-12-20T07:38:13.399687162Z"
  }
}
```

- **Les métadonnées** sont les attributs de contexte, nommés comme le veut
  le binding Kafka. `ce_subject` porte le numéro du contrat : le relais en
  fait la clé du message, et donc le choix de la partition.
- **Les données** portent le fait, riche ([chapitre
  IV.4.2](../../../modeliser/evenements/contenu/)) : l'ancien et le
  nouveau plafond, et l'instant du fait (`le`). Ce champ appartient au
  domaine et fait partie du schéma ; `ce_time` appartient à l'enveloppe.
- **Les montants sont en centimes**, entiers : pas de virgule flottante
  dans un contrat entre deux équipes, ni de format d'affichage.

## Le broker revient

```text
== 4. Redpanda revient ; le relais vide l'outbox, Sinistres rattrape
Sinistres à jour (version 4) après    : 1940 ms
événements en attente dans l'outbox   : 0
  souscription
  plafond degat-des-eaux : 2 000,00 € → 5 000,00 €
  garantie vol ajoutée
  déménagement
Sinistres, « le vol est-il couvert ? » → {"couvert":true,"plafond":800000}
```

Redpanda redémarré, les clients se reconnectent d'eux-mêmes. Le relais
publie les trois événements dans l'ordre de l'outbox, puis les efface.
Sinistres les applique dans le même ordre, et répond maintenant que le vol
est couvert, jusqu'à 8 000 €. Il a fallu environ 2 s, reconnexions
comprises. Aucune commande n'a été refusée, aucun événement perdu, et
personne n'a eu à rejouer quoi que ce soit à la main.

Le journal, enfin, vu par l'outil en ligne de commande de Redpanda :

```text
== 5. Le journal, vu de Redpanda
PARTITION  HIGH-WATERMARK
0          2
1          5
2          2
cleanup.policy delete
retention.ms -1
```

Les neuf événements (quatre pour H-1042, une souscription pour chacun des
cinq autres contrats) se répartissent sur les trois partitions. La clé
place tous les événements d'un même contrat dans la même partition.
`retention.ms -1` veut dire sans limite de durée. `cleanup.policy delete`
veut dire sans compactage : le seul nettoyage serait la rétention, et il
n'y en a pas.

> [!NOTE]
> Le topic `contrats` appartient à Contrats, qui le crée au démarrage.
> Sinistres le crée aussi, avec exactement les mêmes réglages, s'il démarre
> le premier : les deux services peuvent démarrer dans n'importe quel
> ordre. Un topic existant n'est pas modifié. Si les réglages divergeaient,
> le premier arrivé l'emporterait. Un test devrait alors les comparer, ou
> la création revenir à l'exploitation.
