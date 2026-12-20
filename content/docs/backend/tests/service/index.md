---
title: "V.7.2 Le service, sur deux adaptateurs"
weight: 2
---

# V.7.2 Le service, sur deux adaptateurs

## Ce que le service ajoute au domaine

Les scénarios de la page précédente testent le dossier seul. Le service des
sinistres (chapitres V.4 et V.5) y ajoute ce que le domaine ignore volontairement :

- la transaction, qui emporte le dossier, l'outbox, le journal et les
  échéances ensemble ;
- la numérotation des dossiers ;
- la boîte de réception, qui écarte un message livré deux fois ;
- l'échéancier, que le worker fait passer à intervalle régulier ;
- la politique de résiliation, qui revoit tous les dossiers d'un contrat.

Ces règles se testent elles aussi en *given-when-then*, avec un niveau de
plus. Les pas sont des appels au service et des messages reçus, les
attendus se lisent par le service. Le service ne dépend que de ses ports,
l'unité de travail du chapitre V.2. Les mêmes scénarios peuvent donc tourner
sur deux adaptateurs :

- l'**adaptateur en mémoire**, une map protégée par un verrou, qui copie
  l'état au début de la transaction et le garde si tout réussit ;
- l'**adaptateur PostgreSQL**, celui de la production, lancé par
  **Testcontainers** : un vrai serveur dans un conteneur, démarré par le
  test, avec une base neuve et migrée pour chaque test.

Le paquet `apptest` contient deux suites. `Run` est le **contrat des
ports** : ce que tout adaptateur doit tenir. `Service` contient les
**scénarios du service**. Chaque adaptateur les appelle avec sa propre
fabrique :

```go
// adapters/memory/memory_test.go
func TestService(t *testing.T) {
	apptest.Service(t, func(*testing.T) app.UnitOfWork { return NewStore() })
}

// adapters/postgres/postgres_test.go
func TestService(t *testing.T) {
	apptest.Service(t, func(t *testing.T) app.UnitOfWork {
		pool, err := postgres.Connect(context.Background(), testenv.PostgresURL(t), 4)
		...
		return postgres.NewUnitOfWork(pool, postgres.Sorties{
			Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, watermill.NopLogger{}) },
			Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, watermill.NopLogger{}) },
		})
	})
}
```

Un scénario du service se lit comme ceux du domaine :

```go
{nom: "une résiliation rétroactive revoit tous les dossiers du contrat",
	given: []etape{contratOuvert(), declaration(), expertiseDe(1000), declaration()},
	when:  resiliationAu(1, 3),
	then:  []constat{etatDe("S-000001", sinistre.AnnulationDemandee), etatDe("S-000002", sinistre.Refuse)}},
```

## La même suite, deux fois

La démonstration joue les deux suites sur chaque adaptateur
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)). En mémoire :

```text
--- PASS: TestContract (0.30s)
    --- PASS: TestContract/CreerEtLire (0.00s)
…
    --- PASS: TestContract/NumeroJamaisRendu (0.00s)
    --- PASS: TestContract/SinistreVerrouOptimiste (0.00s)
    --- PASS: TestContract/DeuxWorkersDeuxEcheances (0.30s)
--- PASS: TestService (0.00s)
…
ok    internal/adapters/memory  0.304s
```

Sur PostgreSQL :

```text
--- PASS: TestContract (5.87s)
    --- PASS: TestContract/CreerEtLire (5.12s)
    --- PASS: TestContract/LireAbsent (0.09s)
…
--- PASS: TestService (0.71s)
    --- PASS: TestService/un_contrat_inconnu_:_la_déclaration_est_refusée (0.10s)
…
ok    internal/adapters/postgres  8.256s
```

Le premier test PostgreSQL paie le démarrage du conteneur, environ 5 s. Il
est partagé par tout le paquet. Chaque test suivant coûte environ 0,1 s :
`CREATE DATABASE`, les migrations du chapitre V.2, puis le test lui-même.
En mémoire, tout tient en 0,3 s, et ces 0,3 s sont une attente voulue,
expliquée plus bas.

Pourquoi garder les deux, si PostgreSQL passe ? Parce qu'ils ne servent pas
au même moment. L'adaptateur en mémoire fait tourner les scénarios du
service en une fraction de seconde, à chaque sauvegarde du fichier, sans
Docker. PostgreSQL vérifie ce que la mémoire ne peut que simuler : les
contraintes, les verrous, les requêtes générées par sqlc, les migrations.
Le contrat des ports assure que les deux disent la même chose.

