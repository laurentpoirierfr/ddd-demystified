---
title: "VIII.7.1 Une nouvelle garantie"
weight: 1
---

# VIII.7.1 Une nouvelle garantie

## Une valeur de plus

Dans le domaine, l'ajout est petit. La nature `dommages-electriques`
rejoint les cinq autres, avec deux règles : elle étend une garantie
incendie, et la vétusté d'une garantie reste entre 0 et 80 %.

```go
// DommagesElectriques : les appareils abîmés par une surtension ou la
// foudre. Ajoutée au chapitre VIII.7 ; elle étend la garantie incendie.
DommagesElectriques Nature = "dommages-electriques"

ErrIncendieRequis    = regle("incendie-requis", "la garantie dommages électriques étend une garantie incendie")
ErrVetusteHorsBornes = regle("vetuste-hors-bornes", "la vétusté va de 0 à 80 %")
```

Mais la nature est un mot du **langage publié** (chapitre III.3) : elle
voyage dans les événements de Contrats, et d'autres la lisent. Où le
système garde-t-il la liste des natures ? Une recherche dans les exemples
en trouve six :

| Où | Rôle de la liste |
|---|---|
| Contrats, le domaine (`Natures`) | ce que l'assureur vend |
| Contrats, l'API (`enum` de Huma) | ce que la souscription accepte |
| Sinistres, l'API de déclaration (`enum`) | ce qu'un assuré peut déclarer |
| Sinistres, la couverture | aucune liste : une chaîne recopiée de l'événement |
| Le BFF, le contrat de l'espace assuré | ce que l'écran peut envoyer |
| L'écran (`Record<Nature, string>`) | comment l'assuré lit chaque nature |

La couverture de Sinistres est un **lecteur tolérant** : elle garde la
nature telle que Contrats l'a publiée, sans la vérifier. Une nature
nouvelle y passe sans changement de code. Les cinq autres listes la
refusent tant qu'on ne la leur a pas apprise, et c'est voulu : une API
publie ce qu'elle accepte, et refuser tôt évite qu'une valeur inconnue
traverse le système.

L'écran le rappelle à la compilation. Ses types viennent du contrat
OpenAPI du BFF ; dès que la nature y entre, le dictionnaire des libellés
est incomplet, et TypeScript refuse :

```log
src/api.ts(96,7): error TS2741: Property '"dommages-electriques"' is missing in type '{ incendie: string; 'degat-des-eaux': string; vol: string; 'bris-de-glace': string; 'catastrophe-naturelle': string; }' but required in type 'Record<"bris-de-glace" | "catastrophe-naturelle" | "degat-des-eaux" | "dommages-electriques" | "incendie" | "vol", string>'.
```

La garantie s'affiche donc avec son libellé dès son premier jour, et non
sous son code.

## Ce que répond la version 1.0.0

La démonstration, [`demo.sh`](demo.sh), part du système en version 1.0.0
et essaie la nouvelle garantie :

```text
== Avant : la version 1.0.0 partout
  versions                           : Contrats 1.0.0, Sinistres 1.0.0, schéma de Contrats 3
  souscrire, avec la garantie        : 422
    body.garanties[2].nature : valeur hors de la liste "incendie, degat-des-eaux, vol, bris-de-glace, catastrophe-naturelle"
    body.garanties[2].vetuste_pourcent : unexpected property
  souscrire, sans elle               : 201 (H-18959206)
  Sinistres connaît le contrat       : oui
  déclarer des dommages électriques  : 422
    body.nature : valeur hors de la liste "incendie, degat-des-eaux, vol, bris-de-glace, catastrophe-naturelle"
```

Deux refus nets, et un troisième qu'on attendait moins : le champ
`vetuste_pourcent` est rejeté comme **propriété inattendue**. Huma décrit
chaque corps de requête avec `additionalProperties: false` : un champ
inconnu n'est pas ignoré, il est refusé. C'est une protection (une faute
de frappe dans un nom de champ ne passe pas en silence), mais elle compte
au déploiement : un ancien pod refuse ce qu'un client à jour lui envoie.

## Le lecteur d'abord

Dans quel ordre déployer ? Si Contrats passait le premier, l'assureur
vendrait une garantie que Sinistres refuse de déclarer : Mme Martin
paierait une couverture qu'elle ne peut pas utiliser. Le lecteur passe
donc d'abord. Sinistres 1.1.0 accepte la déclaration, et c'est le domaine
qui juge :

```text
== Sinistres d'abord
  versions                           : Contrats 1.0.0, Sinistres 1.1.0, schéma de Contrats 3
  déclarer, sur ce même contrat      : 201, refuse : dommages-electriques : garantie non souscrite
```

Le refus a changé de nature. Ce n'est plus l'API qui ne connaît pas le
mot, c'est la couverture qui ne contient pas la garantie : un dossier est
ouvert, puis refusé avec son motif, comme pour toute garantie non
souscrite.

## Puis le producteur

Contrats passe ensuite en 1.1.0. Chaque nouveau pod applique d'abord la
migration 4 (une colonne `vetuste_pourcent`, page
[VIII.7.3](../migration/)) :

```text
== Puis Contrats
  versions                           : Contrats 1.1.0, Sinistres 1.1.0, schéma de Contrats 4
  souscrire, avec la garantie        : 201 (H-18984313)
    dommages-electriques : franchise 150 €, plafond 5000 €, vétusté 30 %
  Sinistres connaît le contrat       : oui
  vétusté, gardée par Sinistres      : 30 %
  déclarer des dommages électriques  : 201, en_expertise
  expertise : 1 200 € de dommages    : 200, indemnité 690 €
    expertise : dommages 1 200,00 €, vétusté 30 % → 840,00 €, franchise 150,00 €, plafond 5 000,00 € → indemnité 690,00 €
```

La règle se lit dans l'historique du dossier : la vétusté d'abord
(1 200 € moins 30 %), puis la franchise, puis le plafond. Côté Sinistres,
c'est une fonction de plus parmi les objets-valeurs :

```go
// ApresVetuste retire des dommages la vétusté des biens, p % : un appareil
// de six ans ne vaut plus le prix du neuf (chapitre VIII.7).
func ApresVetuste(dommages Montant, p int64) Montant {
	return dommages.AuDela(dommages.Pourcent(p))
}
```

Le journal des contrats garde la trace des deux époques :

```text
== Le journal des contrats
  H-18959206 (Contrats 1.0.0)        : contrat.souscrit.v1
  H-18984313 (Contrats 1.1.0)        : contrat.souscrit.v2
```

Le premier contrat est souscrit en v1, le second en v2. Une nature de
plus n'aurait pas demandé de nouvelle version : c'est la vétusté qui l'a
demandée. La page suivante dit pourquoi, et ce qui arrive quand le
producteur passe le premier.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt). Les fonctions communes au chapitre sont
dans [`evolution.sh`](../evolution.sh).
