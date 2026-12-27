---
title: "V.3.2 Le contrat OpenAPI"
weight: 2
---

# V.3.2 Le contrat OpenAPI

## Écrit en Go, publié en OpenAPI

Une API consommée par d'autres équipes a besoin d'un **contrat** lisible
hors du code : OpenAPI. Il y a deux façons de l'obtenir : l'écrire à la
main et générer le code, ou écrire le code et générer le contrat. Le
service choisit la seconde, avec Huma : chaque route est une fonction Go
dont l'entrée et la sortie sont des types, et Huma en déduit le schéma
OpenAPI 3.1. Les contraintes s'écrivent en étiquettes :

```go
type ModifierPlafondEntree struct {
	NumeroEntree
	Condition
	Nature string `path:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle"`
	Body   struct {
		PlafondCentimes int64 `json:"plafond_centimes" minimum:"0" example:"500000"`
	}
}

type Condition struct {
	IfMatch string `header:"If-Match" doc:"ETag lu avant la demande ; 412 si le contrat a changé depuis" example:"\"3\""`
}
```

Huma valide chaque requête contre ce schéma avant d'appeler le
gestionnaire : un numéro hors format, une nature inconnue ou un plafond
négatif sont refusés sans atteindre le domaine. Les types communs
(`NumeroEntree`, `Condition`) s'intègrent dans chaque commande, et le
contrat les décrit une fois.

Le contrat est servi par l'API (`/openapi.json`, et une documentation
interactive sur `/docs`), et **versionné** dans le dépôt,
`api/openapi.yaml`, pour se lire en revue de code ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== le contrat versionné : api/openapi.yaml
lignes      : 973
opérations  : 11
schémas     : 25
```

Le service a grandi depuis ce chapitre : les trois opérations de plus sont
la suspension, la remise en vigueur et la couverture à une date, ajoutées
au chapitre [V.8](../../avenants/couverture/).

Un test régénère le contrat à partir du code et le compare au fichier
versionné ; il échoue s'ils diffèrent, et `make openapi` met le fichier à
jour.

```text
== le code et le contrat versionné concordent
--- PASS: TestOpenAPISpec
```

## Un champ renommé

La démonstration fait ce qu'un développeur fait un jour sans y penser :
elle renomme `plafond_centimes` en `plafond`, dans la commande
`modifier-plafond`, parce que le nom lui paraît lourd. Le code compile, et
le test du contrat refuse aussitôt :

```text
== renommer plafond_centimes en plafond, dans la commande modifier-plafond
--- FAIL: TestOpenAPISpec
api_test.go:259: api/openapi.yaml n'est plus à jour : lancer make openapi (<nil>)
```

Régénéré, le contrat montre exactement ce qui change pour les clients :

```text
== ce que le contrat régénéré change
-        plafond_centimes:
+        plafond:
-        - plafond_centimes
+        - plafond
```

Quatre lignes, dans la revue de code, à côté du changement Go : le
relecteur voit que le contrat d'API change, et peut demander qui l'utilise.
Sans le fichier versionné, le changement aurait été invisible jusqu'à la
production. Car un client écrit pour l'ancien contrat ne passe plus :

```text
== un client écrit pour l'ancien contrat
api_test.go:154: PUT /v1/contrats/H-1042/garanties/degat-des-eaux/plafond : 422
  location:body message:expected required property plafond to be present
  location:body.plafond_centimes message:unexpected property
```

Le schéma est strict (`additionalProperties: false`) : un champ inconnu
est refusé, pas ignoré. C'est un choix : un client qui se trompe de nom
l'apprend tout de suite, au lieu de voir son plafond ignoré en silence.

## Faire évoluer le contrat

Un contrat publié se fait évoluer comme un schéma de base (chapitre V.2) :
on ajoute, on ne casse pas.

| Changement | Compatible ? | Comment |
|---|---|---|
| Ajouter un champ à une réponse | oui | les clients ignorent ce qu'ils ne connaissent pas |
| Ajouter un champ facultatif à une requête | oui | sa valeur par défaut garde l'ancien comportement |
| Ajouter une commande | oui | une nouvelle route |
| Renommer, retirer, rendre obligatoire | non | une nouvelle version (`/v2/…`), servie à côté de l'ancienne le temps que les clients migrent |

`APIVersion`, dans `api.go`, est la version du contrat et non celle du
binaire : elle ne change qu'avec lui. Des outils comme oasdiff comparent
deux versions d'un contrat OpenAPI et classent les changements en
compatibles ou cassants ; branchés sur la revue, ils rendent la règle
automatique.

## Deux validations, une seule vérité

Le schéma ne remplace pas le domaine. Il refuse ce qui est mal formé (un
montant négatif, un numéro qui n'a pas la forme `H-1234`) ; il laisse
passer une adresse faite d'espaces, que le domaine refuse. Il ne sait rien
des règles du contrat : un plafond de 9 900 € pour un bien de 3 000 € est
bien formé. Les contraintes du schéma documentent le contrat et refusent
tôt ; le domaine reste la source de vérité, et valide à nouveau. Le chapitre
suivant montre ce que voit le client dans les deux cas.
