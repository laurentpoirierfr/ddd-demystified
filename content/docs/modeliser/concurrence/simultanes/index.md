---
title: "IV.3.1 Deux modifications simultanées"
weight: 1
---

# IV.3.1 Deux modifications simultanées

## L'agrégat dans PostgreSQL

Le contrat s'enregistre dans deux tables, `contrat` et `garantie` ; c'est
toujours un seul agrégat, qui se lit et s'écrit en entier. Le package
`depot` est l'**adaptateur** de persistance (chapitre V.1) : il convertit
l'agrégat en lignes et les lignes en agrégat. Le domaine ne voit jamais
une ligne de base.

À la lecture, le dépôt ne fabrique pas un contrat à la main : il appelle
`contrat.Reconstituer`, qui vérifie les invariants. Un contrat invalide en
base ne se charge pas en silence.

```go
// Reconstituer refait un contrat à partir de sa photographie, et vérifie
// ses invariants : un contrat invalide en base ne se charge pas en silence.
func Reconstituer(e Etat) (*Contrat, error) {
```

## Le scénario

Le contrat H-1042 : un logement de 300 000 €, un plafond incendie de
140 000 €. Alice et Bruno le lisent tous les deux, puis chacun fait son
changement sur sa copie de l'agrégat. Chacun est accepté : le déménagement
vers un bien de 150 000 € respecte le plafond de 140 000 € ; le plafond de
280 000 € respecte le bien de 300 000 €.

Le programme rejoue le scénario pas à pas, dans un ordre fixé, sur un
PostgreSQL 18 jetable ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)).

## Première erreur : écraser

Chacun enregistre tout le contrat, sans condition :

```text
1. Chacun enregistre tout le contrat, sans verrou
  départ   : version 1, bien 300 000,00 €, plafond incendie 140 000,00 €
  Alice lit le contrat ; Bruno lit le contrat
  Alice : déménagement vers un bien de 150 000 € : ok
  Bruno : plafond incendie porté à 280 000 €     : ok
  Alice enregistre : ok
  Bruno enregistre : ok
  en base  : version 1, bien 300 000,00 €, plafond incendie 280 000,00 €
  → le déménagement d'Alice est perdu
```

C'est la **mise à jour perdue** (*lost update*). Bruno a enregistré le
contrat tel qu'il l'avait lu, avec l'ancienne adresse. Le contrat en base
est valide, mais faux : Mme Martin a déménagé, et son contrat assure
toujours la maison de Lyon. Aucune erreur, aucune trace.

## Seconde erreur : mettre à jour colonne par colonne

On pourrait croire que le mal vient d'écrire tout le contrat. Chaque écran
met donc à jour seulement ce qu'il change :

```text
2. Chacun met à jour sa colonne, sans passer par l'agrégat
  départ   : version 1, bien 300 000,00 €, plafond incendie 140 000,00 €
  Alice met à jour le bien    : ok
  Bruno met à jour le plafond : ok
  relecture : refusé : contrat H-1042 en base : le plafond dépasse la valeur déclarée du bien : incendie, 280 000,00 € pour un bien de 150 000,00 €
  → les deux changements sont passés ; ensemble, ils violent un invariant
```

Plus rien n'est perdu, mais l'invariant ne tient plus : aucun des deux n'a
vu l'état combiné. Le contrat ne se recharge même plus. Ce scénario porte
un nom : l'**écriture biaisée** (*write skew*), deux transactions qui
lisent le même état et écrivent des parties différentes.

> [!WARNING]
> L'isolation des transactions de PostgreSQL ne suffit pas ici. Alice et
> Bruno ne lisent pas et n'écrivent pas dans la même transaction : entre la
> lecture et l'enregistrement, il y a un écran, et un humain qui réfléchit
> plusieurs minutes. Aucune transaction ne reste ouverte si longtemps.

Suite : [Le verrou optimiste](../verrou/).
