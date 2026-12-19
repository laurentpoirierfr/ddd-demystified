---
title: "IV.1.1 Le piège des types primitifs"
weight: 1
---

# IV.1.1 Le piège des types primitifs

## Trois entiers, un calcul

Voici la règle d'indemnité écrite avec des types primitifs
(`exemples/modele/primitif/primitif.go`) :

```go
// Indemnite retire la franchise des dommages, puis plafonne. Trois
// paramètres du même type : rien n'empêche de les intervertir.
func Indemnite(dommages, franchise, plafond int64) int64 {
	r := dommages - franchise
	if r > plafond {
		r = plafond
	}
	return r
}
```

Elle est juste, pour des arguments justes. Le programme l'appelle avec des
arguments que rien n'interdit ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== go run . primitifs
1. Trois int64 : dommages 2 800, franchise 300, plafond 2 000
   Indemnite(2800, 300, 2000) = 2000
   Indemnite(2800, 2000, 300) = 300  ← franchise et plafond intervertis, compile
   Indemnite(-500, 300, 2000) = -800  ← dommages négatifs, acceptés
   Indemnite(200, 300, 2000)  = -100  ← franchise plus grande que les dommages
2. Une prime de 412 € en 12 mensualités, en float64
   12 × 34.33 = 411.96 €, soit 4 centimes perdus
   0.1 + 0.2 = 0.30000000000000004
```

Quatre défauts, aucun signalé :

- **les paramètres s'intervertissent** : pour le compilateur, une franchise
  et un plafond sont deux `int64`, donc la même chose ;
- **les valeurs impossibles passent** : un montant négatif n'existe pas en
  assurance, mais `int64` l'accepte ;
- **la règle est incomplète** : une indemnité négative quand la franchise
  dépasse les dommages ; il fallait y penser à chaque appel ;
- **les flottants arrondissent** : `float64` ne représente pas exactement
  0,1 ; douze mensualités arrondies au centime ne refont pas la prime.

On appelle ce travers l'**obsession des primitifs** (*primitive obsession*) :
des notions du domaine représentées par les types du langage, qui ne savent
rien du domaine.

## Des types qui savent ce qu'ils sont

Avec les objets-valeurs, la même règle s'écrit
(`exemples/modele/valeur/franchise.go`) :

```go
// Indemnite applique la franchise puis le plafond : la règle des
// conditions générales, écrite avec les objets-valeurs.
func Indemnite(dommages Montant, f Franchise, plafond Montant) Montant {
	return dommages.AuDela(f.Sur(dommages)).AuPlus(plafond)
}
```

La franchise est une `Franchise`, le plafond un `Montant`. Les intervertir
ne compile plus ([`resultats.txt`](resultats.txt)) :

```text
== go build -tags casse ./casse
# github.com/laurentpoirierfr/ddd-demystified/exemples/modele/casse
casse/casse.go:13:36: cannot use plafond (variable of struct type valeur.Montant) as valeur.Franchise value in argument to valeur.Indemnite
casse/casse.go:13:45: cannot use franchise (variable of struct type valeur.Franchise) as valeur.Montant value in argument to valeur.Indemnite
(code de sortie : 1)
```

Les trois autres défauts disparaissent aussi, chacun pour une raison
précise : un `Montant` ne peut pas être négatif, `AuDela` renvoie zéro quand
la franchise dépasse les dommages, et le montant compte en centimes
entiers. La page suivante montre comment.

> [!NOTE]
> Deux franchises intervertissables restent possibles : deux paramètres de
> type `Montant`, comme les dommages et le plafond. Le type ne protège que
> ce qu'il distingue. D'où l'intérêt de nommer les notions qui comptent
> (`Franchise`, `Plafond` si besoin) plutôt que de tout ramener au montant.

Suite : [Valides, immuables, égaux par valeur](../construction/).
