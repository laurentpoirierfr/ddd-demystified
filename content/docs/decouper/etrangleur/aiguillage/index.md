---
title: "III.6.1 Un contrat à la fois"
weight: 1
---

# III.6.1 Un contrat à la fois

## Le grand soir

La couche anticorruption du chapitre III.5 laisse les deux systèmes côte à
côte : l'ancien garde ses neuf cent mille contrats, le contexte Contrats lit
son export. Reste à finir le travail, faire passer les contrats de l'un à
l'autre, et éteindre l'ancien.

La tentation est le **grand soir** (*big bang*) : un week-end, on copie tout,
on bascule tout, et le lundi l'ancien système n'existe plus. Elle a pour elle
la simplicité apparente, et contre elle trois choses :

- **tout se joue en une fois** : le moindre défaut de la reprise touche
  neuf cent mille contrats le lundi matin ;
- **le retour arrière est un second grand soir** : il faut recopier dans
  l'ancien système ce que le nouveau a modifié depuis la bascule ;
- **la reprise se prépare des mois sans servir** : rien n'est en
  production avant le jour J, et rien ne dit avant ce jour que tout marche.

## Le figuier étrangleur

Martin Fowler a nommé l'autre voie d'après un figuier tropical, qui germe
sur un arbre, l'enveloppe de ses racines, et finit par tenir debout seul
quand l'arbre a disparu. Le **figuier étrangleur** (*strangler fig*) fait
de même : le nouveau système pousse autour de l'ancien, lui prend son
travail morceau par morceau, et l'ancien s'éteint quand il n'a plus rien à
faire.

Le morceau, ici, est le contrat. Chaque contrat a, à chaque instant, **un
propriétaire** : le système qui fait foi pour lui. Au début, l'ancien les
possède tous ; à la fin, le contexte Contrats. Entre les deux, un
**aiguillage** connaît le propriétaire de chaque contrat et lui envoie les
demandes :

| Demande | Contrat dans l'ancien système | Contrat repris |
|---|---|---|
| Lire | l'export, traduit par la couche anticorruption | le dépôt du contexte Contrats |
| Un avenant | écrit dans l'ancien système | écrit dans le contexte Contrats, puis réécrit dans l'ancien |
| Reprendre | traduit, vérifié, écrit, puis propriétaire changé | déjà fait |

L'appelant, l'espace assuré ou l'écran du gestionnaire, ne voit pas la
différence : il reçoit un contrat du modèle, quel que soit le système qui
l'a servi. Dans un vrai système, l'aiguillage est souvent la passerelle
d'entrée elle-même (le BFF de la partie VI, ou le routage de Traefik), qui
envoie chaque appel à l'ancienne ou à la nouvelle API.

## Reprendre un contrat

Le paquet
[`etrangleur`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/anticorruption/etrangleur/etrangleur.go)
ajoute l'aiguillage au programme du chapitre III.5. La reprise d'un contrat
tient en quatre gestes :

```go
func (g *Aiguillage) Reprendre(num string) error {
	if g.Proprietaire(num) == Nouveau {
		return ErrDejaRepris
	}
	e, ok := g.ancien.Lire(num)
	if !ok {
		return ErrInconnu
	}
	c, err := acl.Traduire(e)
	if err != nil {
		return err
	}
	if retour := acl.VersHistorique(c); retour != e {
		return fmt.Errorf("%w : %s", ErrAllerRetour, ecarts(e, retour))
	}
	if err := g.nouveau.Ecrire(c); err != nil {
		return err
	}
	g.proprio[num] = Nouveau
	return nil
}
```

1. **Traduire** par la couche anticorruption, qui refuse ce qu'elle ne sait
   pas traduire (III.5.2).
2. **Retraduire** le contrat dans le format de l'ancien système
   ([`retour.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/anticorruption/acl/retour.go)),
   et exiger l'enregistrement de départ à l'identique. Tant que l'ancien
   système vit, chaque avenant d'un contrat repris y sera réécrit : une
   traduction qui ne fait pas l'aller-retour l'abîmerait (page
   [III.6.3](../retour/)).
3. **Écrire** dans le contexte Contrats.
4. **Changer le propriétaire**, en dernier : jusque-là, l'ancien système
   fait toujours foi, et un échec ne laisse rien à défaire.

La démonstration, [`demo.sh`](demo.sh), charge l'export de la nuit du
chapitre III.5 et reprend ses contrats un par un :

```text
Propriétaires : 9 dans l'ancien système, 0 dans le contexte Contrats
Lire H-1042 : servi par ancien, H-1042 habitation, en vigueur, 412,00 € par an
Reprise, contrat par contrat :
  repris   A-5520
  repris   H-0311
  reste    H-0312 : invariant : résilié sans date de résiliation
  repris   H-0777
  reste    H-0999 : traduction : date d'effet "20240230" invalide
  repris   H-1042
  reste    H-1200 : invariant : prime annuelle nulle
  reste    H-1300 : traduction : garantie inconnue "XXX"
  repris   H-2087
Propriétaires : 4 dans l'ancien système, 5 dans le contexte Contrats
```

Cinq contrats passent ; quatre restent, chacun avec la raison que la couche
ou les invariants ont donnée. Le figuier ne force rien : un contrat qui ne
se traduit pas reste dans l'ancien système, géré comme avant, jusqu'à ce
qu'il soit corrigé.

## Ce que voit l'appelant

```text
Lire H-1042 : servi par nouveau, H-1042 habitation, en vigueur, 412,00 € par an
Le même contrat qu'avant la reprise : oui
Avenant H-1042 à 430,00 € : accepté par nouveau
  dans l'ancien système : H-1042 MT_PRIME=000043000
Avenant H-0312 à 280,00 € : refusé, invariant : résilié sans date de résiliation
```

Le contrat de Mme Martin est servi par un autre système, et c'est le même
contrat. Son avenant s'écrit dans le contexte Contrats, puis dans l'ancien
système, au format de celui-ci : ses éditions et la comptabilité, qui le
lisent encore, voient la nouvelle prime. Le contrat H-0312, lui, reste hors
d'atteinte de l'aiguillage : l'ancien système le gère par ses propres
écrans tant qu'il n'est pas corrigé.

Ce qui reste à régler tient en deux questions : comment écrire un avenant
quand deux systèmes gardent le même contrat (page suivante), et comment
revenir en arrière (page [III.6.3](../retour/)).

La sortie complète est dans [`resultats.txt`](resultats.txt).
