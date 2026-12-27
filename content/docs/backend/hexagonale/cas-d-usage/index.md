---
title: "V.1.3 Un cas d'usage de bout en bout"
weight: 3
---

# V.1.3 Un cas d'usage de bout en bout

## Porter le plafond à 5 000 €

Mme Martin demande de porter son plafond dégât des eaux à 5 000 €. La
conseillère valide dans l'écran ; l'API reçoit :

```http
PUT /v1/contrats/H-1042/garanties/degat-des-eaux/plafond
If-Match: "1"
Content-Type: application/json

{"plafond_centimes": 500000}
```

La demande traverse les trois cercles, et chacun ne fait que sa part.

| Couche | Ce qu'elle fait | Ce qu'elle ne fait pas |
|---|---|---|
| Adaptateur HTTP | valide la forme (numéro, nature connue, montant positif), convertit en `valeur.Montant`, lit `If-Match`, traduit l'erreur en statut HTTP | décider si 5 000 € est permis |
| Cas d'usage | ouvre la transaction, lit le contrat, vérifie la version attendue, passe la commande, enregistre le contrat et ses événements | connaître une règle du contrat |
| Domaine | applique la commande à une copie, vérifie les invariants (plafond ≤ valeur du bien), produit `PlafondModifie` | savoir qu'il y a une base, une API, une messagerie |

## Lire, décider, enregistrer, publier

Tous les cas d'usage qui modifient un contrat suivent le même chemin, écrit
une seule fois dans `ContratService.tenter`, que `Modifier` appelle :

```go
return s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
	c, err := r.Contrats.Lire(ctx, n)
	if err != nil {
		return err
	}
	if attendue != nil && *attendue != c.Version() {
		return fmt.Errorf("version %d attendue, contrat en version %d : %w", *attendue, c.Version(), ErrVersionPerimee)
	}
	if err := cmd(c, s.maintenant()); err != nil {
		return err
	}
	if err := r.Contrats.Enregistrer(ctx, c); err != nil {
		return err
	}
	return r.Outbox.Add(ctx, c.RetirerEvenements()...)
})
```

Quatre propriétés tiennent dans ces lignes :

- **Un agrégat par transaction** : le cas d'usage lit un contrat, le
  modifie, l'enregistre. Il ne touche à aucun autre agrégat ; s'il le
  fallait, ce serait le travail d'une politique réagissant à un événement
  (chapitre IV.5).
- **L'événement part avec la donnée** : `Enregistrer` et `Outbox.Add` sont
  dans la même transaction. Si l'une échoue, rien n'est écrit, ni le
  plafond ni l'annonce ; c'est l'outbox, que le chapitre
  [V.4](../../integration/publier/) détaille.
- **La décision reste au domaine** : la commande est une fonction du
  langage du métier, `app.ModifierPlafond(nature, plafond)`, qui appelle
  `c.ModifierPlafond`. Le service ne sait pas pourquoi elle peut échouer.
- **L'horloge est une dépendance** : `s.maintenant` est passé au
  constructeur ; les tests la fixent, et la date de modification
  enregistrée ne dépend pas de l'heure du test.

L'adaptateur HTTP, lui, est presque vide. Chaque commande y tient en une
traduction :

```go
func (h handlers) modifierPlafond(ctx context.Context, in *ModifierPlafondEntree) (*ContratSortie, error) {
	return h.modifier(ctx, in.NumeroEntree, in.Condition,
		app.ModifierPlafond(contrat.Nature(in.Nature), montant(in.Body.PlafondCentimes)))
}
```

Et les erreurs du centre redeviennent des statuts : 422 pour une demande
mal formée, 409 pour une règle du contrat qui refuse, 412 pour une version
dépassée, 404 pour un contrat inconnu. Le chapitre V.3 revient sur ce
choix.

## Assembler : le rôle de cmd

Rien, dans le centre, ne choisit PostgreSQL ou le broker. C'est `cmd/api` qui
assemble les pièces, en quelques lignes :

