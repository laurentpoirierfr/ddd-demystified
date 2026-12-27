---
title: "V.9.1 Les règles du chapitre IV.5, dans le service"
weight: 1
---

# V.9.1 Les règles du chapitre IV.5, dans le service

## Un paquet du domaine pour le tarif

Le chapitre [IV.5](../../../modeliser/regles/) a écrit le calcul de la prime
et les règles d'acceptation comme des **fonctions du domaine** : un risque
en entrée, une décision en sortie, sans base ni réseau. Elles vivaient dans
un programme d'exemple. Le service Contrats les reçoit dans un paquet à
part, [`internal/domain/tarif`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/domain/tarif/),
à côté de l'agrégat `contrat` et non dedans : une prime existe avant le
contrat, et un devis peut ne jamais en devenir un.

| Type | Ce qu'il porte |
|---|---|
| `Risque` | ce que le prospect déclare : maison ou appartement, surface, zone, sinistres, résidence principale, serrure, options |
| `Grille` | les nombres du tarif (prix au m², coefficients des zones, majorations, options, minimum), avec son nom, sa version, le jour d'effet `Depuis` et l'instant de publication `PublieeLe` |
| `Ligne` | une étape du calcul : le code de la règle, ce qu'elle dit, la prime après elle |
| `Devis` | le risque, l'effet, la grille qui l'a calculé, la prime, les lignes, la date de fin de validité |

Le paquet ne dépend que du modèle (`contrat`, `valeur`) et de la
bibliothèque standard. Le test d'architecture du chapitre V.1 le vérifie
comme pour les autres paquets du domaine.

Premier contrôle : la règle a été portée, pas réécrite. La démonstration,
[`demo.sh`](demo.sh), refait le calcul de Mme Petit avec la grille 2026,
celle du chapitre IV.5 :

```text
== la règle du chapitre IV.5, portée dans le service
    Mme Petit, grille habitation 2026 : 836,58 €
--- PASS: TestLaRegleDuChapitreIV5
PASS
```

## La grille se choisit à deux dates

Le chapitre IV.5 choisissait le barème par la **date d'effet** : un contrat
qui commence le 31 décembre est tarifé en 2026, un contrat qui commence le
1er janvier en 2027. Le service a besoin d'une seconde date, celle que le
chapitre [V.8](../../avenants/) a mise dans l'historique des garanties :
**l'instant où l'on calcule**. Une grille publiée le 15 décembre n'existait
pas le 10.

```go
func Choisir(grilles []Grille, effet, connuLe time.Time) (Grille, error) {
	effet = contrat.JourDe(effet)
	var choisie Grille
	trouvee := false
	for _, g := range grilles {
		if g.PublieeLe.After(connuLe) || g.Depuis.After(effet) {
			continue
		}
		if !trouvee || g.Depuis.After(choisie.Depuis) || (g.Depuis.Equal(choisie.Depuis) && g.Version > choisie.Version) {
			choisie, trouvee = g, true
		}
	}
	…
}
```

Parmi les grilles publiées à l'instant du calcul, celle dont le `Depuis`
précède l'effet de plus près ; et parmi ses versions, la dernière. Trois
devis pour le même appartement :

```text
== la grille se choisit à deux dates
    devis du 10/12/2026, effet au 01/01/2027 : habitation 2026, version 1 261,36 €
    devis du 20/12/2026, effet au 01/01/2027 : habitation 2027, version 1 286,81 €
    devis du 20/12/2026, effet au 28/12/2026 : habitation 2026, version 1 261,36 €
```

Le 10 décembre, la grille 2027 n'est pas publiée : le devis pour le
1er janvier prend la grille 2026, la plus récente qu'on connaisse. C'est un
choix, et il se discute : une compagnie peut préférer refuser un devis
au-delà de la dernière grille publiée. Ce qui ne se discute pas, c'est que
le choix soit écrit dans une fonction et non au hasard d'un `time.Now()`
dans un gestionnaire HTTP. Le 20 décembre, la même demande prend la
grille 2027 ; mais un contrat qui commence le 28 décembre reste en 2026.

> [!NOTE]
> Les grilles et leurs nombres sont fictifs : ce sont ceux du
> chapitre IV.5, avec une grille 2027 un peu plus chère. Un vrai tarif
> habitation compte des dizaines de facteurs (étage, ancienneté du
> bâtiment, capital mobilier, franchise choisie) ; la mécanique est la
> même.

## Le calcul ligne à ligne

`Calculer` rend la prime **et** le calcul : chaque règle appliquée laisse
une ligne, avec un code stable (`base`, `zone`, `sinistres`, `secondaire`,
`option-vol`, `option-bris`, `minimum`) que l'API et l'écran peuvent
traduire, et la prime après elle :

```text
  le calcul du devis du 20/12, effet au 01/01/2027 :
    base         appartement, 92 m² × 1,66 €                152,72 €
    zone         zone 3 : × 140 %                           213,81 €
    option-vol   option vol : + 48,00 €                     261,81 €
    option-bris  option bris de glace : + 25,00 €           286,81 €
    valable jusqu'au 19/01/2027
--- PASS: TestLaGrilleSeChoisitADeuxDates
PASS
```

Une règle qui ne s'applique pas ne laisse pas de ligne : pas de
`sinistres` pour un prospect qui n'en a pas eu, pas de `minimum` pour une
prime au-dessus. Le devis garde ces lignes : c'est ce qui permettra, à la
page suivante, de dire après coup quelle règle a fait quoi.

## Les refus qui disent pourquoi

Avant de calculer, `Etablir` vérifie trois choses, dans cet ordre, et
chacune a sa forme d'erreur :

| Vérification | Erreur | En HTTP |
|---|---|---|
| Une grille s'applique à l'effet demandé | `ErrAucuneGrille` | 409 |
| Le risque a une forme valable **pour cette grille** (zone connue, surface, options) | `ErreurValidation`, champ par champ | 422 |
| Le risque est souscriptible (spécification `Souscriptible` du chapitre IV.5) | règle `non-souscriptible`, avec toutes les raisons | 409 |

La validation dépend de la grille : la zone 4 n'est pas une faute de
frappe du prospect, c'est une zone que la grille 2027 ne tarife pas. Les
règles d'acceptation, elles, sont la spécification composée du
chapitre IV.5, qui rend **toutes** ses raisons et pas seulement la
première :

```text
== ce que le devis refuse
    résidence secondaire inondable, vol sans serrure : refusé (non-souscriptible) — risque non souscriptible : vol demandé sans serrure trois points ; résidence secondaire en zone inondable
    maison de 450 m², 4 sinistres en trois ans      : refusé (non-souscriptible) — risque non souscriptible : surface de plus de 400 m² ; plus de 3 sinistres en trois ans
    zone 4                                          : demande invalide : risque.zone : zone inconnue de la grille habitation 2027, version 1
    effet au 01/12/2026, déjà passé                 : demande invalide : effet : aujourd'hui ou plus tard
    le 01/12/2025, effet au 20/12/2025           : effet le 2025-12-20 : aucune grille ne s'applique à cette date d'effet
--- PASS: TestLesRefusDuDevis
PASS
```

Le refus porte le même code de règle que ceux de l'agrégat
(`contrat.Enfreinte`), ce qui le fait passer par le même chemin jusqu'à
l'API : un `problem+json` de type `urn:contrats:regle:non-souscriptible`,
montré en page 3. La dernière ligne est le cas d'une base sans grille pour
cette date : en décembre 2025, rien ne tarifait encore l'année.
