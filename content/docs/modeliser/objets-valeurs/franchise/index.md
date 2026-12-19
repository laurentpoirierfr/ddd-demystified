---
title: "IV.1.3 Un objet-valeur qui calcule : la franchise"
weight: 3
---

# IV.1.3 Un objet-valeur qui calcule : la franchise

## Deux sortes de franchise

Le chapitre I.2 a présenté la franchise fixe. Les contrats de la compagnie
en connaissent une seconde, **proportionnelle** : un pourcentage des
dommages, borné par un minimum et un maximum. Les deux sont un seul
objet-valeur, `Franchise`, qui sait se calculer
(`exemples/modele/valeur/franchise.go`, extrait) :

```go
// Sur renvoie la franchise appliquée à ces dommages.
func (f Franchise) Sur(dommages Montant) Montant {
	m := f.fixe
	if f.pourcent > 0 {
		m = dommages.Pourcent(f.pourcent).AuMoins(f.min).AuPlus(f.max)
	}
	return m.AuPlus(dommages)
}
```

La dernière ligne porte une règle que la version primitive oubliait : **la
franchise ne dépasse jamais les dommages**. Elle est écrite une fois, dans
l'objet, au lieu d'être à vérifier à chaque appel.

## Les deux franchises, côte à côte

Avec un plafond de 20 000 € ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
Franchise A : fixe 300,00 €
Franchise B : 10 % des dommages, entre 300,00 € et 1 500,00 €
Plafond     : 20 000,00 €
dommages      franchise A   indemnité A   franchise B   indemnité B
200,00 €      200,00 €      0,00 €        200,00 €      0,00 €
800,00 €      300,00 €      500,00 €      300,00 €      500,00 €
2 800,00 €    300,00 €      2 500,00 €    300,00 €      2 500,00 €
9 000,00 €    300,00 €      8 700,00 €    900,00 €      8 100,00 €
25 000,00 €   300,00 €      20 000,00 €   1 500,00 €    20 000,00 €
Franchise de 10 %, minimum 1 500 €, maximum 300 € : franchise : maximum 300,00 € sous le minimum 1 500,00 €
```

Ce que le tableau montre :

- **sous la franchise, l'indemnité est nulle**, jamais négative ;
- **la franchise proportionnelle** rejoint la fixe pour les petits
  sinistres (le minimum de 300 €), et la dépasse pour les gros, jusqu'à son
  maximum ;
- **le plafond s'applique après la franchise** : à 25 000 € de dommages,
  les deux indemnités valent le plafond ;
- **une franchise incohérente ne se construit pas** : un maximum sous le
  minimum est refusé.

## Tester un objet-valeur

Un objet-valeur se teste seul, sans base ni réseau, en quelques
millisecondes. Les tests disent les propriétés plutôt que des exemples :
aucune répartition ne perd de centime, quel que soit le montant et le nombre
de parts ; aucune franchise ne dépasse les dommages
([`resultats.txt`](resultats.txt)) :

```text
== go test -v ./valeur
--- PASS: TestLireMontant
--- PASS: TestRepartirNePerdAucunCentime
--- PASS: TestFranchiseNeDepassePasLesDommages
--- PASS: TestPeriodeFinExclue
PASS
```

## Ce qu'il faut retenir du chapitre

- **Un objet-valeur n'a pas d'identité** : un montant, une période, une
  franchise sont égaux s'ils ont la même valeur, et `==` suffit en Go.
- **Il est valide dès sa construction** : champs privés et constructeurs
  qui refusent, pour qu'aucun montant négatif ni aucune période à l'envers
  n'existe dans le domaine.
- **Il est immuable** : chaque opération renvoie un nouvel objet, ce qui le
  rend sûr à partager.
- **Il porte les règles qui le concernent** : la franchise ne dépasse pas
  les dommages, la répartition ne perd pas de centime ; c'est écrit une
  fois, dans l'objet.
- **Les types du domaine attrapent des erreurs à la compilation** : une
  franchise et un plafond intervertis ne compilent plus.
