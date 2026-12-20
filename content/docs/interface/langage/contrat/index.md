---
title: "VI.3.1 Un contrat, de bout en bout"
weight: 1
---

# VI.3.1 Un contrat, de bout en bout

## Trois copies du langage

Au chapitre VI.2, l'application déclarait ses types à la main, dans
`api.ts` :

```ts
export type Sinistre = {
  numero: string
  nature: string
  survenu_le: string
  etat: string
  motif?: string
  indemnite_centimes: number
  depuis: string
}
```

Ce type est une **copie** de la réponse du BFF, qui est elle-même une
traduction de la réponse de Sinistres (chapitre VI.1). La copie est juste le
jour où on l'écrit. Le lendemain, rien ne la relie à l'original : `nature`
et `etat` sont des `string`, qui acceptent n'importe quel mot ; un champ
renommé dans le BFF ne change rien au type TypeScript, qui continue de
promettre l'ancien nom. Le compilateur, qui est là pour ce genre d'erreur,
ne peut rien vérifier : on lui a décrit le monde de mémoire.

Le chapitre V.3 a réglé ce problème côté serveur : l'API de Contrats est
écrite en Go, et son contrat OpenAPI en est **produit**, pas écrit à côté
([V.3.2](../../../backend/api/openapi/)). Ce chapitre prolonge la même idée jusqu'à l'écran.

## Le contrat de l'espace assuré

Le BFF n'avait pas de contrat : sa composition était écrite avec
`net/http`, et ses réponses étaient des `struct` encodées en JSON. Elle est
désormais déclarée avec Huma, comme les API de la partie V. Chaque champ dit
ce qu'il est, dans ses tags :

```go
type Sinistre struct {
	Numero    string    `json:"numero" example:"S-000001"`
	Nature    string    `json:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle"`
	Survenu   string    `json:"survenu_le" format:"date"`
	Etat      string    `json:"etat" enum:"en_expertise,reglement_demande,coordonnees_a_rectifier,regle,sans_indemnite,refuse,annulation_demandee,a_recouvrer"`
	Motif     string    `json:"motif,omitempty" doc:"Pourquoi le dossier est refusé, dans les mots de Sinistres"`
	Indemnite int64     `json:"indemnite_centimes"`
	Depuis    time.Time `json:"depuis" doc:"Date de la dernière étape"`
}
```

Deux cibles du `Makefile` font le reste :

```make
## openapi : régénère le contrat de l'espace assuré, api/openapi.yaml, à partir du code (internal/compose)
openapi:
	UPDATE_OPENAPI=1 go test -count=1 -run TestOpenAPISpec ./internal/compose

## web-types : régénère les types TypeScript de l'application (frontend/src/generated/espace.ts) à partir de api/openapi.yaml
web-types:
	$(NODE) --volume "$(CURDIR)/api:/api:ro" $(NODE_IMAGE) npx --yes openapi-typescript@7.13.0 /api/openapi.yaml -o src/generated/espace.ts
```

Le contrat et les types générés sont versionnés : ils se lisent en revue de
code, à côté du changement qui les produit. Le schéma montre la chaîne
entière, avec ses trois gardes ; ce chapitre les fait jouer l'une après
l'autre.

![La chaîne du langage, de Sinistres à l'écran](chaine.svg)

Ce que produit la chaîne ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== La chaîne : le code du BFF → api/openapi.yaml → frontend/src/generated/espace.ts
  api/openapi.yaml                   298 lignes, schémas : Contrat Declaration ErrorDetail ErrorModel Espace Franchise Garantie Sinistre
  frontend/src/generated/espace.ts   245 lignes, générées par openapi-typescript
  types écrits à la main dans api.ts : 0
```

`api.ts` ne déclare plus de type, il **nomme** ceux du contrat :

```ts
import type { components } from './generated/espace'

type Schemas = components['schemas']
export type Espace = Schemas['Espace']
export type Sinistre = Schemas['Sinistre']
export type Declaration = Schemas['Declaration']
// Le langage publié par Sinistres, repris par le contrat de l'espace assuré.
export type Nature = Declaration['nature']
export type Etat = Sinistre['etat']
```

Et `etat` n'est plus une `string` : c'est l'union des huit états d'un
dossier, telle qu'openapi-typescript la tire de l'`enum` du contrat.

```ts
etat: "en_expertise" | "reglement_demande" | "coordonnees_a_rectifier" | "regle" | "sans_indemnite" | "refuse" | "annulation_demandee" | "a_recouvrer";
```

> [!NOTE]
> **Null n'est pas vide.** Par défaut, Huma déclare tout tableau Go
> « tableau ou `null` », puisqu'une tranche nil s'encode `null`. Pour
> l'application, ce serait un test de plus sur chaque liste. Le BFF désactive
> ce défaut (`huma.DefaultArrayNullable = false`), garantit qu'il n'envoie
> jamais de tableau nil, et ne garde `nullable` qu'aux endroits où `null` a
> un sens : `sinistres` vaut `null` quand Sinistres n'a pas répondu, ce qui
> n'est pas « aucun sinistre » (chapitre VI.1). Le type généré dit la même
> chose, `Sinistre[] | null`, et l'écran ne peut pas oublier le cas.

## Un champ renommé, jusqu'à l'écran

La démonstration refait le geste du chapitre V.3, un cran plus loin : dans
une copie jetable du dépôt, le BFF renomme `indemnite_centimes` en
`indemnite`. Le code Go compile ; le test du contrat l'arrête d'abord :

```text
== Le BFF renomme indemnite_centimes en indemnite
  go test ./internal/compose :
    --- FAIL: TestOpenAPISpec
    compose_test.go:193: api/openapi.yaml n'est plus à jour : lancer make openapi
```

Le développeur régénère le contrat, puis les types, comme le test le lui
demande. C'est alors le compilateur TypeScript qui prend le relais, et il
nomme la ligne exacte de l'écran qui lit encore l'ancien nom :

```text
  make openapi : le contrat suit le code
  make web-types : les types suivent le contrat
  tsc, sur l'application :
    src/espace/Sinistres.tsx(39,44): error TS2339: Property 'indemnite_centimes' does not exist …
```

Avec les types écrits à la main du chapitre VI.2, rien de cela n'arrive. La
compilation passe, et l'écran reçoit un objet qui n'a plus le champ qu'il
lit ; `undefined / 100` donne `NaN` :

```text
== Avec des types écrits à la main, la compilation passe, et l'écran affiche :
  indemnité : NaN €
```

C'est l'erreur la plus coûteuse de toutes : aucun test ne casse, aucune
erreur dans la console, et c'est Mme Martin qui la découvre.

## Ce que la chaîne ne fait pas

La chaîne transmet une **forme** : des noms de champs, des types, des listes
de valeurs. Elle ne transmet pas le sens. Que `regle` veuille dire « l'indemnité
vous a été versée » reste à écrire, par quelqu'un qui connaît le métier ;
la page suivante montre comment le compilateur oblige à l'écrire, sans
l'écrire à sa place.

Elle ne décide pas non plus de la compatibilité. Le renommage ci-dessus est
un changement cassant (V.3.2) : la chaîne le rend visible dans la revue, à
trois endroits, mais c'est l'équipe qui choisit entre le refuser, le faire
en deux temps, ou servir une nouvelle version. Ici, le BFF et l'application
sont livrés ensemble, dans le même binaire : un changement cassant entre
eux se corrige dans le même commit. Entre Sinistres et le BFF, qui ne sont
pas livrés ensemble, la règle est plus stricte ; c'est l'objet de la page
suivante.
