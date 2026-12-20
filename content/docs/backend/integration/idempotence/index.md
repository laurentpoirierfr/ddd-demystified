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
avant d'enregistrer son offset, il reprend à l'offset précédent et relit
le message. La livraison est **au moins une fois**.

Le producteur du relais est **idempotent** (`Producer.Idempotent` dans la
configuration Kafka) : si l'envoi d'un lot échoue et que le client le
renvoie, le broker reconnaît le lot et ne l'écrit pas deux fois. Cela
protège des réessais d'une même session, pas d'un relais redémarré, qui
se présente au broker comme un nouveau producteur. Contre ce doublon-là,
il ne reste qu'une défense, chez le consommateur.

La **boîte de réception** (`processed_messages`) est une table de la base
de Sinistres, avec pour clé le nom du consommateur et l'identifiant de
l'événement (`ce_id`). Le cas d'usage y inscrit le message **dans la même
transaction** que la couverture : si l'inscription échoue parce que la
ligne existe déjà, rien n'est appliqué ; si l'application échoue,
l'inscription est annulée, et la relivraison réessaiera.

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

## Deux publications du même fait

La démonstration publie la souscription, puis deux fois le même « plafond
modifié », avec le même `ce_id`, comme le ferait un relais redémarré
avant d'avoir effacé sa ligne ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== TestDemoDoublons
  messages du contrat dans le journal : 3 (la souscription, et le plafond deux fois)
  livraisons au consommateur          : 3
  appliquées à la couverture          : 2
  lignes de la boîte de réception     : 2
    changement : souscription
    changement : plafond degat-des-eaux : 2 000,00 € → 5 000,00 €
```

Le journal garde les deux copies, et le consommateur les reçoit toutes les
deux. La boîte de réception reconnaît le `ce_id` de la seconde et ne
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
  faux. Elle part dans la **file des messages morts** (DLQ, le topic
  `dlq.<consommateur>`), avec sa raison, pour qu'une personne décide.
- **Le message suivant passe** : la DLQ sort le message du circuit, elle ne
  bloque pas le reste.

La règle, côté Contrats : publier la v2 **à côté** de la v1 tant que des
abonnés lisent la v1, comme pour l'API ([chapitre V.3.2](../../api/openapi/)).
Côté Sinistres : apprendre la v2, puis rejouer la DLQ.

Les erreurs passagères (la base de Sinistres indisponible) suivent un autre
chemin : quelques essais rapides dans le processus, puis le message est
réessayé après un délai croissant (1 s, 5 s, 30 s, 2 min par défaut).
Pendant ce délai, sa partition attend : les messages suivants de la même
partition ne passent pas devant lui. Au-delà de cinq livraisons, il part
aussi en DLQ, et la partition repart. Les tests d'intégration du module
couvrent ces deux chemins.

## Le prix de l'ordre

L'ordre ne vaut qu'à l'intérieur d'une partition. Tout dépend donc de la
façon de découper le journal. La démonstration publie une souscription,
l'ajout d'une garantie vol à 8 000 €, puis le relèvement de ce plafond à
15 000 €. La première livraison de l'ajout échoue (la base a hoqueté), et
il est relivré 2 s plus tard. Deux découpages sont essayés : un topic par
type d'événement, puis un seul journal dont la clé est le numéro du
contrat.

```text
== TestDemoOrdre
  1. souscrit         → appliqué
  2. garantie-ajoutee → échec passager, relivré dans 2 s
  3. plafond-modifie  → refusé : fait incohérent avec la couverture : vol non couverte
  4. garantie-ajoutee → appliqué
  plafond vol retenu par Sinistres : 8 000,00 € (Contrats : 15 000,00 €) ; en DLQ : 1
  1. souscrit         → appliqué
  2. garantie-ajoutee → échec passager, relivré dans 2 s
  3. garantie-ajoutee → appliqué
  4. plafond-modifie  → appliqué
  plafond vol retenu par Sinistres : 15 000,00 € (Contrats : 15 000,00 €) ; en DLQ : 0
```

Avec un topic par type, le relèvement de plafond est dans un autre topic
que l'ajout qu'il modifie. Rien ne le retient : il passe pendant que
l'ajout attend sa relivraison. La couverture le refuse, à juste titre, et
il part en DLQ. Sinistres retient 8 000 € quand Contrats en dit 15 000, et
personne n'est prévenu, sauf par la DLQ.

Avec un seul journal, les trois événements du contrat sont dans la même
partition. L'ajout en échec bloque sa partition pendant les 2 s de délai,
et le relèvement l'attend : le plafond est juste.

| | Un topic par type | Un journal, clé = numéro du contrat |
|---|---|---|
| Ordre | aucun entre deux types | celui de chaque contrat |
| Un consommateur qui ne veut qu'un type | lit son topic seul | lit tout et ignore le reste |
| Un message en échec | ne bloque que son type | bloque sa partition, donc les contrats de cette partition |
| Le parallélisme | un consommateur par topic et par partition | autant de consommateurs que de partitions |
| Convient | à des faits indépendants les uns des autres | à une vue qui applique des changements dépendants |

Sinistres tient une vue dont les changements dépendent les uns des autres :
il lui faut l'ordre de chaque contrat, et donc un seul journal. Le
parallélisme ne s'y perd pas : avec trois partitions, trois workers se
partagent les contrats, chacun dans l'ordre. Le prix, c'est qu'un message
en échec retarde aussi les autres contrats de sa partition, jusqu'à son
succès ou la DLQ. Ignorer les types inutiles ne coûte presque rien : la
couche anticorruption les écarte sur leur `ce_type`, sans lire leur corps.

## Ce qu'il faut retenir du chapitre

- **Publier un événement d'intégration, pas un événement du domaine** :
  un nom versionné, un schéma JSON stable, une enveloppe CloudEvents, ses
  attributs en en-têtes et `data` en corps. Le domaine ne sait rien du
  broker.
- **Messagerie pour ce qu'on demande, streaming pour ce qui s'est passé** :
  une commande va à un destinataire et disparaît une fois traitée ; un fait
  reste dans un journal, que chacun relit à son rythme. Les faits de
  Contrats vont dans le journal Redpanda.
- **L'outbox découple la commande du broker** : Redpanda arrêté, Contrats
  accepte les trois commandes ; les événements attendent, puis partent dans
  l'ordre au retour du broker.
- **Le consommateur garde sa propre vue**, traduite dans son langage : il
  répond seul, en 1,4 ms, même Contrats arrêté, et la reconstruit en
  relisant le journal. Le prix est un délai de cohérence, à juger selon la
  décision qui en dépend.
- **Au moins une fois, donc idempotent ; l'ordre se choisit par la clé** :
  la boîte de réception, dans la transaction de l'effet, écarte tout
  doublon ; un journal dont la clé est le numéro du contrat garde l'ordre
  dont dépend la vue.
