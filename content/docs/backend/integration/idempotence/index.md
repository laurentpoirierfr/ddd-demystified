---
title: "V.4.3 Livré au moins une fois"
weight: 3
---

# V.4.3 Livré au moins une fois

## D'où viennent les doublons

L'outbox ne perd rien, mais elle peut publier deux fois
([chapitre IV.4.3](../../../modeliser/evenements/publication/)) : le relais
publie, puis s'arrête avant d'effacer la ligne ; il la republie à son
retour. Le consommateur aussi relit : s'il traite un message puis s'arrête
avant de l'acquitter, le serveur le lui relivre. La livraison est **au
moins une fois**. Deux défenses se complètent :

| Défense | Où | Écarte | N'écarte pas |
|---|---|---|---|
| `Nats-Msg-Id` | le stream, à la publication | le même événement republié dans la fenêtre (2 minutes) | un doublon plus tardif, une relivraison au consommateur |
| La boîte de réception | la base de Sinistres, au traitement | tout message déjà traité par ce consommateur, quelle que soit sa date | — |

La **boîte de réception** (`processed_messages`) est une table de la base
de Sinistres, avec pour clé le nom du consommateur et l'identifiant du
message. Le cas d'usage y inscrit le message **dans la même transaction**
que la couverture : si l'inscription échoue parce que la ligne existe déjà,
rien n'est appliqué ; si l'application échoue, l'inscription est annulée,
et la relivraison réessaiera.

```go
err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
	premier, err := r.Inbox.MarkProcessed(ctx, ConsommateurCouvertures, messageID)
	if err != nil || !premier {
		return err // déjà traité : rien à faire
	}
	c, err := r.Couvertures.Lire(ctx, f.Contrat())
	…
	return r.Couvertures.Enregistrer(ctx, c)
})
```

## Trois publications du même fait

La démonstration publie la souscription, puis trois fois le même « plafond
modifié » : avec le même `Nats-Msg-Id`, puis avec un autre, comme le
ferait un relais revenu après la fenêtre ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== TestDemoDoublons
  1. publication du plafond (Nats-Msg-Id = ce-id)      : doublon écarté par le stream = false
  2. même Nats-Msg-Id, dans la fenêtre de 2m0s           : doublon écarté par le stream = true
  3. même ce-id, autre Nats-Msg-Id (hors fenêtre)      : doublon écarté par le stream = false
  livraisons au consommateur        : 3 (la souscription, et le plafond deux fois)
  appliquées à la couverture        : 2
  lignes de la boîte de réception   : 2
    changement : souscription
    changement : plafond degat-des-eaux : 2 000,00 € → 5 000,00 €
```

Le stream écarte la deuxième publication ; la troisième passe, et le
consommateur la reçoit. La boîte de réception reconnaît son `ce-id` et ne
l'applique pas. Sans elle, l'historique aurait montré deux changements de
plafond, et le gestionnaire aurait cru à deux avenants.

> [!TIP]
> L'idempotence se juge à l'effet, pas au message. Ajouter une ligne à un
> historique n'est pas idempotent ; affecter un plafond l'est. La boîte de
> réception rend idempotent ce qui ne l'est pas, à condition d'être dans la
> même transaction que l'effet.

## Ce que Sinistres ne sait pas lire

Contrats évolue sans demander la permission à ses abonnés. Deux cas se
présentent, et ne se traitent pas de la même façon :

```text
== TestDemoInconnus
  publié : contrat.souscrit.v1
  publié : contrat.prime-recalculee.v1
  publié : contrat.plafond-modifie.v2
  publié : contrat.plafond-modifie.v1
  changement appliqué : souscription
  changement appliqué : plafond degat-des-eaux : 2 000,00 € → 4 000,00 €
  en DLQ : contrat.plafond-modifie.v2
    raison : version inconnue "v2" de contrat.plafond-modifie (attendue v1)
