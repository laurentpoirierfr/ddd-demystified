---
title: "V.4.2 Consommer"
weight: 2
---

# V.4.2 Consommer

## Une vue locale, pas une copie

Sinistres n'a pas besoin du contrat : il a besoin de savoir **ce qui est
couvert**. Son domaine a donc son propre agrégat, la `Couverture`
(`internal/domain/couverture`) : un numéro, une période, des garanties
avec leur franchise et leur plafond, l'adresse du bien, et l'historique des
changements reçus. Pas de prime, pas de nom de l'assuré, pas de valeur
déclarée du bien : ce sont des notions de Contrats.

La couverture répond à une seule question, dans le langage des sinistres :

```go
func (c *Couverture) Couvre(n Nature, jour time.Time) (Garantie, error)
```

Elle change par des **faits** : `ContratOuvert`, `GarantieAjoutee`,
`PlafondChange`, `BienDeplace`, `ContratClos`. Ce sont les mots de
Sinistres, pas ceux de Contrats : un contrat résilié, pour Sinistres, est
une couverture close à une date. Un fait qui contredit la couverture (une
garantie retirée qu'elle n'avait pas) est refusé : c'est le signe d'un
événement perdu ou désordonné, à ne pas avaler en silence.

## La traduction à l'entrée

Entre le langage publié de Contrats et le domaine de Sinistres, il y a une
**couche anticorruption** ([chapitre III.5](../../../decouper/anticorruption/)),
réduite ici à un fichier : `internal/adapters/messaging/events.go`. Elle :

- **recopie la forme** des données publiées, dans des structures à elle
  (`contratSouscritV1`…) : Sinistres n'importe aucun paquet de Contrats, et
  les deux modules n'ont aucune dépendance Go l'un sur l'autre ;
- **ne lit que ce dont elle a besoin** : un champ ajouté par Contrats est
  ignoré, un champ dont Sinistres n'a pas l'usage n'est pas déclaré (le
  *lecteur tolérant*) ;
- **valide et convertit** : centimes en `valeur.Montant`, dates ISO en
  jours, franchise fixe ou proportionnelle ;
- **décide de ce qui n'est pas lisible** : un type inconnu est ignoré, une
  version inconnue refusée (page [V.4.3](../idempotence/)).

La démonstration relit l'événement de souscription dans le journal, puis
lit ce que Sinistres en a gardé dans sa propre base
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== 1. Ce que Contrats publie (l'événement souscrit, relu dans le journal)
{"contrat":"H-1042","assure":{"nom":"Claire Martin","courriel":"martin@example.com"},"bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01","garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":14000000},{"nature":"degat-des-eaux","franchise":{"fixe_centimes":30000},"plafond_centimes":200000},{"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":14000000}]}

