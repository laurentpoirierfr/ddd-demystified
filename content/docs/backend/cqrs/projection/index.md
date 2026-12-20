---
title: "V.6.2 La projection"
weight: 2
---

# V.6.2 La projection

## Le journal des sinistres

Pour tenir le modèle de lecture à jour, il faut savoir ce qui change. Le
sinistre le sait : chaque ligne de son historique est un changement. Il
produit désormais, avec chaque ligne, un **événement**, nommé au passé
comme au chapitre IV.4 : `sinistre.declare.v1`, `sinistre.expertise.v1`,
`sinistre.regle.v1`, `sinistre.dossier-escalade.v1`…

L'événement part par le même chemin que ceux de Contrats au chapitre V.4 :
une outbox (`watermill_journal`), écrite dans la transaction du dossier, que
le worker relaie vers un topic Redpanda, `sinistres`. La clé est le numéro
du dossier : ses événements sont dans une partition, dans l'ordre. Le topic
est gardé sans limite. C'est du streaming, au sens du chapitre V.4.1 : un
journal que chacun lit à son rythme, et que le tableau, ou un lecteur
nouveau, peut relire depuis le début.

Que porte l'événement ? Le chapitre IV.4.2 opposait les événements maigres
(ce qui a changé) et riches (l'état qui en résulte). Pour une projection, le
choix est vite fait : l'événement porte **l'état du dossier après le
changement**, et son **rang** dans la vie du dossier. Voici la `data` du
quatrième événement du dossier de Mme Martin, lue dans le topic par la
démonstration ci-dessous ; ses attributs CloudEvents (`ce_type` vaut
`sinistre.regle.v1`, `ce_subject` le numéro du dossier) sont dans les
en-têtes :

```text
{"sinistre":"S-000001","sequence":4,"contrat":"H-1042","nature":"degat-des-eaux","survenu":"2026-12-18","declare_le":"2026-12-20T09:53:42.488985149+01:00","etat":"regle","indemnite_centimes":200000,"escalade":false,"le":"2026-12-20T09:53:42.706201449+01:00"}
```

Ni l'IBAN, ni la description, ni l'historique : le journal est lu par
d'autres que Sinistres, et ce qui n'y est pas ne peut pas fuir. La partie
VII y reviendra.

## Appliquer un événement, une fois

La projection est un consommateur du topic, dans son groupe, `tableau`.
Pour chaque événement, une transaction : la ligne du dossier, les deux
compteurs, la position.

```go
avant, err := q.DossierDuTableau(ctx, d.Numero) // SELECT … FOR UPDATE
existe := err == nil
…
if existe && int(avant.Sequence) >= e.Sequence {
	return false, nil
}
```

Le rang fait le travail de la boîte de réception du chapitre V.4.3, sans
table de plus : un événement dont le rang n'est pas plus grand que le
dernier appliqué est écarté. Il couvre trois cas :

| Cas | Ce qui arrive | Ce que fait le rang |
|---|---|---|
| Le relais republie un événement après un arrêt | le même événement, deux fois | le second est écarté |
| Le consommateur ne l'a pas acquitté avant de s'arrêter | relivré au redémarrage | écarté |
| On relit le journal depuis le début | tous les événements, encore une fois | tous écartés, la vue ne bouge pas |

Et puisque l'événement porte l'état complet, la projection n'a pas besoin du
précédent pour appliquer le suivant : elle remplace la ligne du dossier, et
déplace le dossier d'une case à l'autre.

## La démonstration : le système complet

Le script lance le système des chapitres V.4 et V.5 : Contrats, Sinistres
(API et worker), Indemnisation, PostgreSQL, Redpanda et NATS
([`demo.sh`](demo.sh), [`../../integration/systeme.sh`](../../integration/systeme.sh),
[`resultats.txt`](resultats.txt)). Mme Martin déclare son dégât des eaux :

```text
== 1. Une déclaration, lue des deux côtés
POST /v1/sinistres → 201 {"numero":"S-000001","etat":"en_expertise"}
aussitôt, GET /v1/sinistres/S-000001 → 200 {"etat":"en_expertise"}
le tableau l'a appliquée 10 ms après la réponse de l'API :
  événements appliqués : 1
  degat-des-eaux en_expertise : 1 dossier(s), 0 €
```

Le dossier se relit aussitôt : `GET /v1/sinistres/{numero}` lit le modèle
d'écriture. Le tableau, lui, arrive après : le relais lit l'outbox, publie
dans Redpanda, la projection lit et applique. Le relais lit l'outbox toutes
les 200 ms (`saga.outbox_poll_interval`) : le délai dépend du moment où
tombe la déclaration. Il varie d'un passage à l'autre : 10 ms ici,
plusieurs centaines de millisecondes à d'autres passages, toujours moins
d'une seconde sur cette machine.

```text
== 2. L'expertise, puis le règlement par Indemnisation
POST expertise → 200 {"etat":"reglement_demande"}
trois événements de plus (expertise, règlement demandé, réglé) : appliqués en 370 ms
  événements appliqués : 4
  degat-des-eaux regle : 1 dossier(s), 2000 €
```

En 370 ms, la saga a fait son chemin jusqu'à Indemnisation et retour, et le
tableau l'a suivie : le dossier a quitté la case « en expertise » pour
« réglé », et y a emporté son indemnité.

## Le retard, assumé et affiché

```text
== 3. Le worker s'arrête : l'API écrit, le tableau attend
POST /v1/sinistres (incendie) → 201 {"numero":"S-000002","etat":"en_expertise"}
POST /v1/sinistres (degat-des-eaux) → 201 {"numero":"S-000003","etat":"en_expertise"}
POST /v1/sinistres (vol) → 201 {"numero":"S-000004","etat":"refuse"}
1 s plus tard, GET /v1/tableau → 200 ; événements appliqués : 4 (avant : 4) ; à jour au : inchangé (oui)
événements en attente dans l'outbox du journal : 4
worker redémarré : le tableau a rattrapé en 230 ms, démarrage compris ; outbox du journal : 0
```

Sans worker, les déclarations continuent : elles n'attendent pas le
tableau. Le tableau répond toujours, avec ce qu'il sait, et sa date ne bouge
pas. C'est cette date que l'écran doit afficher (« à jour au 20/12 à
9 h 53 ») : un tableau en retard n'est pas un problème, un tableau en retard
qui ne le dit pas en est un. Au redémarrage, les quatre événements en
attente partent, et le tableau rattrape.

| Écran | Lit | Retard toléré |
|---|---|---|
| Le détail d'un dossier, juste après une action | le modèle d'écriture | aucun : l'utilisateur doit voir ce qu'il vient de faire |
| Le tableau de bord du service | le modèle de lecture | quelques secondes, affichées |
| L'écran de l'assuré, « mes sinistres » (partie VI) | à décider avec le métier | l'assuré qui vient de déclarer doit voir sa déclaration |

La dernière ligne est le piège classique de CQRS : *lire ses propres
écritures*. Un assuré qui déclare puis rafraîchit sa liste ne comprendra
pas que son sinistre n'y soit pas. Les réponses sont simples : la liste de
l'assuré lit le modèle d'écriture (elle ne lit que ses dossiers), ou
l'écran ajoute lui-même le dossier qu'il vient de créer. Ce qui ne marche
pas, c'est d'espérer que le retard soit toujours petit.

## Relire le journal, sans rien compter deux fois

```text
== 4. Le groupe tableau relit le journal depuis le début
à relire : 8 événements (le décalage du groupe)
relus : décalage 0 ; événements appliqués : 8 (avant : 8) : chacun était déjà appliqué, d'après son rang
```

Le script remet le groupe `tableau` au début du topic (`rpk group seek`),
sans rien vider. Les huit événements sont relivrés, et aucun n'est appliqué
une seconde fois : les compteurs sont ceux d'avant. C'est le pire cas d'une
relivraison, et il ne coûte qu'une lecture.

> [!WARNING]
> **Un seul consommateur par dossier, pas un seul en tout.** Les
> événements d'un dossier sont dans une partition, donc appliqués dans
> l'ordre, l'un après l'autre. Ceux de partitions différentes s'appliquent
> en parallèle, et peuvent toucher les mêmes compteurs. La projection
> modifie donc toujours ses deux compteurs dans le même ordre (par nature,
> puis par état) : deux transactions ne s'attendent jamais l'une l'autre.
