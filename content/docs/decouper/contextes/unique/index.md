---
title: "III.2.1 Un modèle pour tout"
weight: 1
---

# III.2.1 Un modèle pour tout

## La tentation du modèle unique

Il semble naturel d'avoir un seul `Contrat` pour toute l'entreprise : c'est
le même contrat, après tout, celui que l'assuré a signé. Un seul modèle, une
seule table, une seule vérité. C'est ce qu'avait fait la compagnie
(`exemples/contextes/unique/contrat.go`, extrait) :

```go
// Contrat sert à la souscription, à la gestion, aux sinistres et à la
// comptabilité.
type Contrat struct {
	Numero             string
	Assure             string
	Adresse            string
	Bien               string // maison, appartement
	Surface            int
	Intermediaire      string
	DevisNumero        string
	ScoreRisque        int
	TarifCalcule       int64
	Garanties          []string
	Franchises         map[string]int64
	Plafonds           map[string]int64
	PrimeAnnuelle      int64
	// … et dix autres champs, jusqu'à ProvisionSinistres
}
```

## Qui utilise quoi

Le programme parcourt le code des quatre métiers et relève, pour chaque
champ du contrat, ceux qui s'en servent ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
Contrat unique : 23 champs
champ                sousc gesti sinis compt  métiers
Numero                 x     x     x     x    4
Assure                 x     x     x     .    3
Adresse                x     x     .     .    2
Bien                   x     .     x     .    2
Surface                x     .     .     .    1
Intermediaire          x     .     .     x    2
DevisNumero            x     .     .     .    1
ScoreRisque            x     .     .     .    1
TarifCalcule           x     .     .     .    1
Garanties              x     x     x     .    3
Franchises             .     .     x     .    1
Plafonds               .     .     x     .    1
PrimeAnnuelle          .     x     .     x    2
Fractionnement         .     x     .     .    1
DateEffet              .     x     x     .    2
DateEcheance           .     x     .     .    1
Avenants               .     x     .     .    1
Statut                 .     x     .     .    1
DateResiliation        .     x     x     .    2
MotifResiliation       .     x     .     .    1
Commission             .     .     .     x    1
CompteComptable        .     .     .     x    1
ProvisionSinistres     .     .     .     x    1
champs utilisés         10    12     8     6
Champs utilisés par les quatre métiers : 1 sur 23
```

Un seul champ est utilisé par tout le monde : le numéro. Douze champs ne
servent qu'à un métier. Chaque équipe porte, dans son code, les deux tiers
d'un modèle dont elle n'a pas besoin.

## Ce que coûte le modèle unique

| Effet | À la compagnie |
|---|---|
| **Il grossit sans fin** | chaque nouveau besoin d'un métier ajoute des champs que les autres doivent ignorer |
| **Les sens se brouillent** | `DateEffet` est la date d'effet du contrat pour la gestion ; les sinistres la prennent pour le début de couverture, et se trompent après un avenant rétroactif |
| **Les équipes sont soudées** | ajouter `ProvisionSinistres` pour la comptabilité oblige les trois autres équipes à relire, recompiler et redéployer |
| **Les règles se mélangent** | qui a le droit de modifier `Statut` ? la gestion, mais les sinistres l'ont déjà fait « pour corriger » |

Ce n'est pas un problème de discipline. Le modèle unique demande à une seule
abstraction de servir quatre métiers qui ne regardent pas le contrat de la
même façon : il finit par ne bien servir aucun d'eux.

> [!NOTE]
> Une table `contrat` partagée par plusieurs applications pose le même
> problème, en pire : la base devient le modèle unique, et personne n'ose
> plus en changer une colonne.

Suite : [Le contexte délimité](../delimite/).
