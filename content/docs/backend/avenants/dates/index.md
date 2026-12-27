---
title: "V.8.1 Deux dates dans le service"
weight: 1
---

# V.8.1 Deux dates dans le service

## Ce que le service ne savait pas dire

Le chapitre [IV.6](../../../modeliser/temps/) a posé le problème sur un
petit programme : un avenant saisi le 5 avril, avec effet au 1er mars, et
un dégât des eaux du 10 mars réglé entre-temps. Il a montré qu'il faut deux
dates pour un fait, la date d'effet et la date de saisie, et qu'une valeur
bitemporelle répond aux deux questions du métier : « quel plafond
s'appliquait le 10 mars ? » et « quel plafond connaissait-on le jour du
règlement ? ».

Le service Contrats, lui, est resté au premier modèle : une commande
« modifier le plafond » écrase la garantie, et sa date d'effet est, sans le
dire, le jour de la saisie. Il ne sait ni passer l'avenant du 5 avril avec
effet au 1er mars, ni répondre à Sinistres qui demande quelles garanties
couvraient H-1042 le jour du sinistre.

## L'historique dans l'agrégat

L'agrégat Contrat garde désormais l'historique de ses garanties
([`historique.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/domain/contrat/historique.go)).
Chaque version porte les deux périodes du chapitre IV.6 :

```go
// Version : les garanties du contrat du jour Du inclus au jour Au exclu (Au
// nul : sans fin), telles qu'on les a tenues pour vraies de SaisieLe à
// RemplaceeLe exclu (RemplaceeLe nul : on les tient toujours pour vraies).
// Suspendu : le contrat ne couvre rien sur la période, faute de prime payée.
type Version struct {
	ID          int64 // identifiant en base ; 0 : pas encore enregistrée
	Du, Au      time.Time
	Garanties   []Garantie
	Suspendu    bool
	SaisieLe    time.Time
	RemplaceeLe time.Time
}
```

Une version porte toutes les garanties, et non un seul plafond : c'est la
question de Sinistres, et c'est l'unité des invariants (la catastrophe
naturelle accompagne les dommages aux biens, les dommages électriques
étendent l'incendie). Deux méthodes s'ajoutent à l'agrégat :

- `Amender(effet, changement, maintenant)` passe un avenant daté ;
- `Couverture(jour, connuLe)` rend la version qui s'appliquait le jour
  `jour`, telle qu'on la connaissait à l'instant `connuLe`.

Les commandes du chapitre V.3 (`ModifierPlafond`, `AjouterGarantie`,
`RetirerGarantie`) restent ; elles passent par `Amender`, avec pour date
d'effet le jour de la saisie. L'API et ses clients n'ont rien vu changer.

## L'avenant du courrier égaré

La démonstration, [`demo.sh`](demo.sh), rejoue l'histoire de Mme Martin
dans l'agrégat du service
([`avenants_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/domain/contrat/avenants_test.go)).
Le contrat est souscrit le 1er janvier ; la garantie vol est ajoutée le
21 mars ; le dégât des eaux du 10 mars est réglé le 20 mars :

```text
== l'avenant rétroactif de Mme Martin
  souscrit le 01/01, vol ajouté le 21/03 ; le dégât des eaux du 10/03 est réglé le 20/03
    le 20/03, couverture du 10/03          : degat-des-eaux 2 000,00 €
  le 05/04, avenant saisi : plafond dégât des eaux 5 000 €, effet au 01/03
    effet du  au     saisie le    remplacée le  garanties
    01/01     —      01/01 09h    21/03 10h     degat-des-eaux 2 000,00 €
    01/01     21/03  21/03 10h    05/04 10h     degat-des-eaux 2 000,00 €
    21/03     —      21/03 10h    05/04 10h     degat-des-eaux 2 000,00 €, vol 8 000,00 €
    01/01     01/03  05/04 10h    —             degat-des-eaux 2 000,00 €
    01/03     21/03  05/04 10h    —             degat-des-eaux 5 000,00 €
    21/03     —      05/04 10h    —             degat-des-eaux 5 000,00 €, vol 8 000,00 €
    couverture le 10/03, selon ce qu'on savait le 20/03 : degat-des-eaux 2 000,00 €
    couverture le 10/03, selon ce qu'on sait             : degat-des-eaux 5 000,00 €
    couverture le 25/03, selon ce qu'on sait             : degat-des-eaux 5 000,00 €, vol 8 000,00 €
    couverture le 10/02, selon ce qu'on sait             : degat-des-eaux 2 000,00 €
```

Chaque saisie remplace des versions sans en effacer aucune. L'ajout du vol,
le 21 mars, a coupé la première version en deux ; l'avenant du 5 avril
coupe à son tour la version du 1er janvier au 1er mars, et réécrit les deux
versions qui suivent sa date d'effet. Trois versions sont remplacées, trois
sont saisies le 5 avril.

Les quatre lectures donnent les réponses du chapitre IV.6, cette fois dans
le service : le 10 mars, le plafond était de 5 000 € ; mais le 20 mars, jour
du règlement, on le croyait de 2 000 €, et le gestionnaire a réglé juste
avec ce qu'il savait. Le 10 février, avant la date d'effet, le plafond
reste de 2 000 €.

