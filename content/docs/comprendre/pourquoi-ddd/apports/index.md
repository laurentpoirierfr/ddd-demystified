---
title: "I.1.2 Ce que le DDD apporte"
weight: 2
---

# I.1.2 Ce que le DDD apporte

## Deux moitiés

Le DDD n'est ni un framework ni une architecture. C'est une façon de
concevoir un logiciel en partant du métier, qui a deux moitiés.

| | DDD stratégique | DDD tactique |
|---|---|---|
| Question | Quoi modéliser, et où tracer les frontières ? | Comment écrire le modèle dans le code ? |
| Outils | langage omniprésent, sous-domaines, contextes délimités, carte des contextes | objets-valeurs, entités, agrégats, événements du domaine, dépôts |
| Avec qui | les experts du métier, en atelier | les développeurs, dans le code |
| Dans ce livre | parties II et III | partie IV |

On retient souvent la moitié tactique, parce qu'elle se voit dans le code.
C'est pourtant la moitié stratégique qui évite les erreurs de la
[page précédente](../complexite/) : elles venaient d'un malentendu, pas d'une
mauvaise classe.

## Un langage commun

Le **langage omniprésent** (*ubiquitous language*) est le vocabulaire que
partagent les experts du métier et les développeurs : dans les conversations,
dans les documents, et dans le code. Si le gestionnaire dit « période de
garantie », le code a un type `Periode`, pas un couple `DateEffet` et
`DateFin` que chacun interprète.

Sur la fuite du 20 février, une conversation de dix minutes avec un
gestionnaire aurait suffi : « Un contrat résilié couvre-t-il un sinistre
survenu avant la résiliation ? — Bien sûr. Ce qui compte, c'est la date de
survenance. » Le langage commun rend cette question naturelle, et sa réponse
visible dans le code. Le [chapitre II.5](../../../explorer/) y revient.

## Un modèle qui porte les règles

Dans le modèle du domaine, le contrat n'est plus une structure que tout le
monde remplit : ses champs sont privés, et la règle de couverture est une de
ses méthodes. Extrait de `exemples/pourquoi/domaine/contrat.go` :

```go
// Indemnite applique les conditions générales : le sinistre doit être survenu
// pendant la période de garantie, quel que soit l'état du contrat au jour du
// calcul ; la franchise est retirée des dommages, puis l'indemnité est
// plafonnée.
func (c *Contrat) Indemnite(nature string, survenance time.Time, dommages Montant) (Montant, error) {
	if !c.periode.Contient(survenance) {
		return Montant{}, ErrHorsPeriode
	}
	g, ok := c.garanties[nature]
	if !ok {
		return Montant{}, fmt.Errorf("%w : %s", ErrGarantieAbsente, nature)
	}
	return dommages.Moins(g.Franchise).AuPlus(g.Plafond), nil
}
```

La dernière ligne se lit comme la phrase des conditions générales : les
dommages, moins la franchise, au plus le plafond. Elle s'appuie sur deux
**objets-valeurs**, de petits types immuables qui se valident à la
construction :

- `Montant` compte en centimes et refuse d'être négatif ; `Moins` ne descend
  jamais sous zéro, car une franchise plus grande que les dommages donne une
  indemnité nulle, pas une dette ;
- `Periode` refuse une fin antérieure au début, et `Contient` dit si un jour
  en fait partie, bornes comprises.

Le [chapitre IV.1](../../../modeliser/) détaille ces deux notions.

## La démonstration

Les trois programmes appellent maintenant la même méthode
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
espace assuré      2000,00 €
lot de règlement   2000,00 €
export comptable   2000,00 €
```

Les cas limites ont chacun une réponse, celle des conditions générales :

```text
fuite le 28/02, dernier jour   700,00 €
fuite le 01/03, lendemain      refusé : sinistre survenu hors de la période de garantie
dommages 200, franchise 300    0,00 €
vol le 20/02                   refusé : garantie absente du contrat : vol
```

Et le contrat incohérent ne se construit plus :

```text
franchise -150 : montant négatif : -15000 centimes
fin au 01/06/2025 : résiliation du contrat H-1043 : la fin précède le début
```

## Des tests qui parlent le langage du métier

Les tests du modèle portent les noms des cas que le gestionnaire
reconnaîtrait. Ils servent de spécification exécutable : si quelqu'un
inverse franchise et plafond, `plafonnée après franchise` échoue.

```text
--- PASS: TestIndemnite (…s)
    --- PASS: TestIndemnite/plafonnée_après_franchise (…s)
    --- PASS: TestIndemnite/sous_le_plafond (…s)
    --- PASS: TestIndemnite/franchise_plus_grande_que_les_dommages (…s)
    --- PASS: TestIndemnite/dernier_jour_couvert (…s)
    --- PASS: TestIndemnite/lendemain_de_la_fin (…s)
    --- PASS: TestIndemnite/avant_l'effet (…s)
    --- PASS: TestIndemnite/garantie_absente (…s)
```

## Une règle, un propriétaire

> [!WARNING]
> Dans la démonstration, les trois programmes appellent la même méthode Go,
> dans le même processus. Dans la vraie compagnie, ce sont trois services, de
> trois équipes. Partager une bibliothèque `domaine` entre eux recréerait le
> problème autrement : chacun la mettrait à jour à son rythme.

La réponse du DDD est stratégique : la règle d'indemnisation appartient à
**un contexte**, celui de l'indemnisation, qui en est le seul propriétaire.
L'espace assuré lui demande une estimation ; le lot de règlement exécute ses
décisions ; la comptabilité reçoit l'événement « indemnité décidée » avec son
montant. Personne ne recalcule. Les [contextes délimités](../../../decouper/)
(partie III) et l'[intégration par événements](../../../backend/) (partie V)
montrent comment.

Suite : [Ce qu'il coûte, et quand s'en passer](../couts/).
