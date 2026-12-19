---
title: "IV.2.2 La racine de l'agrégat"
weight: 2
---

# IV.2.2 La racine de l'agrégat

## L'agrégat Contrat

Le contrat et ses garanties forment un **agrégat** : un groupe d'objets qui
doivent rester cohérents ensemble. Ses invariants portent sur plusieurs
objets à la fois, ce qu'aucune garantie ne peut vérifier seule :

- un contrat couvre au moins une garantie, et chaque nature une seule fois ;
- aucun plafond ne dépasse la valeur déclarée du bien ;
- toute garantie de dommages aux biens s'accompagne de la garantie
  catastrophe naturelle ;
- un contrat résilié ne se modifie plus.

Le contrat est la **racine** : la seule porte d'entrée de l'agrégat. On ne
modifie une garantie qu'en demandant au contrat.

## Trois versions

Le programme compare un contrat sans racine, une racine qui fuit, et la
racine ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== go run . racine
1. Sans racine : les garanties sont publiques
   garanties : incendie, dégât des eaux
   accepté : plus de catastrophe naturelle, et personne ne l'a vu
2. Racine qui fuit : champs privés, mais l'accesseur rend la tranche interne
   plafond dégât des eaux du contrat : 900 000,00 €
3. Avec la racine
   RetirerGarantie(catastrophe naturelle) : refusé : contrat H-1042 : la garantie catastrophe naturelle accompagne toute garantie de dommages aux biens
   copie modifiée ; plafond dégât des eaux du contrat : 2 000,00 €
   AjouterGarantie(vol, plafond 400 000 €) : refusé : contrat H-1042 : le plafond dépasse la valeur déclarée du bien : vol, 400 000,00 € pour un bien de 300 000,00 €
   AjouterGarantie(vol, plafond 8 000 €)    : ok
   après résiliation, RetirerGarantie(vol) : refusé : contrat H-1042 : contrat résilié : il ne se modifie plus
   garanties : incendie, dégât des eaux, catastrophe naturelle, vol
```

La deuxième version est un piège propre au Go : une tranche (*slice*) est
une vue sur un tableau. Rendre `c.garanties` sans copie, c'est donner à
l'appelant un accès en écriture au tableau du contrat, malgré le champ
privé. La racine rend une copie :

```go
// Garanties renvoie une copie des garanties : la modifier ne change pas le
// contrat.
func (c *Contrat) Garanties() []Garantie {
	return append([]Garantie(nil), c.garanties...)
}
```

## Tout ou rien

Chaque méthode de la racine applique le changement à une copie, vérifie
tous les invariants, et ne garde le changement que s'ils tiennent :

```go
	copie := *c
	copie.garanties = append([]Garantie(nil), c.garanties...)
	e, err := f(&copie)
	if err != nil {
		return fmt.Errorf("contrat %s : %w", c.numero, err)
	}
	if err := copie.verifier(); err != nil {
		return fmt.Errorf("contrat %s : %w", c.numero, err)
	}
	*c = copie
	c.evenements = append(c.evenements, e)
```

(La dernière ligne, l'événement consigné, vient du chapitre IV.4.)

Un refus ne laisse donc jamais le contrat à moitié modifié. Les tests le
vérifient : après un retrait refusé, les garanties sont intactes ; après un
déménagement refusé (vers un bien moins cher que les plafonds), le bien
aussi ([`resultats.txt`](resultats.txt)) :

```text
== go test -v ./contrat
--- PASS: TestUnRefusNeModifieRien
--- PASS: TestDemenagementVersUnBienMoinsCher
--- PASS: TestGarantieEnDouble
PASS
```

> [!NOTE]
> Le déménagement montre pourquoi les invariants se vérifient sur
> l'agrégat entier : changer le bien ne touche aucune garantie, et pourtant
> il peut rendre un plafond invalide. Une vérification placée dans
> `AjouterGarantie` seulement l'aurait manqué.

Suite : [La taille d'un agrégat](../taille/).