## Un changement, pas une valeur

L'avenant du 5 avril s'est appliqué aussi à la version du 21 mars, celle
qui porte le vol : un avenant n'est pas une valeur posée sur une période,
c'est un **changement**, qui vaut pour toutes les versions qui suivent sa
date d'effet. Le plafond porté à 5 000 € au 1er mars l'est encore le
25 mars, avec le vol ajouté entre-temps.

Sauf quand un avenant déjà saisi l'a rendu sans objet :

```text
== un changement, pas une valeur
  vol ajouté le 21/03, retiré le 10/04 ; le 12/04, avenant : plafond vol 9 000 €, effet au 25/03
    effet du  au     saisie le    remplacée le  garanties
    01/01     —      01/01 09h    21/03 10h     degat-des-eaux 2 000,00 €
    01/01     21/03  21/03 10h    —             degat-des-eaux 2 000,00 €
    21/03     —      21/03 10h    10/04 10h     degat-des-eaux 2 000,00 €, vol 8 000,00 €
    21/03     10/04  10/04 10h    12/04 10h     degat-des-eaux 2 000,00 €, vol 8 000,00 €
    10/04     —      10/04 10h    —             degat-des-eaux 2 000,00 €
    21/03     25/03  12/04 10h    —             degat-des-eaux 2 000,00 €, vol 8 000,00 €
    25/03     10/04  12/04 10h    —             degat-des-eaux 2 000,00 €, vol 9 000,00 €
    couverture le 30/03 : degat-des-eaux 2 000,00 €, vol 9 000,00 €
    couverture le 15/04 : degat-des-eaux 2 000,00 €
```

Le vol, ajouté le 21 mars, a été retiré le 10 avril. Le 12 avril, on porte
son plafond à 9 000 € avec effet au 25 mars : le changement s'applique du
25 mars au 10 avril, et s'arrête là, sur la version qui n'a plus de vol. Le
retrait, décidé avant, garde sa période. L'agrégat ne se trompe pas de
règle : une garantie absente de la version qui couvre la date d'effet est
refusée ; absente d'une version postérieure, elle a été retirée par un
autre avenant, qui l'emporte.

## Ce que l'agrégat refuse

```text
== ce que l'agrégat refuse
    effet au 01/05, saisi le 05/04          : un avenant prend effet au plus tard le jour de sa saisie : effet le 2026-05-01, saisi le 2026-04-05 (effet-futur)
    effet au 01/12/2025, avant le contrat   : un avenant ne prend pas effet avant la souscription : effet le 2025-12-01, contrat du 2026-01-01 (effet-avant-contrat)
    retirer la cat. nat. au 01/02           : la garantie catastrophe naturelle accompagne toute garantie de dommages aux biens : version du 01/02/2026 (catnat-obligatoire)
    plafond 400 000 € au 01/02              : le plafond dépasse la valeur déclarée du bien : incendie, 400 000,00 € pour un bien de 300 000,00 €, version du 01/02/2026 (plafond-superieur)
```

- **Un effet dans le futur** est refusé. Les avenants « à l'échéance »
  existent, mais ils font du présent une question de jour : la version qui
  s'applique change à minuit sans que rien ne soit saisi. Le livre ne les
  traite pas ; ils demanderaient de calculer le présent à la lecture.
- **Un effet avant la souscription** n'a pas de version à réécrire.
- **Les invariants valent pour chaque version que l'avenant touche.**
  Retirer la catastrophe naturelle au 1er février casserait la règle ce
  jour-là : le refus le dit, avec la date de la version fautive. Un avenant
  rétroactif est vérifié comme s'il avait été saisi à sa date d'effet.

Le bien, lui, n'a pas d'historique : sa valeur d'aujourd'hui borne les
plafonds de toutes les versions. C'est une simplification assumée : un
déménagement prend effet le jour où on le déclare.

## Les faits publiés

Revenons à l'avenant du 5 avril. Rétroactif, il publie deux événements :

```text
  événements de l'avenant :
    contrat.plafond-modifie.v1     degat-des-eaux : 2 000,00 € → 5 000,00 €
    contrat.avenant-retroactif.v1  effet 01/03, 2 versions depuis :
                                     du 01/03 au 21/03 : degat-des-eaux 5 000,00 €
                                     du 21/03 au —     : degat-des-eaux 5 000,00 €, vol 8 000,00 €
```


- `contrat.plafond-modifie.v1`, le fait de toujours, qui dit le présent :
  le plafond est désormais de 5 000 €. Un consommateur qui ne connaît que
  lui garde une vue juste d'aujourd'hui ;
- `contrat.avenant-retroactif.v1`, un fait nouveau, qui dit le passé :
  depuis le 1er mars, voici les versions qui s'appliquent désormais. Un
  consommateur qui doit revoir ses dossiers depuis cette date a tout ce
  qu'il lui faut, sans rien demander à Contrats.

Le chapitre VIII.7 a montré qu'un champ qui change le sens d'un événement
demande une nouvelle version. Ici, le sens du présent ne change pas : on
ajoute un fait, on ne modifie pas l'ancien. La page
[V.8.3](../couverture/) regarde ce qu'en fait Sinistres.
