---
title: "V.6.3 Reconstruire"
weight: 3
---

# V.6.3 Reconstruire

## Une question nouvelle, sur le passé

En juillet, la responsable du service pose une question que le tableau ne
sait pas traiter : combien de jours entre la déclaration et le rapport de
l'expert, mois par mois, depuis janvier ? Le tableau garde l'état de
chaque dossier, pas la date de son expertise. Il ne l'a jamais retenue,
puisque personne ne la demandait.

Le journal, lui, l'a gardée : chaque rapport y est un événement
`sinistre.expertise.v1`, daté. Une **projection nouvelle** suffit, avec sa
table (`delais_expertise`) et son groupe de consommateurs
(`delais-expertise`). Un groupe nouveau commence au début du topic : il lit
tout ce qui s'est passé avant qu'il existe.

```go
func (p *DelaisExpertise) Appliquer(ctx context.Context, e sinistre.Evenement) (bool, error) {
	if e.Type != sinistre.EvtExpertise {
		return false, nil
	}
	return true, db.New(p.pool).NoterExpertise(ctx, db.NoterExpertiseParams{Numero: e.Dossier.Numero,
		DeclareLe: e.Dossier.DeclareLe, ExpertiseLe: e.Le})
}
```

Elle ne retient que les rapports, et ignore le reste. Un dossier n'a qu'un
rapport : relire le journal ne change rien (`ON CONFLICT DO NOTHING`).

## La démonstration : six mois relus

Le test joue six mois de sinistres comme à la page [V.6.1](../lecture/),
avec moins de dossiers. Il relaie ensuite le journal vers un vrai Redpanda,
et fait tourner les projections dans leurs consommateurs, comme le worker
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
  1. Le journal des sinistres : 7 418 événements pour 1 808 dossiers, de janvier à juin
     relayés vers le topic sinistres et projetés par le groupe tableau en 9,0 s
  2. Une question nouvelle, en juillet : le délai d'expertise, mois par mois
     le groupe delais-expertise démarre, et lit le journal depuis le début
     1 239 rapports d'expertise retrouvés en 3,5 s :
       01/2026   216 dossiers  15,8 jours en moyenne
       02/2026   228 dossiers  15,0 jours en moyenne
       03/2026   236 dossiers  16,4 jours en moyenne
       04/2026   235 dossiers  16,3 jours en moyenne
       05/2026   226 dossiers  16,6 jours en moyenne
       06/2026    98 dossiers  11,5 jours en moyenne
```

La réponse porte sur six mois, alors que la question a été posée en
juillet. Le chiffre de juin est un piège : au 30 juin, seuls les rapports
rapides des dossiers de juin sont arrivés, et la moyenne n'en retient que
ceux-là. Une projection dit ce que le journal contient, pas ce qu'il
contiendra. L'écran doit le montrer (« mois en cours, incomplet »), ou
attendre que le mois soit clos.

## Refaire le tableau

Un bogue dans la projection a faussé les compteurs, ou leur forme doit
changer. Le tableau n'est qu'une vue : on le vide, et on relit le journal.

```text
  3. Reconstruire le tableau : le vider, et le relire avec un groupe nouveau
     après le vidage : 0 événement appliqué, 0 compteur
     reconstruit en 6,4 s ; compteurs identiques à ceux d'avant : true
```

Le groupe nouveau (`tableau-2`) part du début du topic, comme l'avait fait
le groupe `delais-expertise`. La démonstration le fait de la façon la plus
simple, et en voit les limites :

| Ce que fait la démonstration | La limite | La parade |
|---|---|---|
| vider la table, puis relire | le tableau est vide ou faux pendant la reconstruction | construire dans une table nouvelle, pendant que l'ancienne sert, puis basculer |
| une transaction par événement | environ 1 150 événements par seconde ici (7 418 en 6,4 s) : un million d'événements prendrait un quart d'heure à ce rythme (estimation, pas mesurée) | appliquer par lots, comme le fait `AppliquerLot` pour remplir le tableau de la page V.6.1 |
| un nom de groupe nouveau | l'ancien groupe reste déclaré dans Redpanda | le supprimer après la bascule (`rpk group delete`) |

## Pourquoi un journal, et pas les dossiers

Le tableau aurait pu être reconstruit à partir de la table `sinistres` :
l'état de chaque dossier y est. Mais la question de juillet, non : la date
du rapport n'est que dans une ligne de texte de l'historique, pas dans une
colonne. Le modèle d'écriture garde ce dont la décision a besoin ; le
journal garde **ce qui s'est passé, et quand**. C'est ce qui permet de
répondre à des questions que personne n'avait posées quand les faits sont
arrivés.

## L'*event sourcing*, une option

Le livre publie un journal, mais l'état du dossier reste dans sa table : le
journal en est **dérivé**, écrit dans la même transaction, par l'outbox.
L'*event sourcing* inverse les rôles : les événements sont la **seule**
vérité, et l'état de l'agrégat se reconstruit en les rejouant.

| | État en table, journal publié (ce livre) | *Event sourcing* |
|---|---|---|
| La vérité | la ligne du dossier | la suite de ses événements |
| Charger un dossier | lire une ligne | relire ses événements (ou une photo, puis la suite) |
| Questions sur le passé | celles que le journal permet | toutes, par construction |
| Changer la forme d'un événement | les lecteurs suivent la version (chapitre IV.4) | il faut aussi savoir relire toutes les anciennes, pour toujours |
| Effacer une donnée personnelle | une mise à jour | un événement ne se modifie pas : chiffrer puis jeter la clé, ou réécrire le flux |
| Ce que l'équipe doit maîtriser | l'outbox, les projections | tout cela, plus le stockage des événements, les photos, la concurrence sur le flux |

La page [I.1.3](../../../comprendre/pourquoi-ddd/couts/) le disait déjà : l'*event sourcing* est une option pour
certains contextes, pas un prérequis du DDD. Il paie quand le métier pense
déjà en mouvements : une comptabilité, où le solde n'est que la somme des
écritures ; une piste d'audit exigée par le régulateur, où rien ne doit
pouvoir être réécrit. Sinistres n'en est pas là : son historique dans le
dossier et son journal publié répondent aux questions posées, sans qu'il
faille relire des événements pour savoir où en est un dossier. Le chapitre
[V.11](../../event-sourcing/) l'essaie pourtant, avec les mêmes tests, et
mesure ce qu'il apporte et ce qu'il coûte.

## Ce qu'il faut retenir du chapitre

- **CQRS sépare deux modèles, pas forcément deux bases** : le modèle
  d'écriture protège les règles d'un dossier à la fois ; le modèle de
  lecture a la forme de l'écran (des compteurs, des lignes typées, un index
  partiel), et lit 15 pages là où les dossiers en lisent 1 401.
- **La projection lit un journal** : les événements portent l'état du
  dossier et son rang ; ils partent par une outbox, dans la transaction du
  dossier, vers un topic gardé sans limite, avec le numéro du dossier pour
  clé.
- **Le rang rend la projection idempotente** : un événement relivré, ou le
  journal entier relu, ne compte rien deux fois, sans boîte de réception.
- **Le retard est assumé, et affiché** : l'API écrit même sans worker ; le
  tableau dit de quand il date ; un écran qui doit montrer ce que
  l'utilisateur vient de faire lit le modèle d'écriture.
- **Une vue se jette et se refait** : une question nouvelle sur le passé est
  une projection nouvelle qui relit le journal ; un tableau faux se vide et
  se reconstruit. L'*event sourcing* va plus loin, et coûte plus : c'est une
  option, pas une étape obligée.
