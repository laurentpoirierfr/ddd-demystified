---
title: "IV.2.1 Entités et objets-valeurs"
weight: 1
---

# IV.2.1 Entités et objets-valeurs

## Ce qui fait une entité

Une **entité** est définie par son **identité**, qui dure, et non par ses
attributs, qui changent. Le contrat H-1042 reste le contrat H-1042 quand
l'assurée déménage, quand elle ajoute une garantie, quand il est résilié.
Deux contrats aux attributs identiques restent deux contrats : l'un peut
être résilié, l'autre non.

Le programme le montre sur l'agrégat `contrat` ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== go run . identite
Deux contrats aux attributs identiques :
  H-1042 et H-3001, même assurée, même bien, mêmes garanties
  même contrat ? false
Le contrat H-1042 après un déménagement :
  avant : 12 rue des Lilas, Lyon, 300 000,00 €
  après : 4 allée des Pins, Bordeaux, 320 000,00 €
  même contrat ? true
Deux montants de même valeur :
  Euros(300) == Euros(300) : true
```

| | Entité | Objet-valeur |
|---|---|---|
| Égalité | par identité : le numéro | par valeur : tous les champs |
| Vie | naît, change, finit | se remplace, ne change pas |
| En Go | un pointeur, une méthode `MemeContrat` | une valeur, `==` |
| À la compagnie | contrat, dossier de sinistre, assuré | montant, période, franchise, bien assuré |

## L'identité en Go

L'identité est un type à part, pas une chaîne quelconque
(`exemples/modele/contrat/contrat.go`, extrait) :

```go
// Numero identifie un contrat, pour toute sa vie.
type Numero string
```

Deux remarques pratiques :

- **ne pas comparer deux entités avec `==`** : sur des pointeurs, `==`
  compare des adresses ; sur des structures, tous les champs. Ni l'un ni
  l'autre n'est l'identité. Une méthode qui compare le numéro dit
  l'intention ;
- **l'identité vient du domaine quand il en a une** : le numéro de contrat
  existe dans le métier, il figure sur les courriers. Une clé technique
  (un identifiant de base) n'est utile que si le métier n'en a pas.

> [!TIP]
> Le bien assuré est un objet-valeur, même s'il a une adresse : on ne suit
> pas « ce bien » dans le temps, on remplace le bien du contrat par un
> autre. Le même logement, dans un autre contexte (un cadastre), serait une
> entité. Le choix dépend du modèle, pas de la chose.

Suite : [La racine de l'agrégat](../racine/).