== 2. Ce que Sinistres en garde (sa table couvertures)
{"effet":"2026-01-01","adresse":"12 rue des Lilas, Lyon","courriel":"martin@example.com","garanties":[{"nature":"incendie","fixe_centimes":30000,"plafond_centimes":14000000},{"nature":"degat-des-eaux","fixe_centimes":30000,"plafond_centimes":200000},{"nature":"catastrophe-naturelle","pourcent":10,"max_centimes":150000,"min_centimes":38000,"plafond_centimes":14000000}]}
```

Le nom de l'assurée et la valeur du bien (300 000 €) ont disparu : ils
servent à Contrats pour tarifer et contrôler les plafonds, pas à Sinistres
pour instruire une déclaration. La franchise a changé de forme : imbriquée
chez Contrats, à plat chez Sinistres. La couverture est rangée en document
JSON (`jsonb`), lue et écrite d'un bloc, avec une version pour le verrou
optimiste : c'est un **modèle de lecture**, tenu à jour par un seul
écrivain, le worker. Les deux tables du contrat (chapitre
[V.2.1](../../persistance/depot/)) n'auraient rien apporté ici.

## L'autonomie

Contrats s'arrête. Sinistres continue :

```text
== 3. Contrats s'arrête ; Sinistres répond seul
GET Contrats /v1/contrats/H-1042 → connexion refusée
degat-des-eaux, le 2026-03-10  → 200 {"couvert":true,"plafond":200000}
vol, le 2026-03-10             → 200 {"couvert":false,"motif":"contrat H-1042, vol : garantie non souscrite"}
incendie, le 2025-12-24        → 200 {"couvert":false,"motif":"contrat H-1042, 24/12/2025 : le contrat ne courait pas à cette date"}
temps de réponse moyen sur 100 vérifications : 1,4 ms
```

Les trois réponses viennent de la base de Sinistres, sans appel réseau vers
un autre service : 1,4 ms en moyenne, sur la même machine, base chaude
(la mesure varie d'un passage à l'autre, et compte le lancement de
`curl`). Un appel synchrone à Contrats aurait ajouté son temps de réponse
à chaque vérification, et surtout sa disponibilité : Contrats arrêté, plus
aucune déclaration ne s'instruirait.

L'API de Sinistres ne publie rien et ne consomme rien ; c'est le **worker**
qui tient les couvertures à jour. On peut donc l'arrêter aussi :

```text
== 4. Le worker de Sinistres s'arrête ; Contrats revient et change un plafond
PUT plafond dégât des eaux 5 000 € (Contrats) → 200
Sinistres, 2 s plus tard : version 1, plafond 200000
le worker redémarre (son groupe a gardé ses offsets) : à jour après 220 ms, plafond 500000
```

Pendant l'arrêt du worker, l'événement attend dans le journal, comme tous
les autres. Le worker lit au nom d'un **groupe de consommateurs**
(`couvertures`), et Redpanda retient, pour ce groupe, l'offset atteint dans
chaque partition. Redémarré, le worker reprend là où il s'était arrêté,
sans rien rejouer ni rien manquer. Le délai de reprise varie d'un passage à
l'autre : 220 ms ici, jusqu'à 2,3 s dans un autre passage, le temps que le
groupe se reforme.

## Reconstruire la vue en relisant le journal

Le journal garde tout, sans limite de durée. La vue de Sinistres n'est donc
qu'une **projection** : on peut la jeter et la refaire. C'est utile après
un bogue de traduction corrigé, une colonne ajoutée à la vue, ou une base
perdue. La démonstration arrête le worker, vide les tables de Sinistres,
ramène l'offset du groupe au début du journal, et relance le worker :

```text
== 5. Reconstruire la vue : vider la table, relire le journal depuis le début
couvertures après TRUNCATE : 0
TOPIC     PARTITION  PRIOR-OFFSET  CURRENT-OFFSET
contrats  0          -1            0
contrats  1          2             0
contrats  2          -1            0
reconstruite en 350 ms ; identique à l'avant : oui
```

`rpk group seek couvertures --to start` ramène le groupe à l'offset 0 de
chaque partition. Le groupe en était à l'offset 2 de la partition 1, celle
du contrat H-1042, et n'avait rien lu dans les autres (`-1`). Le worker
relit les deux événements du contrat, et la couverture reconstruite est
identique à l'avant, document et version compris. La boîte de réception a
été vidée avec la vue : sans cela, elle aurait écarté les événements
relus comme des doublons.

Un nouveau consommateur fait la même chose sans rien vider : il commence
au début du journal, et rattrape l'historique. C'est ce que fera le
tableau de bord des sinistres au [chapitre V.6](../../cqrs/reconstruire/). Avec une messagerie qui
efface les messages acquittés, il n'y aurait plus rien à relire : il
faudrait demander à Contrats de tout republier.

## Quand la cohérence à terme suffit, et quand elle ne suffit pas

Pendant 2 s, Sinistres a cru que le plafond était de 2 000 € quand Contrats
disait 5 000 €. Pour une déclaration, c'est acceptable : le gestionnaire
instruit le dossier en heures, pas en millisecondes, et la couverture garde
l'historique de ses changements, datés, pour qu'il voie qu'un plafond vient
de bouger. Le sinistre lui-même est daté : c'est la couverture **à la date
du sinistre** qui compte, et un relèvement de plafond postérieur ne le
couvre pas.

| La vue locale suffit | Il faut demander au propriétaire |
|---|---|
| un délai de quelques secondes ne change pas la décision | la décision doit voir la toute dernière écriture (un paiement, un solde) |
| la décision peut être revue si un fait arrive ensuite | la décision est irréversible et immédiate |
| on veut que le contexte fonctionne seul | l'autre contexte doit pouvoir refuser (une réservation, un stock) |

Dans le second cas, ce n'est plus une vue qu'il faut, mais une commande
envoyée au propriétaire, qui peut la refuser : c'est le sujet de la saga
d'indemnisation, au chapitre V.5.
