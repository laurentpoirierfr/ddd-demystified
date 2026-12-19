---
title: "V.1.2 Ports et adaptateurs"
weight: 2
---

# V.1.2 Ports et adaptateurs

## Le port est écrit par le centre

Les cas d'usage ont besoin de lire et d'enregistrer des contrats. Ils ne
savent pas comment : ils déclarent une interface, le **port**, dans leur
propre paquet (`internal/app/ports.go`), avec les mots du domaine :

```go
// ContratRepository range les contrats.
type ContratRepository interface {
	Creer(ctx context.Context, c *contrat.Contrat) error
	Lire(ctx context.Context, n contrat.Numero) (*contrat.Contrat, error)
	Lister(ctx context.Context, f Filtre) ([]*contrat.Contrat, error)
	// Enregistrer écrit le contrat modifié, si la base contient encore la
	// version lue (c.Version()), et l'incrémente ; sinon ErrConflit.
	Enregistrer(ctx context.Context, c *contrat.Contrat) error
}
```

Trois choix se lisent dans ces quelques lignes :

- **Le port parle d'agrégats**, pas de lignes : `Lire` rend un
  `*contrat.Contrat` entier, garanties comprises, invariants vérifiés. Il
  n'y a pas de `LireGaranties` ni de `MettreAJourPlafond` : un agrégat se
  lit et s'enregistre d'un bloc (chapitre IV.2).
- **Ses erreurs sont celles du métier** : `ErrIntrouvable`, `ErrConflit`,
  `ErrDejaExistant`, déclarées à côté du port. Un adaptateur traduit
  `pgx.ErrNoRows` ou une violation de clé primaire en ces erreurs ; aucun
  code SQL ne remonte jusqu'au cas d'usage.
- **C'est le centre qui l'écrit**, en Go idiomatique : l'interface est
  déclarée là où elle est utilisée, pas là où elle est implémentée. Le
  paquet `postgres` l'implémente sans la nommer.

Les autres ports suivent le même modèle : `Outbox` (« ces événements sont à
publier »), `Inbox` (« ce message est-il déjà traité ? »),
`CourrierRepository`, et `UnitOfWork`, qui fait de la transaction un port
comme un autre :

```go
// UnitOfWork exécute f dans une transaction : tout ce que f écrit est
// enregistré si f réussit, et rien sinon.
type UnitOfWork interface {
	Do(ctx context.Context, f func(ctx context.Context, r Repositories) error) error
}
```

## Ceux qui appellent, ceux qui sont appelés

Les adaptateurs se rangent en deux familles, de part et d'autre de
l'hexagone :

| | Adaptateurs **qui pilotent** | Adaptateurs **pilotés** |
|---|---|---|
| Qui appelle qui | ils appellent un cas d'usage | un cas d'usage les appelle, par un port |
| Dans le service | API HTTP (`httpapi`), consommateur de messages (`messaging`) | PostgreSQL (`postgres`), outbox (`messaging`), mémoire (`memory`) |
| Ce qu'ils traduisent | une requête ou un message en commande du domaine | un agrégat en lignes, un événement en message |
| Ce qu'ils voient du centre | le service (`ContratService`) | les types du domaine, qu'ils convertissent |

L'adaptateur PostgreSQL montre la frontière : sqlc génère des types
(`db.Contrat`, `db.Garantie`) calqués sur les tables, et l'adaptateur les
convertit en agrégat par `contrat.Reconstituer`, qui revérifie les
invariants. Aucun type `db.*` ne sort du paquet ; le chapitre V.2 détaille
cette traduction.

## Deux adaptateurs, une seule suite de contrat

Le service a deux implémentations de `UnitOfWork` : PostgreSQL, pour la
production, et une base en mémoire, pour les tests des cas d'usage et pour
démarrer sans rien installer. Le danger d'un double de test est de mentir :
un dépôt en mémoire qui accepte une écriture concurrente fait passer des
tests que PostgreSQL ferait échouer.

La parade est une **suite de contrat** : `internal/app/apptest` décrit, une
fois, ce que tout adaptateur doit garantir (créer puis relire, refuser un
doublon, annuler une transaction en échec, refuser une version périmée,
paginer), et chaque adaptateur la lance sur lui-même :

```go
// adapters/memory/memory_test.go
func TestContract(t *testing.T) {
	apptest.Run(t, func(*testing.T) app.UnitOfWork { return NewStore() })
}

// adapters/postgres/postgres_test.go
func TestContract(t *testing.T) {
	apptest.Run(t, func(t *testing.T) app.UnitOfWork { return newUnitOfWork(t, nil) })
}
```

Les deux passent les mêmes neuf cas ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== go test -run TestContract ./internal/adapters/memory
--- PASS: TestContract
    --- PASS: TestContract/CreerEtLire
    --- PASS: TestContract/LireAbsent
    --- PASS: TestContract/CreerEnDouble
    --- PASS: TestContract/Annulation
    --- PASS: TestContract/VerrouOptimiste
    --- PASS: TestContract/EnregistrerAbsent
    --- PASS: TestContract/Lister
    --- PASS: TestContract/Inbox
    --- PASS: TestContract/Courriers
PASS
durée : 400 ms environ (compilation et conteneur compris)
```

```text
== go test -run TestContract ./internal/adapters/postgres
…
    --- PASS: TestContract/VerrouOptimiste
…
PASS
durée : 6500 ms environ (compilation et conteneur compris)
```

Le cas `VerrouOptimiste` est celui qui compte le plus : deux lecteurs de la
même version modifient le contrat, le premier enregistre, le second reçoit
`ErrConflit`, et le contrat garde la modification du premier. En mémoire,
c'est une comparaison de versions ; dans PostgreSQL, un
`UPDATE … WHERE version = $n` qui ne touche aucune ligne (chapitre IV.3).
Deux mécanismes, un même comportement, prouvé par le même test.

L'écart de durée dit où placer chaque test : les cas d'usage et l'API se
testent sur l'adaptateur en mémoire, en millisecondes ; l'adaptateur
PostgreSQL se teste une fois, face à une vraie base démarrée par
Testcontainers, avec la suite de contrat et ses cas propres (migrations,
annulation sans outbox).
