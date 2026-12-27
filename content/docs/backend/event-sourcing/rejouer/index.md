---
title: "V.11.2 Le dossier rejoué"
weight: 2
---

# V.11.2 Le dossier rejoué

## Décider, puis appliquer

Jusqu'ici, une commande du dossier faisait deux choses à la fois : elle
décidait (le rapport arrive-t-il au bon moment ? quelle indemnité ?) et
elle changeait l'état, champ par champ. Pour ranger le dossier par ses
faits, il faut **séparer** ces deux gestes. La commande décide, et
enregistre un fait ; un seul endroit, `appliquer`, change l'état en lisant
un fait.

```go
func (s *Sinistre) EnregistrerExpertise(dommages valeur.Montant, maintenant time.Time) error {
	if s.etat != EnExpertise {
		return s.refuser("expertise")
	}
	retenus := valeur.ApresVetuste(dommages, s.garantie.Vetuste)
	s.enregistrer(ExpertiseRendue{Le: maintenant, Dommages: dommages, Retenus: retenus,
		Indemnite: valeur.Indemnite(retenus, s.garantie.Franchise, s.garantie.Plafond)})
	if s.etat == EnExpertise {
		s.demanderReglement(maintenant)
	}
	return nil
}
```

`enregistrer` applique le fait, le garde pour le dépôt, et publie
l'événement du journal comme avant, avec l'état nouveau
([`faits.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/domain/sinistre/faits.go)) :

```go
func (s *Sinistre) enregistrer(f Fait) {
	s.appliquer(f)
	s.nouveaux = append(s.nouveaux, f)
	s.evenements = append(s.evenements, Evenement{Type: f.Type(), Sequence: len(s.historique), Le: f.Date(), Dossier: s.resume()})
}
```

`appliquer` est un grand `switch`, un cas par type de fait. Il ne décide
rien et ne refuse rien : le fait a eu lieu. Il écrit aussi la ligne
d'historique, qui n'est plus qu'une conséquence du fait :

```go
	case ExpertiseRendue:
		s.dommages, s.indemnite = f.Dommages, f.Indemnite
		if f.Indemnite.EstNul() {
			s.etat = SansIndemnite
		}
		vetuste := ""
		if s.garantie.Vetuste > 0 {
			vetuste = fmt.Sprintf(", vétusté %d %% → %s", s.garantie.Vetuste, f.Retenus)
		}
		quoi = fmt.Sprintf("expertise : dommages %s%s, franchise %s, plafond %s → indemnité %s",
			f.Dommages, vetuste, s.garantie.Franchise.Sur(f.Retenus), s.garantie.Plafond, f.Indemnite)
```

Rejouer un dossier, c'est partir d'un dossier vide et appliquer ses faits
dans l'ordre. Rien n'est décidé, aucune commande ne part vers
Indemnisation, aucun événement n'est publié : tout cela a eu lieu la
première fois.

```go
func Rejouer(faits []Fait) (*Sinistre, error) {
	return Poursuivre(nil, faits)
}
```

## Un fait porte le résultat, pas le calcul

Le fait `ExpertiseRendue` garde l'indemnité **calculée ce jour-là**, et
pas seulement les dommages. `appliquer` aurait pu la recalculer à partir de
la franchise et du plafond : le résultat serait le même aujourd'hui. Mais
les règles changent. Si la convention de gestion relève la franchise en
2030, rejouer en 2030 un dossier de 2026 recalculerait une autre
indemnité que celle qui a été payée. Le dossier rejoué mentirait sur son
propre passé.

D'où la règle : **la décision est dans la commande, son résultat est dans
le fait**. `appliquer` recopie, il ne calcule pas. Les autres faits suivent
la même règle : `DossierOuvert` garde la garantie retenue à la déclaration,
`ReglementEnvoye` le montant et l'IBAN de la demande, `ExpertRelance` le
nombre de jours écoulés. Un fait qui serait rejoué avec le code de demain
doit redonner le dossier d'hier.

Les noms aussi ont été choisis : `ReglementEnvoye`, `VirementRejete`,
`IndemnitePayee`, et non `ReglementDemande` ou `Regle`, qui sont déjà des
états du dossier. Un état dit où en est le dossier ; un fait dit ce qui lui
est arrivé.

## Deux sortes d'événements

Le dossier produit maintenant deux choses à chaque changement. Elles se
ressemblent, et ne servent pas au même usage :

| | Le fait (ce chapitre) | L'événement publié (chapitre V.6) |
|---|---|---|
| Pour qui | le dossier lui-même, son dépôt | les autres contextes, le tableau de bord |
| Ce qu'il porte | ce qui est arrivé, en entier (l'IBAN, la garantie retenue) | le résumé du dossier après le changement, sans données personnelles |
| Où il vit | `faits_sinistres`, pour toujours | l'outbox, puis le topic `sinistres` |
| Sa forme change | le dépôt doit relire toutes les anciennes | les lecteurs suivent la version (chapitre IV.4) |

Ranger le dossier par ses faits ne supprime pas le journal publié : les
autres contextes ne lisent pas le dépôt de Sinistres, pas plus qu'ils ne
lisaient sa table. Les deux s'écrivent dans la même transaction. Il y a
autant de faits que d'événements publiés : un par ligne d'historique.

## Le dépôt d'événements, dans PostgreSQL

Pas besoin d'une base spéciale : une table suffit
([`000007_faits.up.sql`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/postgres/migrations/000007_faits.up.sql)).

```sql
CREATE TABLE faits_sinistres (
    numero   text        NOT NULL,
    sequence integer     NOT NULL CHECK (sequence > 0),
    type     text        NOT NULL,
    forme    integer     NOT NULL CHECK (forme > 0),
    le       timestamptz NOT NULL,
    donnees  jsonb       NOT NULL,
    position bigint      NOT NULL GENERATED ALWAYS AS IDENTITY UNIQUE,
    PRIMARY KEY (numero, sequence)
);
```

- `sequence` est le rang du fait dans la vie du dossier. La **clé
  primaire** `(numero, sequence)` est le verrou optimiste : deux écritures
  qui ont lu le dossier à son quatrième fait veulent toutes deux écrire le
  cinquième ; la seconde ne passe pas.
- `forme` est la version du document `donnees` ; la page suivante s'en
  sert.
- `position` numérote les faits de tous les dossiers, dans l'ordre
  d'écriture, pour qu'une projection puisse tout relire.
- Des déclencheurs refusent `UPDATE`, `DELETE` et `TRUNCATE` : un fait ne
  se corrige pas, il se compense par un autre.

Le dépôt
([`faits.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/postgres/faits.go))
implémente le même port `SinistreRepository` que le dépôt par l'état.
`Enregistrer` ajoute les faits nouveaux à la suite de ceux que le dossier
avait lus :

