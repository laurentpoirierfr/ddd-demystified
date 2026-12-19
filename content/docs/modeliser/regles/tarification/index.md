---
title: "IV.5.1 Sortir la règle"
weight: 1
---

# IV.5.1 Sortir la règle

## La règle enfouie

Voici le calcul de la prime tel qu'il était, dans le gestionnaire HTTP du
devis (`exemples/modele/enfouie/devis.go`, extrait) :

```go
		surface, _ := strconv.Atoi(r.FormValue("surface"))
		var coef float64
		if err := base.QueryRow("SELECT coef FROM zone WHERE cp = $1", r.FormValue("cp")).Scan(&coef); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		prime := 2.10 * float64(surface) * coef
```

La règle est là, mais mélangée à trois autres choses : lire un formulaire,
interroger la base, écrire une réponse. On ne peut ni la lire d'un trait, ni
la tester sans tout le reste, ni la réutiliser pour un autre canal (un
courtier, un traitement de nuit).

## La règle extraite

Extraite, la tarification devient une méthode d'un **barème**, qui prend un
risque (un objet-valeur) et rend une prime, avec le détail du calcul
(`exemples/modele/regles/tarif.go`, extrait) :

```go
// Prime calcule la prime annuelle, et le détail du calcul, ligne à ligne :
// une règle qui s'explique.
func (b Bareme) Prime(r Risque) (valeur.Montant, []string) {
```

Ses dépendances disent tout ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
modele/enfouie : database/sql, encoding/json, net/http, strconv
modele/regles : fmt, modele/contrat, modele/valeur, time
```

La règle extraite ne dépend que du modèle. Pas de base, pas de réseau, pas
d'horloge : la date d'effet est un paramètre, pas un appel à `time.Now`.

## Une règle qui s'explique

Puisque le calcul est une suite d'étapes métier, il peut les raconter. Le
courtier a sa réponse ([`resultats.txt`](resultats.txt)) :

```text
Mme Petit   836,58 €
    base maison, 180 m² × 2,10 €
    zone 3 : × 130 %
    2 sinistre(s) en trois ans : + 30 %
    résidence secondaire : + 20 %
    option vol : + 45,00 €
    option bris de glace : + 25,00 €
```

Et les cas limites se lisent aussi bien que les cas courants : le petit
appartement de Mme Leroy atteint le minimum de prime.

```text
Mme Leroy   120,00 €
    base appartement, 30 m² × 1,60 €
    zone 1 : × 100 %
    option bris de glace : + 25,00 €
    minimum de prime : 120,00 €
```

> [!NOTE]
> Le DDD appelle parfois ces fonctions des **services du domaine** : une
> opération du métier qui n'appartient naturellement à aucune entité. En
> Go, il n'y a pas besoin d'objet « service » : une fonction, ou une
> méthode sur une valeur comme le barème, suffit. Le mot « service » est
> d'ailleurs ambigu ; « règle » ou « politique » dit mieux ce que c'est.

Suite : [Les spécifications](../specifications/).