```

- **Un type nouveau** (`contrat.prime-recalculee.v1`) est **ignoré** et
  acquitté : la prime n'intéresse pas Sinistres. Le consommateur ne s'arrête
  pas chaque fois que Contrats publie un fait de plus.
- **Une version nouvelle d'un type connu** (`plafond-modifie.v2`) est
  **refusée** : elle peut changer le sens des données (ici, le montant n'est
  plus en centimes). La lire avec le décodeur de la v1 donnerait un plafond
  faux. Elle part dans la **file des messages morts** (DLQ, le stream `DLQ`,
  sujet `dlq.<consommateur>`), avec sa raison, pour qu'une personne décide.
- **Le message suivant passe** : la DLQ sort le message du circuit, elle ne
  bloque pas le reste.

La règle, côté Contrats : publier la v2 **à côté** de la v1 tant que des
abonnés lisent la v1, comme pour l'API ([chapitre V.3.2](../../api/openapi/)).
Côté Sinistres : apprendre la v2, puis rejouer la DLQ.

Les erreurs passagères (la base de Sinistres indisponible) suivent un autre
chemin : quelques essais rapides dans le processus, puis le message est
rendu à JetStream, qui le relivre après un délai croissant (1 s, 5 s, 30 s,
2 min par défaut). Au-delà de cinq livraisons, il part aussi en DLQ. Les
tests d'intégration du module couvrent ces deux chemins.

## Le prix de l'ordre

Une relivraison a un effet de bord : pendant que le message attend son
délai, les suivants avancent. La démonstration publie une souscription,
l'ajout d'une garantie vol à 8 000 €, puis le relèvement de ce plafond à
15 000 €. La première livraison de l'ajout échoue (la base a hoqueté). Avec
cent messages en vol, puis avec un seul :

```text
== TestDemoOrdre
  1. souscrit         → appliqué
  2. garantie-ajoutee → échec passager, relivré plus tard
  3. plafond-modifie  → refusé : fait incohérent avec la couverture : vol non couverte
  4. garantie-ajoutee → appliqué
  plafond vol retenu par Sinistres : 8 000,00 € (Contrats : 15 000,00 €) ; en DLQ : 1
  1. souscrit         → appliqué
  2. garantie-ajoutee → échec passager, relivré plus tard
  3. garantie-ajoutee → appliqué
  4. plafond-modifie  → appliqué
  plafond vol retenu par Sinistres : 15 000,00 € (Contrats : 15 000,00 €) ; en DLQ : 0
```

Avec cent messages en vol, le relèvement de plafond double l'ajout qu'il
modifie. La couverture le refuse, à juste titre, et il part en DLQ ;
Sinistres retient 8 000 € quand Contrats en dit 15 000. Personne n'est
prévenu, sauf par la DLQ. Avec un seul message en vol (`MaxAckPending: 1`,
le réglage du worker), le serveur ne livre pas le suivant tant que le
précédent n'est pas acquitté : l'ordre du stream est gardé, et le plafond
est juste.

| | Un message en vol | Plusieurs messages en vol |
|---|---|---|
| Ordre | celui du stream | perdu à chaque relivraison |
| Débit | un traitement à la fois | autant de traitements que de messages en vol |
| Un message en échec | bloque les suivants jusqu'à son succès ou la DLQ | ne bloque rien |
| Convient | à une vue qui applique des changements dépendants | à des effets indépendants (envoyer un courrier) |

Sinistres a choisi l'ordre : pour une compagnie de la taille de celle du
livre, les changements de contrats se comptent par minute, pas par
milliseconde, et ne demandent pas de débit. Quand il en faudra, la solution n'est
pas de lâcher l'ordre, mais de le garder **par contrat** : plusieurs
consommateurs, chacun sur une partie des contrats. C'est ce que fait Kafka
avec ses partitions, à condition que tous les événements d'un contrat
passent par le même topic. C'est pour cette raison que Sinistres n'a pas
gardé l'adaptateur Redpanda du squelette : Contrats y publie un topic par
type d'événement, et l'ordre ne tient pas d'un topic à l'autre.

## Ce qu'il faut retenir du chapitre

- **Publier un événement d'intégration, pas un événement du domaine** :
  un nom versionné, un schéma JSON stable, une enveloppe CloudEvents. Le
  domaine ne sait rien du broker.
- **L'outbox découple la commande du broker** : NATS arrêté, Contrats
  accepte les trois commandes ; les événements attendent, puis partent dans
  l'ordre au retour du broker.
- **Le consommateur garde sa propre vue**, traduite dans son langage : il
  répond seul, en 1,4 ms, même Contrats arrêté. Le prix est un délai de
  cohérence, à juger selon la décision qui en dépend.
- **Au moins une fois, donc idempotent** : la déduplication du stream ne
  suffit pas ; la boîte de réception, dans la transaction de l'effet, écarte
  tout doublon.
- **Ignorer l'inconnu, refuser l'incompris, garder l'ordre** : un type
  nouveau est ignoré, une version nouvelle part en DLQ, et un message à la
  fois garde l'ordre dont dépend la vue.