## Un faux trop généreux

Le contrat des ports a gagné trois tests dans ce chapitre. L'un d'eux,
`NumeroJamaisRendu`, réserve un numéro de dossier dans une transaction, puis
l'annule :

```go
// Le port promet des numéros uniques, pas des numéros sans trou : un
// numéro réservé dans une transaction annulée n'est jamais rendu, comme
// avec une séquence PostgreSQL.
```

PostgreSQL tient cette promesse sans effort. Une séquence n'est pas
transactionnelle : `nextval` ne revient jamais en arrière, même si la
transaction est annulée.

L'adaptateur en mémoire, lui, ne la tenait pas. Jusqu'à ce chapitre, son
compteur vivait dans la copie de l'état. Il revenait donc en arrière avec la
transaction, et le numéro réservé était attribué de nouveau au dossier
suivant. La démonstration remet cette ancienne version, sous une forme
équivalente, par `-overlay` :

```text
== L'ancienne numérotation en mémoire : le numéro revient avec l'annulation
   -	tx := &txState{s.state.clone(), &s.numero}
   +	n := s.numero
   +	tx := &txState{s.state.clone(), &n}
   -	s.state = tx.state
   +	s.state, s.numero = tx.state, n
```

```text
    --- FAIL: TestContract/NumeroJamaisRendu (0.00s)
…
    --- FAIL: TestService/un_numéro_réservé_par_une_déclaration_refusée_n'est_pas_réattribué (0.00s)
…
S-000001 réservé par une transaction annulée, puis attribué de nouveau
then  le dossier reçoit le numéro S-000002   ✗ obtenu : S-000001
```

Le cas est concret. Une déclaration datée du futur est refusée par le
domaine, après que le service a réservé son numéro. En production, la
déclaration suivante reçoit S-000002. Avec l'ancien faux, elle recevait
S-000001. Un test écrit contre la mémoire pouvait donc compter sur une
numérotation sans trou, que la production ne garantit pas. Il serait passé
chaque jour sur le poste de la développeuse, et aurait échoué contre la
vraie base, ou pire, n'aurait jamais été joué contre elle.

C'est le risque de tout **faux** (*fake*) : promettre plus que la vraie
implémentation. Le remède a deux parties. D'abord, écrire dans le contrat
ce que le port promet, et seulement cela : des numéros uniques, pas des
numéros sans trou. Ensuite, jouer le contrat sur les deux adaptateurs. Le
faux a été corrigé : son compteur vit désormais hors des transactions,
comme une séquence.

## Ce que la mémoire ne peut pas montrer

Le test `DeuxWorkersDeuxEcheances` lance deux workers qui cherchent en même
temps la prochaine échéance due (chapitre V.5). Le premier réserve la
sienne et garde sa transaction ouverte 300 ms. Le second doit en trouver
une autre. Les deux adaptateurs passent, mais pas de la même façon :

```text
== Adaptateur en mémoire
      B a trouvé son échéance pendant que A tenait la sienne : false
```

```text
== PostgreSQL (Testcontainers, une base neuve par test)
      B a trouvé son échéance pendant que A tenait la sienne : true
```

En mémoire, les transactions passent l'une après l'autre : le second worker
attend que le premier ait fini. C'est correct, mais il n'y a aucune
concurrence. Sur PostgreSQL, `FOR UPDATE SKIP LOCKED` laisse le second
worker passer l'échéance verrouillée et prendre la suivante, pendant que le
premier tient la sienne. Seul le vrai adaptateur montre que deux workers
avancent vraiment ensemble. Les 300 ms d'attente expliquent aussi la durée
du contrat en mémoire.

> [!TIP]
> Un test d'adaptateur contre une base simulée (SQLite à la place de
> PostgreSQL, un pilote factice) ne prouve pas grand-chose : `SKIP LOCKED`,
> les séquences et le `jsonb` n'y sont pas, ou pas pareils. Testcontainers
> démarre la même image que la production, pour environ 5 s par paquet.
> C'est le bon prix pour les tests d'adaptateurs, et c'est trop cher pour
> les règles du domaine, qui n'ont pas besoin de base.