```go
		rang := s.Version() + i + 1
		n, err := r.q.AjouterFait(ctx, db.AjouterFaitParams{Numero: s.Numero(), Sequence: int32(rang), Type: string(f.Type()),
			Forme: formeDe(f.Type()), Le: f.Date(), Donnees: doc})
		if err != nil {
			return fmt.Errorf("sinistre %s, fait %d : %w", s.Numero(), rang, err)
		}
		if n == 0 {
			return fmt.Errorf("sinistre %s, fait %d déjà écrit : %w", s.Numero(), rang, app.ErrConflit)
		}
```

`AjouterFait` est un `INSERT … ON CONFLICT (numero, sequence) DO NOTHING` :
un rang déjà pris rend zéro ligne, et le dépôt répond `ErrConflit`, que le
service sait déjà traiter (chapitre [IV.3](../../../modeliser/concurrence/)).
`Lire` relit les faits du dossier par ordre de rang, et les rejoue.

La table `sinistres` ne disparaît pas : elle devient une **projection**,
écrite dans la même transaction que les faits. Les échéances et les clés
d'idempotence la référencent par une clé étrangère, et c'est là que se
cherchent les dossiers d'un contrat. Mais elle ne dit plus rien que les
faits ne disent : la page suivante la refait de zéro.

L'unité de travail choisit le dépôt :
`postgres.NewUnitOfWork(pool, sorties).ParLesFaits(0)` range les dossiers
par leurs faits, sans instantané. Le service ne voit pas la différence.

## Six mois rejoués à l'identique

Changer la façon de ranger le dossier ne doit rien changer à ce qu'il
décide. Trois vérifications le montrent :

