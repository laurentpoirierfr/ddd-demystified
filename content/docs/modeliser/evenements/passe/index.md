---
title: "IV.4.1 Des faits au passé"
weight: 1
---

# IV.4.1 Des faits au passé

## Commande et événement

Une **commande** demande ; un **événement** constate. « Modifier le
plafond » peut être refusé ; « plafond modifié » est arrivé, et ne se
discute plus. C'est la grammaire de l'Event Storming (chapitre II.2) : une
commande bleue produit un événement orange, au passé.

| | Commande | Événement |
|---|---|---|
| Temps | impératif : `ModifierPlafond` | passé : `PlafondModifie` |
| Issue | peut être refusée | a eu lieu |
| Destinataire | un agrégat | quiconque s'y intéresse |
| Modifiable | — | jamais : c'est un fait |

## L'agrégat consigne ses événements

Chaque méthode de la racine qui réussit consigne son événement
(`exemples/modele/contrat/contrat.go`, extrait) :

```go
	return c.modifier(func(x *Contrat) (Evenement, error) {
		for i, g := range x.garanties {
			if g.Nature == n {
				x.garanties[i].Plafond = plafond
				return PlafondModifie{Contrat: x.numero, Nature: n, Ancien: g.Plafond, Nouveau: plafond}, nil
			}
		}
		return nil, fmt.Errorf("%w : %s", ErrGarantieAbsente, n)
	})
```

L'événement n'est gardé que si les invariants tiennent : `modifier` ne
l'ajoute qu'après la vérification, comme le changement lui-même. Une
commande refusée ne produit rien ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== go run . evenements
Commandes sur H-1042, et événements produits :
  Nouveau(H-1042, incendie, catastrophe naturelle) : ok
  AjouterGarantie(vol)                 : ok
  ModifierPlafond(incendie, 200 000 €) : ok
  RetirerGarantie(catastrophe naturelle) : refusé
  ChangerBien(Bordeaux, 320 000 €)     : ok
  Resilier(2026-12-31)                 : ok
5 événements :
  ContratSouscrit  H-1042, effet 2026-01-01, 2 garanties
  GarantieAjoutee  H-1042, vol, plafond 8 000,00 €
  PlafondModifie   H-1042, incendie, de 140 000,00 € à 200 000,00 €
  BienChange       H-1042, 300 000,00 € → 320 000,00 €
  ContratResilie   H-1042, fin 2026-12-31
Retirés une seconde fois : 0
```

L'agrégat ne publie rien lui-même : il n'a ni base ni bus. Il **consigne**,
et c'est au dépôt de **retirer** les événements (`RetirerEvenements`) pour
les enregistrer avec le contrat ; le chapitre V.4 l'y branchera. Les retirer les oublie : une seconde lecture
n'en rend aucun, pour qu'ils ne partent pas deux fois.

## Nommer un événement

Le nom d'un événement est un mot du langage omniprésent (chapitre II.5), au
participe passé, et il dit **ce qui s'est passé pour le métier** :

| Mauvais nom | Pourquoi | Meilleur nom |
|---|---|---|
| `ContratModifie` | ne dit pas quoi : l'abonné doit deviner | `PlafondModifie`, `BienChange` |
| `ContratMisAJour` | vocabulaire technique (une ligne mise à jour) | le fait métier |
| `StatutPasseA3` | le code, pas le sens | `ContratResilie` |
| `ResilierContrat` | une commande, pas un fait | `ContratResilie` |

Un test le garantit : une commande refusée ne produit aucun événement, une
commande acceptée en produit exactement un ([`resultats.txt`](resultats.txt)) :

```text
== go test -v -run Evenement ./contrat
--- PASS: TestUnRefusNeProduitAucunEvenement
PASS
```

> [!NOTE]
> En Go, un événement est une structure par fait, qui implémente une petite
> interface (`Nom`, `Concerne`). Pas de hiérarchie, pas de champ
> « type » à tester : un `switch` sur le type suffit à l'abonné.

Suite : [Ce que porte un événement](../contenu/).