```go
uow := postgres.NewUnitOfWork(pool, func(tx pgx.Tx) app.Outbox { return messaging.NewOutbox(tx, wmLogger) })
contrats := app.NewContratService(uow, time.Now)
…
httpapi.New(mux, contrats, log)
```

`cmd/worker` fait de même avec le consommateur de messages et le
`CourrierService`. Changer de broker serait un autre adaptateur de
messagerie, branché ici ; changer de base serait un nouvel adaptateur et une
ligne à modifier ici. Le domaine et les cas d'usage n'en sauraient rien.

## Tester sans base ni broker

Parce que le centre ne dépend que de ses ports, le domaine, les cas d'usage
et l'API entière se testent sur l'adaptateur en mémoire : souscription,
règles, commandes, `If-Match`, pagination, erreurs internes masquées, et
conformité du contrat OpenAPI versionné ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
--- PASS: TestUnRefusNeModifieRienEtNeProduitRien
--- PASS: TestChaqueCommandeProduitSonEvenement
--- PASS: TestModifier
--- PASS: TestCourrierIdempotent
--- PASS: TestRegle
--- PASS: TestCommandes
--- PASS: TestIfMatch
--- PASS: TestConflitEtErreurInterne
--- PASS: TestOpenAPISpec
durée totale : moins de 1 s, compilation comprise
```

Trente tests en moins d'une seconde : c'est ce qui permet de les lancer à
chaque enregistrement de fichier. Les tests face à PostgreSQL et au
broker, et les tests de bout en bout qui lancent les vrais binaires,
existent aussi (`make test`, `make e2e`) ; ils prouvent les adaptateurs, pas
les règles. Le chapitre V.7 organise cette pyramide.

## Partir d'un squelette

Le service n'a pas été écrit de zéro. Le squelette `go-api-skeleton`
fournissait l'hexagone vide et toute l'infrastructure : configuration,
journaux, traces OpenTelemetry, sondes, outbox et relais, consommateur
idempotent avec file des messages morts, Testcontainers, Dockerfile. Le
travail propre au domaine a consisté à remplacer son exemple (des
commandes de boutique) par le contexte Contrats : le domaine, les cas
d'usage, les ports, la migration et les requêtes SQL, les routes et les
formats d'événements. Le squelette garde ses tests ; ils sont passés au
vocabulaire des contrats, et tous passent, face aux deux brokers.

Les opérations de l'API sont les commandes du métier, pas des verbes CRUD
sur des tables ([`resultats.txt`](resultats.txt)) :

```text
== les opérations du contrat OpenAPI (api/openapi.yaml)
  lister-contrats
  souscrire
  lire-contrat
  changer-de-bien
  lire-couverture
  ajouter-garantie
  retirer-garantie
  modifier-plafond
  remettre-en-vigueur
  resilier
  suspendre
  etablir-devis
  lire-devis
  expliquer-devis
  lister-grilles
  corriger-grille
```

La liste a grandi avec le service : la suspension et la remise en vigueur,
la couverture lue par Sinistres ([chapitre V.8](../../avenants/)), le devis
et les grilles du tarif ([chapitre V.9](../../tarif/)). Chaque ajout est
encore un geste du métier, jamais une modification libre de champs.

## Ce qu'il faut retenir du chapitre

- **Le domaine au centre ne dépend de rien** : ni HTTP, ni SQL, ni
  messagerie ; le domaine et les cas d'usage n'importent aucune
  bibliothèque tierce.
- **La règle de dépendance est un test** : un domaine qui importe `pgx` est
  refusé avec la règle enfreinte, pas découvert six mois plus tard.
- **Le port est écrit par le centre, dans sa langue** : des agrégats
  entiers, des erreurs du métier, la transaction comme une interface.
- **Une suite de contrat empêche le double de test de mentir** : les mêmes
  neuf cas passent en mémoire et sur PostgreSQL, verrou optimiste compris.
- **Un cas d'usage lit, fait décider le domaine, enregistre et publie dans
  une transaction** ; l'adaptateur traduit, `cmd` assemble, et les règles
  se testent en moins d'une seconde.
