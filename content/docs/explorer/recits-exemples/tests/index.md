---
title: "II.4.3 Des exemples aux tests"
weight: 3
---

# II.4.3 Des exemples aux tests

## Une première version, avant l'atelier

Avant l'Example Mapping, une développeuse avait déjà codé la politique du
mur de processus, d'après sa seule phrase. Extrait de
`exemples/ateliers/expertise/expertise.go` :

```go
// AvecExpertV1 est la première version : le développeur a compris
// « dommages » comme l'indemnité probable, franchise déduite.
func AvecExpertV1(s Sinistre) bool {
	return s.Estimation-s.Franchise > Seuil
}
```

Le code compile, et il est raisonnable : « dommages », pour elle, c'était ce
que la compagnie paierait. Les exemples de la carte, joués contre lui, disent
le contraire ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
  Au-delà de 1 500 € de dommages estimés, un expert est missionné
    ok      Dégât des eaux, 3 000 €            expert
    ok      Dégât des eaux, 800 €              sans-expert
    ok      Dégât des eaux, 1 500 € pile       sans-expert
  Le seuil porte sur l'estimation TTC, avant franchise
    ÉCHEC   1 700 € estimés, franchise 300 €   sans-expert, attendu expert
    ok      1 400 € estimés, franchise 0 €     sans-expert
  Un vol avec effraction est toujours expertisé
    ÉCHEC   Vol avec effraction, 400 €         sans-expert, attendu expert
```

Deux échecs, et ce sont exactement les deux règles qui n'étaient pas sur le
mur. Sans la carte, ces deux cas seraient sortis en production : un dossier
de 1 700 € réglé sans expert, un vol avec effraction jamais constaté.

## La version qui suit la carte

```go
// AvecExpertV2 suit la carte d'exemples : le seuil s'apprécie sur
// l'estimation TTC, avant franchise, strictement au-delà de 1 500 €, et un
// vol avec effraction est toujours expertisé.
func AvecExpertV2(s Sinistre) bool {
	if s.Nature == "vol-effraction" {
		return true
	}
	return s.Estimation > Seuil
}
```

```text
  Au-delà de 1 500 € de dommages estimés, un expert est missionné
    ok      Dégât des eaux, 3 000 €            expert
    ok      Dégât des eaux, 800 €              sans-expert
    ok      Dégât des eaux, 1 500 € pile       sans-expert
  Le seuil porte sur l'estimation TTC, avant franchise
    ok      1 700 € estimés, franchise 300 €   expert
    ok      1 400 € estimés, franchise 0 €     sans-expert
  Un vol avec effraction est toujours expertisé
    ok      Vol avec effraction, 400 €         expert
```

## La carte est le test

Le test Go ne recopie pas les exemples : il lit le même fichier
`testdata/carte.yaml`, et joue chaque exemple comme un sous-test. Les noms
des sous-tests sont les phrases de l'atelier :

```text
--- PASS: TestCarte (…s)
    --- PASS: TestCarte/Dégât_des_eaux,_3_000_€ (…s)
    --- PASS: TestCarte/Dégât_des_eaux,_800_€ (…s)
    --- PASS: TestCarte/Dégât_des_eaux,_1_500_€_pile (…s)
    --- PASS: TestCarte/1_700_€_estimés,_franchise_300_€ (…s)
    --- PASS: TestCarte/1_400_€_estimés,_franchise_0_€ (…s)
    --- PASS: TestCarte/Vol_avec_effraction,_400_€ (…s)
```

Une seule source, lisible par la gestionnaire et exécutée par `go test`. Si
le métier change la règle, on change la carte, et le test échoue jusqu'à ce
que le code suive. C'est l'idée de la **spécification par l'exemple**
(*specification by example*), décrite par Gojko Adzic : des exemples
concrets, écrits avec le métier, qui servent à la fois de spécification et
de tests.

> [!TIP]
> Il n'est pas nécessaire d'adopter un outil comme Cucumber pour cela. Un
> fichier de données lisible, et un test qui le parcourt, suffisent ; ce qui
> compte, c'est que les exemples viennent de l'atelier, avec les mots du
> métier.

## Ce que deviennent les autres produits

| Produit de l'atelier | Ce qu'il devient |
|---|---|
| Règles (cartes bleues) | des méthodes ou des fonctions du modèle ([partie IV](../../../modeliser/)) |
| Exemples (cartes vertes) | des tests, nommés comme les exemples |
| Questions (cartes rouges) | des questions au métier, avec un responsable et une date |
| Objets du récit | des termes du glossaire, et souvent des objets-valeurs ou des entités |
| Acteurs du récit | des rôles, et donc des droits ([partie VII](../../../securiser/)) |

## Ce qu'il faut retenir du chapitre

- **Le Domain Storytelling fait raconter un cas réel** par celui qui le vit,
  et révèle les acteurs oubliés et les contournements du travail réel.
- **L'Example Mapping précise une règle par des exemples** : une borne
  (1 500 € pile), une règle cachée (avant franchise), une exception oubliée
  (le vol avec effraction).
- **Une règle sans exemple n'est pas comprise** ; beaucoup de questions
  rouges signalent un métier qui n'est pas prêt.
- **Les exemples de l'atelier deviennent les tests** : joués contre la
  première version, ils ont trouvé les deux cas qui seraient sortis en
  production.
- **Une seule source pour le métier et pour le code** : le test lit la carte,
  et ses noms sont les phrases de l'atelier.