- chaque scénario des règles du dossier (chapitre
  [V.7](../../tests/)) rejoue, à la fin, les faits qu'il a produits, et
  compare le dossier rejoué à celui que les commandes ont construit ;
- la suite de contrat des ports et les scénarios du service tournent
  aussi sur le dépôt par les faits (`TestParLesFaits`), avec et sans
  instantanés ;
- la démonstration ([`demo.sh`](demo.sh),
  [`resultats.txt`](resultats.txt)) joue deux fois les six mois de
  sinistres du chapitre [V.6](../../cqrs/lecture/), rangés par leur état
  puis par leurs faits, et compare chaque dossier.

```text
  1. Six mois de sinistres, joués deux fois par le service (graine fixe)
     rangés par leur état : 1 808 dossiers, 8 226 transactions, en 13 s
     rangés par leurs faits : 1 808 dossiers, 8 226 transactions, en 11 s
  2. Le dépôt d'événements
     7 418 faits pour 1 808 dossiers : 1 à 11 par dossier, 4 au milieu
       declare                 1 808
       reglement-demande       1 266
       expertise               1 239
       regle                   1 209
       expert-relance            972
       dossier-escalade          471
       refuse                    364
       reglement-rejete           45
       coordonnees-rectifiees     44
  3. Chaque dossier, lu par son état et rejoué par ses faits
     1 808 dossiers lus de chaque côté : 1 808 identiques (la version mise à part)
```

Les 7 418 faits sont les 7 418 événements que le tableau de bord de la
page [V.6.3](../../cqrs/reconstruire/) relisait dans le topic : un fait,
un événement publié. Les dossiers ont de 1 à 11 faits ; un dossier
ordinaire en a 4 (déclaré, expertisé, règlement demandé, réglé). La durée
des deux passages est du même ordre : écrire quelques lignes courtes au
lieu de réécrire un document ne coûte pas plus cher.

## Deux écritures, un seul rang

Deux gestionnaires missionnent un expert sur le même dossier, au même
moment. Le test rejoue la course pas à pas : A lit le dossier, B le lit
aussi, écrit et valide ; A écrit à son tour.

```text
  4. Deux écritures sur le même dossier, à partir de la même lecture
     A lit S-000030 : 3 faits
     B lit S-000030 : 3 faits ; missionne l'expert EXP-0007, écrit le fait 4, valide
     A missionne l'expert EXP-0012, et veut écrire le fait 4
     A : sinistre S-000030, fait 4 déjà écrit : modification concurrente
     A est annulé, et peut relire puis rejouer sa commande : errors.Is(err, app.ErrConflit) = true
```

C'est le verrou optimiste du chapitre [IV.3](../../../modeliser/concurrence/),
sans colonne `version` : le rang du fait en tient lieu. A n'écrase pas B,
il apprend que le dossier a changé, et peut le relire.

## Un fait ne se corrige pas

```text
  5. Corriger un fait
     UPDATE : ERROR: faits_sinistres : un fait ne se modifie ni ne se supprime (S-000030, rang 4) (SQLSTATE 23001)
     DELETE : ERROR: faits_sinistres : un fait ne se modifie ni ne se supprime (S-000030, rang 4) (SQLSTATE 23001)
     TRUNCATE : ERROR: faits_sinistres : les faits ne se vident pas (SQLSTATE 23001)
```

Les déclencheurs sont une ceinture de sécurité, comme pour les grilles de
tarif de Contrats (chapitre [V.9](../../tarif/grilles/)) : le code n'écrit
jamais d'`UPDATE` sur cette table, mais un script de maintenance pressé le
pourrait. Une erreur se répare par un fait nouveau : un expert mal
désigné est remplacé par un nouvel ordre de mission, et les deux restent
dans l'histoire du dossier.

> [!NOTE]
> Le propriétaire du schéma peut retirer un déclencheur. Pour le journal
> d'audit, le chapitre [VII.4](../../../securiser/tracer/chaine/) retire en
> plus au compte du service `UPDATE`, `DELETE` et `TRUNCATE` (`droits.sql`,
> dans le cluster). Si Sinistres passait au rangement par les faits, la
> table `faits_sinistres` recevrait le même traitement.
