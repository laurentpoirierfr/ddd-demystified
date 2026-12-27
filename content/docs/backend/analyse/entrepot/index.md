---
title: "V.14.1 Un entrepôt nourri par les événements"
weight: 1
---

# V.14.1 Un entrepôt nourri par les événements

## Pas dans les bases des services

La tentation est d'ouvrir aux actuaires un accès en lecture aux bases de
Contrats et de Sinistres. Trois raisons de ne pas le faire.

- **Les schémas appartiennent aux contextes.** La table `contrats` est
  un détail d'implémentation de Contrats, qu'il change quand son modèle
  l'exige (chapitre [V.8](../../avenants/base/) en a ajouté une table
  d'historique). Une requête d'actuaire écrite dessus casse à la
  prochaine migration, ou l'empêche.
- **Les bases servent les gestes du métier.** Une requête qui parcourt
  deux ans de dossiers pèse sur la base qui répond aux assurés.
- **Tout y est.** Le nom, le courriel, l'adresse, l'IBAN : un accès en
  lecture donne tout, et l'analyse n'a besoin de rien de cela.

L'entrepôt est donc un **contexte à part**, un sous-domaine de support
au sens du chapitre [III.1](../../../decouper/sous-domaines/), avec ses
propres tables, faites pour compter, et une seule source : les
**événements** que les contextes publient déjà.

## Les événements, plutôt que la capture des changements

Une autre voie existe : la capture des changements (*change data
capture*, CDC), qui recopie chaque modification des tables d'une base
en lisant son journal de transactions. Elle ne demande rien aux
services, et c'est sa faiblesse : elle recopie le schéma interne, ses
colonnes de travail, ses données personnelles, et casse quand le schéma
change. Elle convient pour copier une base vers une autre base pareille.

Les événements, eux, sont le **contrat public** des contextes : versionnés
(chapitre [VIII.7](../../../deployer/evolution/)), vérifiés à chaque
construction (chapitre [V.10](../../tests-contrat/)), et leurs données
personnelles y sont déjà scellées (chapitre
[VII.5](../../../securiser/donnees/chiffrer/)). Ils disent aussi ce qui
s'est **passé** (une garantie ajoutée, un dossier réglé), là où la capture
ne voit que des lignes qui changent.

La démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
tire deux ans de journaux d'un portefeuille de 5 000 contrats, plus
celui de Mme Martin, dans la forme exacte que publient Contrats et
Sinistres.

```text
  1. Ce que publie Contrats quand Mme Martin souscrit, et ce que l'entrepôt en garde
     contrat.souscrit.v2, evt-007018
     assure.nom coffre:v1:JGtC8Ybd…  assure.courriel coffre:v1:fTD4Vshg…  bien.adresse coffre:v1:ZQel5Ta8…
     bien.valeur_centimes 30000000, effet 2026-01-01, 3 garanties
```

Le nom, le courriel et l'adresse arrivent scellés : l'entrepôt ne pourrait
pas les lire, et ne le cherche pas. Il lit en **lecteur tolérant** :
quelques champs, le reste ignoré.

```go
	var d struct {
		Contrat string `json:"contrat"`
		Bien    struct {
			ValeurCentimes int64 `json:"valeur_centimes"`
		} `json:"bien"`
		Effet     string     `json:"effet"`
		Garanties []garantie `json:"garanties"`
	}
```

## Des tables faites pour compter

L'entrepôt range trois choses : les contrats, les périodes où chaque
garantie couvrait, et le dernier état de chaque dossier. Chaque message
s'applique dans sa transaction, et une seule fois : son identifiant entre
dans la table `lus`, comme les messages traités du chapitre
[V.4](../../integration/idempotence/).

```text
  2. Le chargement : deux ans de journaux, contrats et sinistres mêlés dans l'ordre de publication
     7 021 messages rangés en 6,8 s
     contrats    5 001 lignes : contrat_p, effet, fin, tranche
     garanties  18 786 lignes : contrat_p, nature, du, au, plafond_centimes
     sinistres     650 lignes : sinistre_p, contrat_p, nature, survenu, etat, indemnite_centimes, sequence
     H-1042 dans l'entrepôt : contrat_p 468c581738e5094a, effet 01/01/2026, tranche « 200 à 400 k€ »
```

