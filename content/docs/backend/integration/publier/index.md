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
| Où il vit | `internal/domain/contrat` | dans le broker, et dans le contrat avec les autres équipes |
| Qui le lit | le contexte lui-même (son outbox, ses politiques) | les autres contextes |
| Forme | un type Go | CloudEvents : des en-têtes `ce-*` et des données JSON |
| Change | à chaque refonte du modèle | jamais en place : `v2` à côté de `v1` |
| Exemple | `contrat.PlafondModifie{Contrat, Nature, Ancien, Nouveau, Le}` | `contrat.plafond-modifie.v1`, montants en centimes |

La traduction de l'un vers l'autre est dans l'adaptateur de messagerie de
Contrats (`internal/adapters/messaging/events.go`) : le domaine ne connaît
ni JSON, ni CloudEvents, ni NATS.

## L'outbox, pour de vrai

Le chapitre [IV.4.3](../../../modeliser/evenements/publication/) l'a
montré sur une simulation : publier après la transaction perd des
événements, publier avant en invente. La solution est l'**outbox** :
l'événement est écrit dans une table de la même base, dans la même
transaction que le contrat ([chapitre V.2.1](../../persistance/depot/) en a
montré la trace SQL). Un **relais** (le *forwarder* de Watermill, dans le
processus de l'API) lit cette table toutes les 200 ms, publie chaque
événement dans NATS JetStream, puis l'efface.

Le relais publie sur le sujet `contrats.<nom>` du stream `CONTRATS`, avec
l'en-tête `Nats-Msg-Id` égal à l'identifiant de l'événement (`ce-id`) : si
le relais republie un événement dans les deux minutes, le stream le
reconnaît et l'écarte (page [V.4.3](../idempotence/)).

## La démonstration : le système complet

Le script lance le système tel qu'il sera déployé, en plus petit :
PostgreSQL avec une base par contexte, NATS JetStream, et trois binaires
compilés, configurés par leurs seules variables d'environnement : l'API de
Contrats (avec son relais), le worker et l'API de Sinistres
([`demo.sh`](demo.sh), [`../systeme.sh`](../systeme.sh),
[`resultats.txt`](resultats.txt)). Il souscrit le contrat de Mme Martin,
puis arrête NATS au milieu des modifications :

```text
== 1. Souscrire chez Contrats, lire chez Sinistres
POST /v1/contrats (Contrats)          → 201
GET /v1/couvertures/H-1042 (Sinistres) → 200, 152 ms après

== 2. NATS s'arrête ; Contrats continue d'accepter les commandes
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
l'exploitation que les événements ne partent plus, sans que les
conseillers en soient gênés. Le délai de 152 ms de la première étape
varie d'un passage à l'autre : il a atteint 700 ms dans un autre passage,
selon le moment où le relais relit sa table.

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
  "destination_topic": "contrats.plafond-modifie",
  "metadata": {
    "ce-id": "01a28f4c-c455-717e-80ea-16036f31408e",
    "ce-source": "assurance/contrats",
    "ce-specversion": "1.0",
    "ce-subject": "H-1042",
    "ce-time": "2026-12-19T17:15:02.613098613Z",
    "ce-type": "contrat.plafond-modifie.v1",
    "content-type": "application/json"
  },
  "donnees": {
    "contrat": "H-1042",
    "nature": "degat-des-eaux",
    "ancien_centimes": 200000,
    "nouveau_centimes": 500000,
    "le": "2026-12-19T17:15:02.611501624Z"
  }
}
```

- **L'enveloppe** suit CloudEvents en mode binaire : `ce-id` identifie
  l'événement (un UUID v7, croissant dans le temps), `ce-type` dit quoi et
  en quelle version, `ce-subject` de quel contrat il s'agit. Ces attributs
  deviennent des en-têtes NATS : un consommateur peut trier sans lire les
  données.
- **Les données** portent le fait, riche ([chapitre
  IV.4.2](../../../modeliser/evenements/contenu/)) : l'ancien et le
  nouveau plafond, et l'instant du fait (`le`), distinct de l'instant de
  la publication.
- **Les montants sont en centimes**, entiers : pas de virgule flottante
  dans un contrat entre deux équipes, ni de format d'affichage.

## Le broker revient

```text
== 4. NATS revient ; le relais vide l'outbox, Sinistres rattrape
Sinistres à jour (version 4) après    : 152 ms
événements en attente dans l'outbox   : 0
  souscription
  plafond degat-des-eaux : 2 000,00 € → 5 000,00 €
  garantie vol ajoutée
  déménagement
Sinistres, « le vol est-il couvert ? » → {"couvert":true,"plafond":800000}
```

NATS redémarré, le client du relais se reconnecte de lui-même, publie les
trois événements dans l'ordre de l'outbox, et les efface. Sinistres les
applique dans le même ordre, et répond maintenant que le vol est couvert,
jusqu'à 8 000 €. Aucune commande n'a été refusée, aucun événement perdu, et
personne n'a eu à rejouer quoi que ce soit à la main.

> [!NOTE]
> Le stream `CONTRATS` appartient à Contrats, qui le crée au démarrage.
> Sinistres le crée aussi, avec exactement les mêmes réglages
> (`CreateOrUpdateStream`) : les deux services peuvent démarrer dans
> n'importe quel ordre. Si les réglages divergeaient, chacun réécrirait
> ceux de l'autre à son démarrage ; un test devrait alors les comparer, ou
> la création revenir à l'exploitation.
