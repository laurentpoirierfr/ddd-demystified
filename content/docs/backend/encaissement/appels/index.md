---
title: "V.12.1 Appeler les cotisations"
weight: 1
---

# V.12.1 Appeler les cotisations

## L'échéancier

Le contrat dit ce qui est couvert ; l'**échéancier** dit comment la prime
se paie : combien par an, en combien de fois, à partir de quand, sur quel
mandat de prélèvement. Le paquet
[`encaissement`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/domain/encaissement/encaissement.go)
le garde à côté du contrat, dans le même contexte, sans le mêler à
l'agrégat : le contrat n'a pas à changer de version quand un prélèvement
est rejeté.

Chaque échéance donne lieu à un **appel de cotisation** : ce que l'assuré
doit ce jour-là, et où en est son paiement. La démonstration
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) commence par les
échéances de Mme Martin.

```text
  1. L'échéancier de Mme Martin : H-1042, 365,00 € par an, en 12 fois, à partir du 05/01/2026
     05/01 30,42 €   05/02 30,42 €   05/03 30,42 €   05/04 30,42 €   05/05 30,42 €   05/06 30,42 €
     05/07 30,42 €   05/08 30,42 €   05/09 30,41 €   05/10 30,41 €   05/11 30,41 €   05/12 30,41 €
     12 échéances, 365,00 € en tout
     ouvert le 31/01 : 31/01 28/02 31/03 30/04 31/05 30/06 ; AddDate(0, 1, 0) aurait donné le 03/03
```

Deux règles se cachent dans ces lignes.

**Les centimes ne se perdent pas.** 365 € ne se divisent pas en douze
parts égales au centime. Arrondir chaque part ferait 365,04 € ou 364,92 €
sur l'année. La prime est **répartie** (`Montant.Repartir`, chapitre
[IV.1](../../../modeliser/objets-valeurs/)) : des parts qui diffèrent d'un
centime au plus, les plus grandes d'abord, et dont la somme fait
exactement la prime.

**Le 31 janvier plus un mois n'existe pas.** `AddDate(0, 1, 0)` de la
bibliothèque standard de Go normalise : le 31 février devient le 3 mars.
Un échéancier ouvert le 31 janvier n'aurait pas d'échéance en février,
et deux en mars. Le bogue est apparu au premier passage de la
démonstration, sur les deux mille échéanciers de la section suivante :
deux appels du même contrat au même mois, et la clé de la table qui
refuse le second. L'échéancier avance donc au même jour du mois, ou au
dernier jour d'un mois plus court :

```go
func moisPlus(d time.Time, n int) time.Time {
	premier := time.Date(d.Year(), d.Month()+time.Month(n), 1, 0, 0, 0, 0, d.Location())
	dernier := premier.AddDate(0, 1, -1).Day()
	return premier.AddDate(0, 0, min(d.Day(), dernier)-1)
}
```

Un test du domaine le fige : ouvert le 31/01, l'échéancier tombe le
28/02, le 31/03, le 30/04, le 31/05.

## L'émission, un traitement par lots

Le 5 de chaque mois, il faut créer les appels de toutes les échéances
arrivées. Rien ne s'est **passé** : aucune commande, aucun événement. La
date est arrivée, c'est tout. C'est un traitement **par lots**, lancé par
le calendrier, comme l'échéancier du dossier de sinistre au chapitre
[V.5](../../indemnisation/delais/).

Un traitement par lots dans un service qui vit d'événements a trois
obligations :

- **une transaction par lot**, pas une pour tout : une transaction de
  2 000 contrats garderait ses verrous longtemps, et une panne à la fin
  annulerait tout ;
- **reprendre là où il s'est arrêté**, ou tout refaire sans dommage :
  ici, tout refaire, car chaque appel a une clé naturelle, le contrat et
  la date d'échéance ;
- **produire des faits**, pour que la suite du système n'ait pas à
  scruter des tables : ici, les appels eux-mêmes, que la présentation
  lira, et plus loin l'événement de suspension.

