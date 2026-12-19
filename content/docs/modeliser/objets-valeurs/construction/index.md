---
title: "IV.1.2 Valides, immuables, égaux par valeur"
weight: 2
---

# IV.1.2 Valides, immuables, égaux par valeur

## Trois propriétés

Un objet-valeur a trois propriétés, que le Go exprime simplement :

| Propriété | Ce qu'elle veut dire | En Go |
|---|---|---|
| **Valide dès la construction** | un objet-valeur invalide n'existe pas | champs privés, constructeurs qui renvoient une erreur |
| **Immuable** | une opération renvoie un nouvel objet, sans toucher l'ancien | récepteurs par valeur, aucun setter |
| **Égal par valeur** | deux objets de même valeur sont interchangeables | une `struct` de champs comparables : `==` suffit |

## Le montant

Le `Montant` compte en centimes, dans un champ privé
(`exemples/modele/valeur/montant.go`, extrait) :

```go
// Montant est une somme en euros, jamais négative, exacte au centime. Le
// champ est privé : un Montant ne se fabrique que par ses constructeurs.
type Montant struct {
	centimes int64
}
```

Hors du package `valeur`, personne ne peut écrire `Montant{-500}`. Les
seules portes d'entrée sont les constructeurs, qui refusent ce qui n'est pas
un montant ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Lire des montants :
  "1 500,00 €" → 1 500,00 €
  "412"        → 412,00 €
  "34,5"       → 34,50 €
  "-20 €"      refusé : montant invalide : "-20 €"
  "12,345 €"   refusé : montant invalide : "12,345 €"
  "douze"      refusé : montant invalide : "douze"
```

Une fois construit, un montant est valide pour toujours : aucune fonction
n'a besoin de le revérifier. C'est le principe « **valider aux frontières,
faire confiance à l'intérieur** » : le texte saisi par un gestionnaire est
vérifié une fois, à l'entrée ; le domaine ne manipule ensuite que des
valeurs justes.

## La période de garantie

La période commence un jour à 0 h et finit un jour à 0 h, exclu ; une fin
absente veut dire « en cours ». Une période qui finit avant de commencer est
refusée ; clore une période renvoie une nouvelle période, sans modifier
l'ancienne ([`resultats.txt`](resultats.txt)) :

```text
Construire des périodes :
  du 2026-01-01 au 2026-02-28 → du 2026-01-01 au 2026-02-28
  du 2026-03-01 au 2026-02-01 → période invalide : du 2026-03-01 au 2026-02-01
Égalité par valeur :
  Euros(300) == Centimes(30000) : true
Immuabilité :
  ouverte              : depuis le 2026-01-01
  ouverte.Close(28/02) : du 2026-01-01 au 2026-02-28
  ouverte, après       : depuis le 2026-01-01
```

L'immuabilité n'est pas une coquetterie. Une période partagée entre deux
objets (le contrat et le dossier de sinistre qui en garde une copie datée,
chapitre III.2) ne peut pas être modifiée par l'un sous les pieds de l'autre.

## Les opérations parlent le langage du métier

Les méthodes du montant ne sont pas `Sub` et `Min` : ce sont `AuDela`,
`AuPlus`, `Pourcent`, `Repartir`. Elles portent les règles du métier. La
répartition d'une prime en mensualités, par exemple, ne perd aucun centime :
les premières parts prennent le centime de reste
([`resultats.txt`](resultats.txt)) :

```text
Répartir 412 € en 12 mensualités :
  4 × 34,34 € + 8 × 34,33 € = 412,00 €
```

> [!TIP]
> En Go, un objet-valeur se passe **par valeur**, pas par pointeur. Une
> copie de 8 octets coûte moins qu'un pointeur à suivre, et elle garantit
> que l'appelé ne modifiera rien.

Suite : [Un objet-valeur qui calcule : la franchise](../franchise/).
