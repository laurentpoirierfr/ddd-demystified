---
title: "VI.3.2 Le langage publié"
weight: 2
---

# VI.3.2 Le langage publié

## Qui décide des mots

La [carte des contextes](../../../decouper/carte/compagnie/) (chapitre III.3) a fixé la relation entre Sinistres
et l'espace assuré : Sinistres est en amont, et publie son langage ;
l'espace assuré est en aval, **conformiste**. Il ne traduit pas les états
d'un dossier dans un modèle à lui, il reprend ceux de Sinistres tels quels.
C'est le bon choix pour un écran qui ne décide de rien : les huit états du
cycle de vie d'un sinistre (chapitres V.4 et V.5) sont exactement ce que Mme Martin
doit voir.

Être conformiste ne veut pas dire recopier en silence. Le langage publié a
une adresse, le contrat OpenAPI de Sinistres, et le BFF peut le **vérifier**
au lieu de le croire. Encore faut-il qu'il y soit : au début de ce chapitre,
Sinistres publiait ses états, mais pas ses natures. Son contrat disait
`nature: string`, et chaque client tenait sa propre liste. Une ligne dans
l'adaptateur HTTP de Sinistres l'a corrigé :

```go
Nature     string            `json:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle"`
```

## Le BFF vérifie ses mots

`TestLangagePublie`, dans le BFF, lit le contrat de Sinistres (le fichier
versionné du dépôt, pas un service en marche) et compare les listes,
champ par champ, avec celles de son propre contrat :

```go
for _, c := range []struct{ ici, champ, la string }{
	{"Sinistre", "etat", "SinistreCorps"},
	{"Sinistre", "nature", "SinistreCorps"},
	{"Declaration", "nature", "DeclarerEntreeBody"},
} {
	chez := sin.Components.Schemas[c.la].Properties[c.champ].Enum
	if len(chez) == 0 || !slices.Equal(enum(c.ici, c.champ), chez) {
		t.Errorf("%s.%s : %v ici, %v chez Sinistres (%s)", c.ici, c.champ, enum(c.ici, c.champ), chez, c.la)
	}
}
```

Une liste vide chez Sinistres est une erreur, pas une absence de
contrainte : c'est ce que montre la première démonstration, qui retire
l'`enum` des natures, comme avant ce chapitre ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== Sinistres publie la nature d'un dossier sans en donner la liste (comme avant ce chapitre)
  --- FAIL: TestLangagePublie
  compose_test.go:231: Sinistre.nature : [incendie degat-des-eaux vol bris-de-glace catastrophe-naturelle] ici, [] chez Sinistres (SinistreCorps)
```

Ce test est un **test de contrat côté consommateur**, dans sa forme la plus
simple : le consommateur lit ce que le fournisseur publie, et vérifie qu'il
en dépend correctement. Le dépôt unique du livre le rend facile ; avec deux
dépôts, le contrat de Sinistres serait une dépendance versionnée du BFF, ou
un artefact publié par sa chaîne d'intégration, et le test serait le même.

## Un état de plus

Un jour, l'équipe Sinistres ajoute un état : l'assuré peut contester
l'expertise, et son dossier passe `en_contestation`. Le changement est
compatible pour Sinistres (il ajoute une valeur), mais pas pour ses
clients, qui doivent savoir la dire. Le BFF n'a rien changé ; son test le
voit au prochain passage :

```text
== Sinistres ajoute un état : en_contestation (l'assuré conteste l'expertise)
  Sinistres : make openapi
  le BFF, sans rien changer :
    --- FAIL: TestLangagePublie
    compose_test.go:231: Sinistre.etat : [en_expertise reglement_demande coordonnees_a_rectifier regle sans_indemnite refuse annulation_demandee a_recouvrer] ici, [en_expertise reglement_demande coordonnees_a_rectifier regle sans_indemnite refuse annulation_demandee a_recouvrer en_contestation] chez Sinistres (SinistreCorps)
```

Le BFF reprend l'état dans son `enum`, régénère son contrat et les types de
l'application. Son test passe ; c'est l'écran, maintenant, qui ne compile
plus :

```text
== Le BFF reprend l'état dans son contrat
  make openapi
    ok  	github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/compose
  make web-types
  tsc, sur l'application :
    src/api.ts(82,14): error TS2741: Property 'en_contestation' is missing …
```

## Chaque mot a son explication

L'erreur vient de la table des états, dans `api.ts`. Elle est typée
`Record<Etat, …>` : un objet qui doit avoir une entrée pour **chaque** état
du contrat, ni plus ni moins. Et chaque entrée porte deux textes, le mot et
ce qu'il veut dire pour l'assuré :

```ts
export const etats: Record<Etat, { mot: string; explication: string }> = {
  en_expertise: { mot: 'en expertise', explication: 'Un expert va chiffrer les dommages.' },
  reglement_demande: { mot: 'règlement demandé', explication: "L'indemnité est chiffrée ; le virement est en cours." },
  coordonnees_a_rectifier: {
    mot: 'coordonnées à rectifier',
    explication: 'Votre banque a refusé le virement : il nous faut un autre IBAN.',
  },
  regle: { mot: 'réglé', explication: "L'indemnité vous a été versée." },
  …
}
```

```text
== Ce que l'écran sait dire
  natures : 5
  états, avec un mot et une explication chacun : 8
```

Le compilateur ne peut pas écrire l'explication de `en_contestation` ; il
empêche de livrer un écran qui ne l'a pas. Le travail qu'il impose est le
bon : quelqu'un doit se demander ce que l'état veut dire pour Mme Martin, et
c'est une question de métier, à poser à ceux qui ont nommé l'état. Dans la
liste de ses sinistres, l'écran affiche le motif de Sinistres quand il y en
a un (un refus), et cette explication sinon.

La même règle vaut pour les natures (`Record<Nature, string>`), et la liste
des natures que propose le formulaire en est tirée : la copie du chapitre
VI.2 a disparu.

## Le compilateur ne règle pas l'ordre des déploiements

Le compilateur garde la **construction** de l'application. Il ne garde pas
la production, où Sinistres peut être déployé avec son nouvel état avant
que le BFF et l'application ne le soient. Le BFF ne valide pas les réponses
qu'il relaie : un dossier `en_contestation` arrive jusqu'à l'écran, qui ne
connaît pas encore le mot. Une table indexée sans précaution rendrait
`undefined`, et la page entière tomberait pour un seul dossier. L'écran lit
donc la table par une fonction qui tolère l'inconnu :

```ts
export const etat = (code: string) => etats[code as Etat] ?? { mot: code.replaceAll('_', ' '), explication: '' }
```

L'assuré lit « en contestation », sans explication, le temps que l'écran
rattrape Sinistres. C'est le principe du lecteur tolérant, et il vient en
plus des tests, pas à leur place : les tests disent qu'il y a du travail,
la tolérance évite que la production le paie en attendant. Un fournisseur
soigneux fait sa part en annonçant un nouvel état avant de l'émettre :
publié dans le contrat d'abord, utilisé par le domaine ensuite.