```go
func (s *EncaissementService) Emettre(ctx context.Context, jusqua time.Time) (Emission, error) {
	var b Emission
	apres := contrat.Numero("")
	for {
		fini := false
		err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
			lot, err := r.Encaissement.Echeanciers(ctx, apres, s.Lot)
			if err != nil || len(lot) == 0 {
				fini = true
				return err
			}
			for _, e := range lot {
				for _, ech := range e.Echeances(jusqua) {
					cree, err := r.Encaissement.CreerAppel(ctx, encaissement.NouvelAppel(e, ech))
					// … compter l'appel, créé ou déjà là
				}
			}
			apres = lot[len(lot)-1].Contrat
			return nil
		})
```

Les échéanciers se lisent par **clé** (`WHERE contrat > @apres ORDER BY
contrat LIMIT 100`), pas par `OFFSET` : un lot ne saute ni ne relit une
ligne si d'autres échéanciers s'ouvrent pendant le traitement. L'appel
s'écrit avec `ON CONFLICT (contrat, echeance) DO NOTHING` : un appel qui
existe déjà n'est pas recréé, et compte comme « déjà là ».

## La panne, et la relance

Le test ouvre deux mille échéanciers (graine fixe), puis lance l'émission
du 5 avril avec une unité de travail qui perd la base à la septième
transaction.

```text
  2. Le portefeuille : 2 000 échéanciers ouverts dans l'année (graine fixe)
     1 214 mensuels, 288 trimestriels, 498 annuels
  3. L'émission du 05/04/2026, par lots de 100 échéanciers, une transaction par lot
     la base tombe à la 7e transaction : 6 lots validés, 2 790 appels créés
     erreur : connexion à la base perdue
     en base : 2 790 appels
     relancée : 20 lots, 6 548 appels créés, 2 790 déjà là, en 1,4 s
     en base : 9 338 appels, 0 en double
     relancée encore : 0 appel créé, 9 338 déjà là
```

Les six lots validés le restent : 2 790 appels. La relance repart du
début, retrouve ces appels, et crée les autres. Une troisième émission ne
crée rien. Le traitement est **idempotent** par construction : on peut le
relancer après une panne, ou par erreur, sans réfléchir.

Il ne reprend pas là où il s'était arrêté : il relit les 600 premiers
échéanciers pour rien. Pour ce volume, c'est plus simple et plus sûr que
de tenir un curseur ; pour des millions de contrats, on noterait le
dernier contrat traité dans la même transaction que le lot.

## Deux émissions en même temps

Un planificateur mal réglé lance deux fois le traitement, au même moment.

```text
  4. Deux émissions en même temps, sur une base neuve
     A : 9 338 créés, 0 déjà là ; B : 0 créés, 9 338 déjà là
     en base : 9 338 appels, 0 en double
```

Aucun doublon : la clé unique de la table tient, même entre deux
transactions concurrentes. Mais l'une a fait tout le travail, et l'autre
l'a suivie pas à pas, en attendant à chaque ligne que la première valide,
pour constater que l'appel existait. Le résultat est juste, le travail
fait deux fois. La clé unique **protège** ; elle ne **coordonne** pas.
Pour qu'un seul traitement tourne à la fois, il faut le dire : un verrou
consultatif PostgreSQL (`pg_try_advisory_lock`) pris au début, ou un
`CronJob` Kubernetes avec `concurrencyPolicy: Forbid`, comme les
sauvegardes de la page [VIII.3.2](../../../deployer/dependances/comptes/).

> [!NOTE]
> Les appels ne sont pas publiés comme événements : personne, hors de
> l'encaissement, n'a besoin de savoir qu'une cotisation est appelée. Ce
> qui intéresse les autres contextes, c'est la **conséquence** d'un
> impayé, la garantie suspendue, et elle passe par le contrat. Publier
> tout ce qu'un traitement produit, c'est remplir le journal de bruit, et
> figer un langage que personne n'a demandé.
