---
title: "IV.5.2 Les spécifications"
weight: 2
---

# IV.5.2 Les spécifications

## Des règles qui se composent

Les règles d'acceptation d'un risque (fictives, pour la compagnie) :

- la surface ne dépasse pas 400 m² ;
- pas plus de 3 sinistres en trois ans ;
- **si** le vol est demandé, **alors** une serrure trois points ;
- **si** le bien est en zone inondable, **alors** une résidence principale.

Le motif de la **spécification** (*specification*), décrit par Eric Evans
et Martin Fowler, fait de chaque règle un objet qui dit si un risque la
satisfait, et des combinateurs qui les assemblent
(`exemples/modele/regles/specification.go`, extrait) :

```go
// Souscriptible : les règles d'acceptation d'un risque habitation.
var Souscriptible = Et(
	SurfaceAuPlus(400),
	SinistresAuPlus(3),
	Si(VeutOption(contrat.Vol), SerrureTroisPoints),
	Si(EnZoneInondable, ResidencePrincipale),
)
```

La règle se lit comme les conditions de souscription. Et chaque règle
élémentaire porte sa **raison** de refus.

## Valider et expliquer

([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))

```text
Souscriptible ?
  Mme Martin  oui
  M. Bernard  oui
  Mme Petit   non : vol demandé sans serrure trois points ; résidence secondaire en zone inondable
  M. Durand   non : surface de plus de 400 m² ; plus de 3 sinistre(s) en trois ans
  Mme Leroy   oui
```

Un refus donne **toutes** ses raisons, pas seulement la première : le
prospect sait d'un coup ce qu'il doit changer. Des `if` imbriqués qui
renvoient au premier échec ne le permettent pas sans être réécrits.

## Sélectionner

La même spécification sert à un troisième usage : chercher, dans un
portefeuille, les risques qui la satisfont. La compagnie lance une offre,
le bris de glace sans franchise, réservée aux résidences principales sans
sinistre ([`resultats.txt`](resultats.txt)) :

```text
Portefeuille de 10 000 risques (graine 7) :
  souscriptibles selon les règles d'aujourd'hui : 6954
  parmi eux, éligibles à l'offre bris de glace sans franchise : 3181
```

Le portefeuille est tiré au hasard avec une graine fixe ; seuls les
comptes comptent ici, pas leur réalisme.

| Usage | Question | Même spécification |
|---|---|---|
| Valider | « ce risque est-il acceptable ? » | `Satisfaite(Souscriptible, r)` |
| Expliquer | « pourquoi non ? » | `Souscriptible.Raisons(r)` |
| Sélectionner | « lesquels sont éligibles ? » | un filtre sur le portefeuille |

> [!TIP]
> Pour sélectionner dans une vraie base, filtrer en Go ne suffit plus
> au-delà de quelques milliers de lignes. On traduit alors la spécification
> en clause SQL, dans l'adaptateur : la règle reste écrite une fois dans le
> domaine, et le dépôt sait la traduire. Le chapitre V.6 en fait une
> projection.

Suite : [Politiques et tests](../politiques/).