Aucune colonne ne porte un nom, un courriel, une adresse, un IBAN, ni même
un numéro de contrat ou de dossier : `contrat_p` et `sinistre_p` sont des
**pseudonymes**, dont la page suivante dit d'où ils viennent. La valeur
du bien n'est gardée que par **tranche**.

## La sinistralité

Les actuaires parlent en **contrats-années** : un contrat qui a couvert
six mois compte pour une demi-année d'exposition. La **fréquence** est le
nombre de sinistres survenus par contrat-année, le **coût moyen**
l'indemnité moyenne des dossiers réglés. Le calcul de l'exposition est
une requête SQL : pour chaque garantie et chaque année, les jours où
elle couvrait, divisés par 365,25.

```sql
sum(least(coalesce(g.au, c.fin, $1::date), make_date(a.y + 1, 1, 1), $1::date)
    - greatest(g.du, make_date(a.y, 1, 1))) / 365.25 AS expo
```

```text
  3. La sinistralité de 2026, par garantie : ce que demandent les actuaires
     bris-de-glace                             1 433 contrats   1 253,2 c.-a.    45 sinistres  fréq.   3,59 %  coût moyen     431,95 €
     catastrophe-naturelle                     4 888 contrats   4 295,7 c.-a.    30 sinistres  fréq.   0,70 %  coût moyen   9 033,59 €
     degat-des-eaux                            4 888 contrats   4 295,7 c.-a.   281 sinistres  fréq.   6,54 %  coût moyen   1 521,93 €
     incendie                                  4 888 contrats   4 295,7 c.-a.    13 sinistres  fréq.   0,30 %  coût moyen  42 855,58 €
     vol                                       2 271 contrats   1 939,1 c.-a.    46 sinistres  fréq.   2,37 %  coût moyen   2 324,46 €
  4. Les journaux livrés une seconde fois (au moins une fois, chapitre V.4)
     0 message rangé, 7 021 déjà lus ; le tableau identique : true
```

Le tableau est le même après une seconde livraison de tous les messages :
le consommateur est idempotent, et un journal peut être relu sans
fausser un chiffre.

## Les vrais messages de Contrats

Le portefeuille de la démonstration est tiré par un générateur. Pour
vérifier que l'entrepôt lit bien ce que Contrats publie, la démonstration
reprend la méthode du chapitre [V.10](../../tests-contrat/) : Contrats
encode un échantillon de chaque type d'événement avec son propre
encodeur, et l'entrepôt les lit avec le sien.

```text
== TestLireLesEchantillons : les messages encodés par Contrats, lus par l'entrepôt
     contrat.souscrit.v2                  rangé
     contrat.avenant-retroactif.v1        ignoré
     contrat.bien-change.v1               ignoré
     contrat.garantie-ajoutee.v2          rangé
     contrat.garantie-retiree.v1          rangé
     contrat.plafond-modifie.v1           ignoré
     contrat.remis-en-vigueur.v1          ignoré
     contrat.resilie.v1                   rangé
     contrat.suspendu.v1                  ignoré
```

Les quatre types que l'entrepôt range sont lus sans erreur. Il en ignore
quatre autres, et c'est une **limite** à connaître : une suspension (le
chapitre [V.12](../../encaissement/impayes/) en produit à chaque impayé)
compte encore comme exposée, et un avenant rétroactif ne corrige pas
l'exposition passée. Pour des tarifs, l'erreur est faible ; pour des
provisions, il faudrait les lire.

> [!NOTE]
> L'entrepôt lit ici des messages remis un par un par le test. En
> production, ce serait un consommateur Watermill de plus sur les topics
> `contrats` et `sinistres`, avec son groupe de consommateurs, comme
> Sinistres au chapitre [V.4](../../integration/consommer/). Les deux
> topics sont créés sans limite de rétention ni compaction : un entrepôt
> nouveau les relit depuis le début.
