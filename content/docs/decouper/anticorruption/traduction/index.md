---
title: "III.5.2 Traduire à la frontière"
weight: 2
---

# III.5.2 Traduire à la frontière

## Les tables de traduction

Tout le savoir sur les codes historiques tient dans quelques tables
(`exemples/anticorruption/acl/acl.go`, extrait) :

```go
// Les tables de traduction : tout le savoir sur les codes historiques est
// ici, et nulle part ailleurs.
var (
	produits = map[string]contrats.Produit{"MRH": contrats.Habitation, "AUTO": contrats.Automobile}
	etats    = map[string]contrats.Etat{"01": contrats.EnVigueur, "02": contrats.Suspendu, "09": contrats.Resilie}
	fracs    = map[string]contrats.Fractionnement{"A": contrats.Annuel, "S": contrats.Semestriel, "T": contrats.Trimestriel, "M": contrats.Mensuel}
	// … garanties et motifs de résiliation
)
```

La fonction `Traduire` applique ces tables à un enregistrement, champ par
champ. Elle accumule les erreurs au lieu de s'arrêter à la première, pour
qu'un refus dise tout ce qui ne va pas. Puis elle demande au contrat de
vérifier ses propres invariants :

```go
	if len(errs) > 0 {
		return contrats.Contrat{}, fmt.Errorf("traduction : %w", errors.Join(errs...))
	}
	if err := c.Valider(); err != nil {
		return contrats.Contrat{}, fmt.Errorf("invariant : %w", err)
	}
```

La couche traduit ; elle ne décide pas de ce qu'est un contrat valide.
C'est le modèle `contrats` qui le dit, avec ses règles : une prime
positive, au moins une garantie, une résiliation datée si et seulement si
le contrat est résilié.

## L'export de la nuit, traduit

([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))

```text
== go run . traduire historique/export.csv
ok      H-1042 habitation, en vigueur
        effet 2023-03-01, 412,00 € par an en 1 fois
        incendie, dégât des eaux, vol, bris de glace
ok      H-2087 habitation, en vigueur
        effet 2022-09-15, 389,00 € par an en 12 fois
        incendie, dégât des eaux, catastrophe naturelle
ok      H-0311 habitation, résilié le 2024-01-10 (vente du bien)
        effet 2019-01-10, 290,00 € par an en 1 fois
        incendie, dégât des eaux
…
REFUSÉ  H-0999 : traduction : date d'effet "20240230" invalide
REFUSÉ  H-1300 : traduction : garantie inconnue "XXX"
REFUSÉ  H-0312 : invariant : résilié sans date de résiliation
REFUSÉ  H-1200 : invariant : prime annuelle nulle
5 traduits, 4 refusés, sur 9
```

Les cinq contrats traduits parlent le langage du contexte : « résilié »,
« vente du bien », « dégât des eaux », des euros. Les quatre refus se
rangent en deux familles :

- **la traduction échoue** : un 30 février, un code de garantie `XXX` que
  personne ne sait lire ; la couche refuse plutôt que de deviner ;
- **l'invariant échoue** : l'enregistrement se traduit, mais le contrat
  obtenu serait faux : résilié sans date, ou gratuit. L'ancien système
  l'acceptait ; le nouveau modèle, non.

> [!IMPORTANT]
> Un refus n'est pas une perte : c'est une anomalie de l'ancien système,
> enfin visible. Les refus vont dans une file de reprise, traitée par les
> gestionnaires, au lieu d'entrer en silence dans le nouveau modèle.

## Où vit la couche

La couche appartient au contexte **aval**, ici Contrats : c'est lui qui
se protège, et son équipe qui l'écrit. Dans l'architecture hexagonale de la
partie V, elle prend la place d'un **adaptateur** : elle implémente un port
du domaine (« donne-moi les contrats historiques ») et cache derrière lui
le fichier, ses codes, et demain une API.

Suite : [Faire vivre la couche](../evolution/).
